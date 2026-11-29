package importer

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"readkit/internal/core"
	"readkit/internal/scan"
)

var apiBase = "https://api.github.com"

type ghRepo struct {
	Name        string   `json:"name"`
	FullName    string   `json:"full_name"`
	Description *string  `json:"description"`
	HTMLURL     string   `json:"html_url"`
	Homepage    string   `json:"homepage"`
	Language    *string  `json:"language"`
	Topics      []string `json:"topics"`
	License     *struct {
		SPDXID string `json:"spdx_id"`
	} `json:"license"`
	StargazersCount int    `json:"stargazers_count"`
	ForksCount      int    `json:"forks_count"`
	UpdatedAt       string `json:"updated_at"`
	DefaultBranch   string `json:"default_branch"`
	Owner           struct {
		Login string `json:"login"`
	} `json:"owner"`
}

type ghTree struct {
	Tree []struct {
		Path string `json:"path"`
		Type string `json:"type"`
		Size int    `json:"size"`
	} `json:"tree"`
	Truncated bool `json:"truncated"`
}

type ghRelease struct {
	TagName string `json:"tag_name"`
}

type ghClient struct {
	http *http.Client
}

func newGHClient() *ghClient {
	return &ghClient{http: &http.Client{Timeout: 20 * time.Second}}
}

func (c *ghClient) get(path, accept string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, apiBase+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "readkit-api")
	if token := firstEnv("GITHUB_TOKEN", "GH_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body[:min(len(body), 160)]))
		if strings.Contains(strings.ToLower(msg), "rate limit") {
			return nil, fmt.Errorf("limite da API do GitHub atingido; tente novamente mais tarde ou use /api/import/text")
		}
		return nil, fmt.Errorf("github %s: %s", path, msg)
	}
	return body, nil
}

