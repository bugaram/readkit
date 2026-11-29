package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"readkit/internal/api"
	"readkit/internal/core"
)

func TestHealth(t *testing.T) {
	s := api.New()
	r := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["service"] != "readkit" || body["routes"] != float64(17) {
		t.Errorf("body: %v", body)
	}
}

func TestGenerate(t *testing.T) {
	payload, _ := json.Marshal(map[string]any{"project": core.Demo()})
	r := httptest.NewRequest(http.MethodPost, "/api/generate", bytes.NewReader(payload))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var res struct {
		Readme       string `json:"readme"`
		Architecture struct {
			Mermaid string `json:"mermaid"`
		} `json:"architecture"`
		Assets map[string]string `json:"assets"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Readme, "flowchart LR") {
		t.Error("README sem diagrama")
	}
	if len(res.Assets) != 15 {
		t.Errorf("assets: %d", len(res.Assets))
	}
	for _, name := range []string{"hero", "profile", "languages", "runtime", "pulse"} {
		if !strings.Contains(res.Assets[name], "<svg") {
			t.Errorf("asset %q vazio", name)
		}
	}
}

func TestOpenAPI(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/openapi.json", nil)
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "/api/preview/{name}") {
		t.Fatalf("openapi: status=%d", w.Code)
	}
}

func TestPreview(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/preview/resong", nil)
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var res struct {
		Readme string `json:"readme"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## Como funciona", "## API", "### Detalhes das rotas", "## Configuração", "## Rede", "## Arquitetura"} {
		if !strings.Contains(res.Readme, want) {
			t.Errorf("prévia não contém %q", want)
		}
	}
}

func TestMCP(t *testing.T) {
	payload := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	r := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(payload))
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var res struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Result.Tools) != 13 {
		t.Errorf("tools: %+v", res.Result.Tools)
	}
}

func TestHome(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["service"] != "readkit" {
		t.Fatalf("body: %v", body)
	}
}

func TestGenerateValidation(t *testing.T) {
	payload, _ := json.Marshal(map[string]any{"project": map[string]any{
		"name":      "app",
		"apiRoutes": []map[string]any{{"method": "FOO", "path": "/x"}},
	}})
	r := httptest.NewRequest(http.MethodPost, "/api/generate", bytes.NewReader(payload))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestGallery(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/gallery", nil)
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("gallery: status=%d content=%s", w.Code, w.Header().Get("Content-Type"))
	}
	for _, want := range []string{"id=\"sample\"", "id=\"preset\"", "id=\"mode\"", "id=\"asset\"", "/api/assets/"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("galeria não contém %q", want)
		}
	}
}

func TestThemes(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/themes", nil)
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var res struct {
		Themes struct {
			Presets []struct{ ID string } `json:"presets"`
		} `json:"themes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Themes.Presets) != 15 {
		t.Errorf("presets: %d", len(res.Themes.Presets))
	}
}

func TestAssetOverride(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/assets/hero.svg?sample=resong&preset=matrix&mode=light", nil)
	w := httptest.NewRecorder()
	api.New().Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<svg") {
		t.Fatalf("asset: status=%d body=%s", w.Code, w.Body.String())
	}
}
