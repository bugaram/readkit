package core_test

import (
	"strings"
	"testing"

	"readkit/internal/core"
)

func TestBadgesHTML(t *testing.T) {
	p := core.Project{Name: "resong", Version: "v0.2.1", License: "MIT", Status: core.StatusStable, AccentPreset: "sand"}
	html := p.BadgesHTML()
	if !strings.HasPrefix(html, "<p align=\"center\">\n") {
		t.Fatalf("badge row malformada: %q", html)
	}
	lines := strings.Split(html, "\n")
	if len(lines) != 7 {
		t.Fatalf("esperadas 7 linhas, got %d: %q", len(lines), html)
	}
	want := []string{"license", "version", "status", "stars", "GitHub"}
	for i, label := range want {
		if !strings.Contains(lines[i+1], `alt="`+label+`"`) {
			t.Errorf("linha %d: esperado alt=%q, got %q", i, label, lines[i+1])
		}
	}
	if !strings.Contains(lines[1], "MIT-E2B77A") || !strings.Contains(lines[1], "labelColor=201912") {
		t.Errorf("cor da license: %q", lines[1])
	}
	if !strings.Contains(lines[2], "version-v0.2.1-A5834F") {
		t.Errorf("cor da version: %q", lines[2])
	}
	if !strings.Contains(lines[3], "status-stable-9DB8A2") {
		t.Errorf("cor do status: %q", lines[3])
	}
	if !strings.Contains(lines[4], "stars-0-989AA3") {
		t.Errorf("cor dos stars: %q", lines[4])
	}
	if !strings.Contains(lines[5], "GitHub-100%25-E2B77A") {
		t.Errorf("cor do GitHub: %q", lines[5])
	}
}

func TestMarkdownSections(t *testing.T) {
	p := core.Demo()
	md := p.Markdown()
	for _, want := range []string{
		`<h1 align="center">resong`, "./assets/hero.svg", "./assets/terminal.svg",
		"## API", "## Rede", "flowchart LR", "readkit.project/v1", "Host: `0.0.0.0:8080/http`",
		"## Como funciona", "## Estrutura", "### Detalhes das rotas", "## Configuração", "### Identidade", "### Visual", "### Conteúdo e operação", "### Tema atual",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("README não contém %q", want)
		}
	}
}

func TestTerminalSVG(t *testing.T) {
	p := core.Demo()
	svg := p.TerminalSVG()
	for _, want := range []string{"git clone https://github.com/fraudar/resong", "resolving deps", "animateTransform", "rk-line-5"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG não contém %q", want)
		}
	}
	if strings.Count(svg, `repeatCount="indefinite"`) < 7 {
		t.Error("animação não está em loop")
	}
}

func TestArchitecture(t *testing.T) {
	p := core.Demo()
	a := core.Architecture(p)
	if !strings.HasPrefix(a.Mermaid, "flowchart LR") {
		t.Fatalf("mermaid inválido: %q", a.Mermaid)
	}
	for _, want := range []string{"client[Cliente/IA]", "api[API HTTP]", "g_health", "docs[README/API/Rede]"} {
		if !strings.Contains(a.Mermaid, want) {
			t.Errorf("arquitetura não contém %q", want)
		}
	}
	if strings.Contains(a.Mermaid, "api --> api") {
		t.Error("arquitetura com aresta duplicada")
	}
}