func firstEnv(names ...string) string {
	for _, n := range names {
		if v := strings.TrimSpace(os.Getenv(n)); v != "" {
			return v
		}
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func parseRepo(raw string) (string, string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(s, ".git")
	s = strings.TrimPrefix(s, "git@github.com:")
	s = strings.TrimPrefix(s, "https://github.com/")
	s = strings.TrimPrefix(s, "http://github.com/")
	s = strings.Trim(s, "/")
	parts := strings.Split(s, "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("use owner/repo ou a URL completa do GitHub")
	}
	return parts[0], parts[1], nil
}

var priorityNames = []string{
	"package.json", "go.mod", "Cargo.toml", "pyproject.toml", "requirements.txt",
	"pubspec.yaml", "Dockerfile", "docker-compose.yml", "vite.config.ts",
	"tsconfig.json", "main.go", "src/index.ts", "src/index.tsx", "src/main.rs",
}

func selectFiles(tree ghTree) []string {
	var paths, extra []string
	set := map[string]bool{}
	for _, p := range priorityNames {
		set[strings.ToLower(p)] = true
	}
	for _, item := range tree.Tree {
		if item.Type != "blob" || item.Size > 400*1024 {
			continue
		}
		base := strings.ToLower(item.Path)
		if set[base] || strings.HasSuffix(base, ".go") || strings.HasSuffix(base, ".ts") || strings.HasSuffix(base, ".rs") {
			paths = append(paths, item.Path)
		} else if len(extra) < 24 {
			extra = append(extra, item.Path)
		}
		if len(paths) >= 12 {
			break
		}
	}
	if len(paths) < 12 {
		paths = append(paths, extra...)
	}
	if len(paths) > 12 {
		paths = paths[:12]
	}
	return paths
}

func FromGitHub(raw string) (core.Project, error) {
	owner, repoName, err := parseRepo(raw)
	if err != nil {
		return core.Project{}, err
	}
	c := newGHClient()
	path := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repoName)

	metaRaw, err := c.get(path, "application/vnd.github+json")
	if err != nil {
		return core.Project{}, err
	}
	var meta ghRepo
	if err := json.Unmarshal(metaRaw, &meta); err != nil {
		return core.Project{}, err
	}

	langRaw, _ := c.get(path+"/languages", "application/vnd.github+json")
	langBytes := map[string]int{}
	_ = json.Unmarshal(langRaw, &langBytes)

	readmeRaw, _ := c.get(path+"/readme", "application/vnd.github.raw+json")

	branch := meta.DefaultBranch
	if branch == "" {
		branch = "HEAD"
	}
	treeRaw, _ := c.get(path+"/git/trees/"+url.PathEscape(branch)+"?recursive=1", "application/vnd.github+json")
	var tree ghTree
	_ = json.Unmarshal(treeRaw, &tree)

	var contents strings.Builder
	contents.Write(readmeRaw)
	contents.WriteString("\n")
	for _, f := range selectFiles(tree) {
		data, err := c.get(path+"/contents/"+f, "application/vnd.github.raw+json")
		if err == nil {
			contents.WriteString("\n")
			contents.Write(data)
		}
	}

	combined := contents.String()
	p := FromText(combined)
	p.Name = or(meta.Name, repoName)
	p.Owner = meta.Owner.Login
	p.RepoURL = meta.HTMLURL
	p.Homepage = meta.Homepage
	p.ID = slug(p.Name)
	p.Stars = meta.StargazersCount
	p.Forks = meta.ForksCount
	p.UpdatedAt = meta.UpdatedAt
	p.Topics = meta.Topics
	p.Status = core.StatusStable
	p.AccentPreset = "indigo"
	p.Description = ""
	if meta.Description != nil {
		p.Description = strings.TrimSpace(*meta.Description)
	}
	if p.Description == "" {
		p.Description = readmeTagline(string(readmeRaw))
	}
	if meta.License != nil && meta.License.SPDXID != "" && meta.License.SPDXID != "NOASSERTION" {
		p.License = meta.License.SPDXID
	}
	if meta.Language != nil {
		p.PrimaryLanguage = *meta.Language
	}
	if p.PrimaryLanguage == "" {
		p.PrimaryLanguage = scan.Language(combined)
	}
	if releaseRaw, err := c.get(path+"/releases/latest", "application/vnd.github+json"); err == nil {
		var release ghRelease
		if err := json.Unmarshal(releaseRaw, &release); err == nil && release.TagName != "" {
			p.Version = strings.TrimSpace(release.TagName)
		}
	}
	if p.Version == "" || len(p.Version) > 24 {
		p.Version = or(manifestVersion(contents.String()), "v0.1.0")
	}
	p.Tagline = or(p.Description, or(readmeTagline(string(readmeRaw)), "Repositório importado e documentado pela Readkit API"))
	p.Commands = scan.Commands(combined)
	p.APIRoutes = scan.Routes(combined)
	p.Findings = scan.Findings(combined)
	p.Listen = scan.Listen(combined)
	p.Stack = dedupe(append(scan.Stack(nil, combined), p.Stack...))

	total := 0
	for _, v := range langBytes {
		total += v
	}
	var langs []core.Language
	for name, bytes := range langBytes {
		pct := 0.0
		if total > 0 {
			pct = float64(bytes) / float64(total) * 100
		}
		langs = append(langs, core.Language{Name: name, Percent: pct, Color: core.LanguageColor(name, p.AccentPreset)})
	}
	sort.Slice(langs, func(i, j int) bool { return langs[i].Percent > langs[j].Percent })
	p.SecondaryLanguages = langs

	p.SourceContext = core.SourceContext{
		Readme:   string(readmeRaw),
		Files:    selectFiles(tree),
		Manifest: firstManifest(contents.String()),
		Notes:    []string{"Importado do GitHub pela Readkit API"},
	}
	p.Metrics = []core.Metric{
		{Label: "Stars", Value: compactNumber(p.Stars), Hint: "no GitHub"},
		{Label: "Forks", Value: compactNumber(p.Forks), Hint: "no GitHub"},
		{Label: "APIs", Value: fmt.Sprintf("%d", len(p.APIRoutes)), Hint: "rotas detectadas"},
		{Label: "Linguagens", Value: fmt.Sprintf("%d", len(langs)), Hint: "no repositório"},
	}
	p.Traffic = nil
	for _, r := range p.APIRoutes {
		p.Traffic = append(p.Traffic, core.TrafficEdge{From: "cliente", To: r.Path, Label: r.Method})
	}
	p.TerminalLines = terminalLines(p)
	return p, nil
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func firstManifest(content string) string {
	for _, line := range strings.Split(content, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "{") || strings.Contains(s, "go 1.") || strings.HasPrefix(s, "[package]") {
			return s
		}
	}
	return ""
}

func manifestVersion(content string) string {
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "version:") || strings.HasPrefix(line, "version=") {
			v := strings.TrimSpace(strings.Trim(strings.SplitN(line, ":", 2)[len(strings.SplitN(line, ":", 2))-1], " \"'`"))
			v = strings.SplitN(v, "+", 2)[0]
			if v != "" {
				if !strings.HasPrefix(v, "v") {
					v = "v" + v
				}
				return v
			}
		}
	}
	return ""
}

func readmeTagline(readme string) string {
	for _, raw := range strings.Split(readme, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "<") || strings.HasPrefix(line, "#") ||
			strings.HasPrefix(line, "[") || strings.HasPrefix(line, "!") ||
			strings.HasPrefix(line, "|") || strings.HasPrefix(line, ">") ||
			strings.HasPrefix(line, "-") || strings.HasPrefix(line, "```") {
			continue
		}
		line = strings.Trim(line, "*_~` ")
		if len(line) < 24 || len(line) > 180 || strings.Contains(line, "http") {
			continue
		}
		return line
	}
	return ""
}

func compactNumber(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fm", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}
