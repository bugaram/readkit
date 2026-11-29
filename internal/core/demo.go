package core

func Readkit() Project {
	return Project{
		ID:              "readkit",
		Name:            "readkit",
		Owner:           "studio",
		RepoURL:         "https://github.com/studio/readkit",
		Homepage:        "https://readkit.dev",
		Tagline:         "Documentação técnica, SVGs vivos e auditoria instantânea",
		Description:     "Motor determinístico em Go para transformar repositórios locais ou remotos em READMEs modulares, diagramas de arquitetura e cards SVG personalizáveis.",
		Language:        "pt",
		PrimaryLanguage: "Go",
		Version:         "v1.0.0",
		License:         "MIT",
		Status:          StatusStable,
		AccentPreset:    "tokyo",
		Stack:           []string{"go", "docker", "mcp", "typescript"},
		Topics:          []string{"readme", "svg", "cli", "mcp", "devtools"},
		Features: []string{
			"15 paletas com modo claro, escuro e automático",
			"15 assets SVG responsivos sem dependências externas",
			"Scanner local de código, rotas HTTP, .env e comandos",
			"Score de qualidade do repositório com sugestões práticas",
		},
		SecondaryLanguages: []Language{
			{Name: "Go", Percent: 78.4, Color: "00ADD8"},
			{Name: "TypeScript", Percent: 16.2, Color: "3178C6"},
			{Name: "Dockerfile", Percent: 3.1, Color: "2496ED"},
			{Name: "Shell", Percent: 2.3, Color: "89E051"},
		},
		Commands: []Command{
			{Label: "Escanear", Command: "readkit scan . --write --theme tokyo"},
			{Label: "Servidor", Command: "readkit serve --port 8080"},
			{Label: "Testes", Command: "go test ./..."},
		},
		APIRoutes: []APIRoute{
			{Method: "GET", Path: "/api/health", Summary: "Status e rotas ativas", Group: "health"},
			{Method: "POST", Path: "/api/generate", Summary: "Gera README e 15 assets SVG", Group: "generate"},
			{Method: "POST", Path: "/api/import/github", Summary: "Importa metadados do GitHub", Group: "import"},
			{Method: "POST", Path: "/api/audit", Summary: "Auditoria de qualidade do projeto", Group: "audit"},
			{Method: "POST", Path: "/mcp", Summary: "Servidor JSON-RPC 2.0 MCP", Group: "mcp"},
		},
		Traffic: []TrafficEdge{
			{From: "cliente", To: "/api/generate", Label: "POST"},
			{From: "cliente", To: "/api/import/github", Label: "POST"},
			{From: "cliente", To: "/api/audit", Label: "POST"},
		},
		Listen: ListenInfo{Host: "0.0.0.0", Port: "8080", Protocol: "http"},
		EnvVars: []EnvVar{
			{Name: "PORT", Default: "8080", Description: "Porta HTTP da API e MCP"},
			{Name: "GITHUB_TOKEN", Required: false, Description: "Token opcional para ampliar rate limit do GitHub"},
		},
		Metrics: []Metric{
			{Label: "Temas", Value: "15", Hint: "dark e light"},
			{Label: "Assets", Value: "12 SVG", Hint: "zero runtime deps"},
			{Label: "APIs", Value: "5", Hint: "rotas principais"},
			{Label: "Build", Value: "100% Go", Hint: "stdlib pura"},
		},
		Findings: []Finding{
			{Severity: SeverityLow, Title: "Healthcheck ativo", Detail: "Endpoint /api/health pronto para probes de container", Confidence: "high"},
			{Severity: SeverityLow, Title: "Zero dependências externas", Detail: "Compilação estática rápida via stdlib", Confidence: "high"},
		},
		SourceContext: SourceContext{
			Files: []string{
				"README.md", "go.mod", "Makefile",
				"cmd/readkit/main.go", "internal/api/server.go",
				"internal/core/markdown.go", "internal/web/bento.go",
				"internal/scan/scan.go", "deploy/Dockerfile",
			},
		},
	}
}
