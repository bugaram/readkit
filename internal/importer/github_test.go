package importer

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFromGitHubUsesReposEndpoint(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/repos/fraudar/resong":
			fmt.Fprint(w, `{"name":"resong","full_name":"fraudar/resong","html_url":"https://github.com/fraudar/resong","default_branch":"main","owner":{"login":"fraudar"},"description":"teste","stargazers_count":7,"license":{"spdx_id":"MIT"}}`)
		case strings.HasSuffix(r.URL.Path, "/languages"):
			fmt.Fprint(w, `{"Go":900,"Shell":100}`)
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			fmt.Fprint(w, `{"tag_name":"v0.2.1"}`)
		case strings.HasSuffix(r.URL.Path, "/readme"):
			fmt.Fprint(w, "resong\n\ngo.mod\nGET /api/health\ngo run ./cmd/resong")
		case strings.Contains(r.URL.Path, "/git/trees/"):
			fmt.Fprint(w, `{"tree":[{"path":"go.mod","type":"blob","size":40},{"path":"main.go","type":"blob","size":100}]}`)
		case strings.Contains(r.URL.Path, "/contents/"):
			fmt.Fprint(w, "module resong\n")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	old := apiBase
	apiBase = srv.URL
	defer func() { apiBase = old }()

	p, err := FromGitHub("fraudar/resong")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "resong" || p.Owner != "fraudar" || p.Stars != 7 {
		t.Errorf("projeto: %+v", p)
	}
	if p.Version != "v0.2.1" {
		t.Errorf("versão: %q", p.Version)
	}
	if p.Tagline != "teste" || strings.Contains(p.Tagline, "description") {
		t.Errorf("tagline: %q", p.Tagline)
	}
	if len(paths) == 0 || !strings.HasPrefix(paths[0], "/repos/") {
		t.Fatalf("primeira chamada deveria ser /repos/..., got %v", paths)
	}
	if len(p.SecondaryLanguages) != 2 || p.SecondaryLanguages[0].Name != "Go" {
		t.Errorf("linguagens: %+v", p.SecondaryLanguages)
	}
	if len(p.APIRoutes) != 1 || p.APIRoutes[0].Path != "/api/health" {
		t.Errorf("rotas: %+v", p.APIRoutes)
	}
}
