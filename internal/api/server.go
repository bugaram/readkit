package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"readkit/internal/core"
	"readkit/internal/importer"
	"readkit/internal/mcp"
	"readkit/internal/web"
)

type Server struct {
	mux    *http.ServeMux
	demo   core.Project
	routes int
}

func New() *Server {
	s := &Server{mux: http.NewServeMux(), demo: core.Demo()}
	s.registerRoutes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.middleware(s.mux)
}

func (s *Server) add(pattern string, h http.HandlerFunc) {
	s.mux.HandleFunc(pattern, h)
	s.routes++
}

func (s *Server) registerRoutes() {
	s.add("GET /{$}", s.home)
	s.add("GET /api/health", s.health)
	s.add("GET /api/openapi.json", s.openapi)
	s.add("GET /api/preview/{name}", s.preview)
	s.add("GET /api/preview/{name}/hero.svg", s.previewHero)
	s.add("POST /api/import/github", s.importGitHub)
	s.add("POST /api/import/text", s.importText)
	s.add("POST /api/generate", s.generate)
	s.add("POST /api/export", s.export)
	s.add("GET /api/export/{format}", s.exportFormat)
	s.add("GET /api/formats", s.formats)
	s.add("GET /api/themes", s.themes)
	s.add("GET /api/themes/{id}", s.theme)
	s.add("GET /api/assets/{name}", s.asset)
	s.add("GET /gallery", s.gallery)
	s.add("GET /mcp", s.mcpInfo)
	s.add("POST /mcp", s.mcpHandle)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic: %v", err)
				writeError(w, http.StatusInternalServerError, "erro interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": message})
}

// customize applies the optional theme overrides accepted by preview and asset
// routes. Unknown presets and modes fall back to the project defaults in core.
func customize(r *http.Request, p core.Project) core.Project {
	q := r.URL.Query()
	if preset := strings.ToLower(strings.TrimSpace(q.Get("preset"))); preset != "" {
		p.AccentPreset = preset
	}
	if mode := strings.ToLower(strings.TrimSpace(q.Get("mode"))); mode != "" {
		m := core.Mode(mode)
		switch m {
		case core.ModeLight, core.ModeDark, core.ModeAuto:
			p.Layout.ThemeMode = m
			p.CustomTheme.Mode = m
		}
	}
	return p
}

func body(r *http.Request, target any) error {
	defer r.Body.Close()
	data, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return fmt.Errorf("corpo vazio")
	}
	return json.Unmarshal(data, target)
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "service": "readkit", "version": core.Version,
		"docs": "/api/openapi.json", "mcp": "/mcp", "gallery": "/gallery",
		"formats": core.ExportFormats, "presets": core.Presets(),
		"themes":     core.ThemeCatalogData(),
		"assetNames": web.AssetNames(), "allAssets": web.Assets(s.demo),
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "service": "readkit", "version": core.Version,
		"routes": s.routes,
	})
}

func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	p, ok := core.Samples()[r.PathValue("name")]
	if !ok {
		writeError(w, http.StatusNotFound, "amostra não encontrada")
		return
	}
	p = customize(r, p)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"name":    p.Name,
		"readme":  p.Markdown(),
		"project": p,
		"assets":  web.Assets(p),
		"files":   p.SourceContext.Files,
	})
}

func (s *Server) previewHero(w http.ResponseWriter, r *http.Request) {
	p, ok := core.Samples()[r.PathValue("name")]
	if !ok {
		writeError(w, http.StatusNotFound, "amostra não encontrada")
		return
	}
	p = customize(r, p)
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	_, _ = io.WriteString(w, web.HeroSVG(p))
}

func (s *Server) importGitHub(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := body(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := importer.FromGitHub(req.URL)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	p.Normalize()
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) importText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
	}
	if err := body(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "campo 'text' é obrigatório")
		return
	}
	p := importer.FromText(req.Text)
	p.Normalize()
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) generate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Project core.Project `json:"project"`
	}
	if err := body(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p := req.Project
	p.Normalize()
	if err := p.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"readme":       p.Markdown(),
		"badges":       p.BadgesHTML(),
		"architecture": core.Architecture(p),
		"terminal":     p.TerminalSVG(),
		"card":         core.ASCIIInfoCard(p),
		"structure":    p.Structure(),
		"formats":      core.ExportFormats,
		"presets":      core.Presets(),
		"themes":       core.ThemeCatalogData(),
		"assetNames":   web.AssetNames(),
		"allAssets":    web.Assets(p),
		"assets":       web.Assets(p),
	})
}

func writeFile(w http.ResponseWriter, mime, filename string, data []byte) {
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// export renders a project in one of the supported formats (markdown, json,
// csv, pdf, tree, folders, files, mindmap, card).
func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Project core.Project `json:"project"`
		Format  string       `json:"format"`
	}
	if err := body(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p := req.Project
	p.Normalize()
	if err := p.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	data, mime, filename, err := core.Export(p, req.Format)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeFile(w, mime, filename, data)
}

// exportFormat exports the demo project, handy for trying formats in a browser.
func (s *Server) exportFormat(w http.ResponseWriter, r *http.Request) {
	p := s.demo
	p.Normalize()
	data, mime, filename, err := core.Export(p, r.PathValue("format"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeFile(w, mime, filename, data)
}

func (s *Server) formats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "formats": core.ExportFormats})
}

func (s *Server) themes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "themes": core.ThemeCatalogData()})
}

func (s *Server) theme(w http.ResponseWriter, r *http.Request) {
	detail, ok := core.Theme(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "tema não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "theme": detail})
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(r.PathValue("name"))), ".svg")
	p := s.demo
	if sample := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sample"))); sample != "" {
		found, ok := core.Samples()[sample]
		if !ok {
			writeError(w, http.StatusNotFound, "amostra não encontrada")
			return
		}
		p = found
	}
	p = customize(r, p)
	svg := web.Asset(p, name)
	if svg == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = io.WriteString(w, svg)
}

func (s *Server) gallery(w http.ResponseWriter, r *http.Request) {
	samples := make([]string, 0, len(core.Samples()))
	for name := range core.Samples() {
		samples = append(samples, name)
	}
	sort.Strings(samples)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = io.WriteString(w, web.GalleryHTML(samples, core.Presets(), web.AssetNames()))
}

func (s *Server) mcpInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name": "readkit", "transport": "json-rpc", "protocol": "2025-06-18",
		"endpoint": "/mcp", "tools": mcp.ToolNames(),
	})
}

func (s *Server) mcpHandle(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	out := mcp.Handle(data)
	if len(out) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(out)
}
