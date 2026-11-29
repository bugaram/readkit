package core

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

func esc(s string) string {
	s = strings.ReplaceAll(s, "-", "--")
	s = strings.ReplaceAll(s, "_", "__")
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func hex(c string) string { return strings.TrimPrefix(c, "#") }

func cell(v string) string {
	v = strings.ReplaceAll(v, "|", "\\|")
	v = strings.ReplaceAll(v, "`", "")
	v = strings.Join(strings.Fields(v), " ")
	if v == "" {
		return "—"
	}
	return v
}

func mSafe(v string) string {
	r := strings.NewReplacer("[", " ", "]", " ", "{", " ", "}", " ", "(", " ", ")", " ",
		"<", " ", ">", " ", "|", " ", "\"", " ", "'", " ", "`", " ", "#", " ", "%", " ", "\\", " ")
	v = r.Replace(v)
	v = strings.Join(strings.Fields(v), " ")
	if v == "" {
		return "-"
	}
	return v
}

func mID(v string) string {
	v = mSafe(v)
	var b strings.Builder
	for _, r := range v {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "node"
	}
	return b.String()
}

func compact(n int) string {
	switch {
	case n >= 1000000:
		return fmt.Sprintf("%.1fm", float64(n)/1000000)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

func (p Project) languages() []Language {
	out := append([]Language(nil), p.SecondaryLanguages...)
	if p.PrimaryLanguage != "" {
		found := false
		for _, l := range out {
			if strings.EqualFold(l.Name, p.PrimaryLanguage) {
				found = true
				break
			}
		}
		if !found {
			used := 0.0
			for _, l := range out {
				used += l.Percent
			}
			primary := 100 - used
			if primary < 0 {
				primary = 0
			}
			out = append([]Language{{Name: p.PrimaryLanguage, Percent: primary}}, out...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Percent > out[j].Percent })
	return out
}

func or(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func routeUse(r APIRoute, en bool) string {
	p := strings.ToLower(r.Path)
	switch {
	case strings.Contains(p, "health"):
		return tr(en, "Availability check; does not require authentication and responds quickly.", "Verificação de disponibilidade; não exige autenticação e responde rapidamente.")
	case strings.Contains(p, "generate"), strings.Contains(p, "readme"):
		return tr(en, "Receives project metadata and returns ready-to-publish Markdown, badges, and SVGs.", "Recebe os dados do projeto e devolve Markdown, badges e SVGs prontos para publicar.")
	case strings.Contains(p, "import"):
		return tr(en, "Receives a URL or text input and returns a structured `Project`.", "Recebe uma URL ou texto e devolve um `Project` estruturado.")
	case strings.Contains(p, "audit"):
		return tr(en, "Evaluates project documentation readiness and returns a deterministic `AuditReport`.", "Avalia a prontidão da documentação e devolve um `AuditReport` determinístico.")
	case strings.EqualFold(r.Method, "GET"):
		return tr(en, "Reads a resource; use query parameters to filter when needed.", "Leitura de um recurso; use query params para filtrar quando necessário.")
	case strings.EqualFold(r.Method, "POST"):
		return tr(en, "Creates or triggers an operation; send a JSON payload.", "Criação ou disparo de uma operação; envie o payload como JSON.")
	case strings.EqualFold(r.Method, "DELETE"):
		return tr(en, "Removes the resource identified in the route.", "Remoção do recurso identificado na rota.")
	default:
		return tr(en, "Updates the resource identified in the route.", "Atualização do recurso identificado na rota.")
	}
}

func howItWorks(p Project) string {
	en := IsEnglish(p)
	var b strings.Builder
	b.WriteString(tr(en, "## How it works\n\n", "## Como funciona\n\n"))
	b.WriteString(tr(en,
		"Documentation is built in four deterministic stages. Each stage uses real project data and can be invoked independently via the API.\n\n",
		"A documentação é montada em quatro etapas. Cada uma usa os dados reais do projeto e pode ser executada de forma isolada pela API.\n\n",
	))
	b.WriteString(tr(en,
		"| Stage | Input | What happens | Output |\n|:--|:--|:--|:--|\n",
		"| Etapa | Entrada | O que acontece | Saída |\n|:--|:--|:--|:--|\n",
	))
	b.WriteString(tr(en,
		"| 1. Import | GitHub URL or text | Reads metadata, license, languages, README, tree, and key files | `Project` |\n",
		"| 1. Importar | URL do GitHub ou texto | Lê metadados, licença, linguagens, README, árvore e arquivos relevantes | `Project` |\n",
	))
	b.WriteString(tr(en,
		"| 2. Scan | Project files | Detects HTTP routes, host/port, commands, stack, env vars, and findings | Structured data |\n",
		"| 2. Escanear | Arquivos do projeto | Detecta rotas HTTP, host/porta, comandos, stack, variáveis e findings | Dados estruturados |\n",
	))
	b.WriteString(tr(en,
		"| 3. Compose | `Project` | Renders Markdown sections, Mermaid diagrams, badges, and SVGs | README + assets |\n",
		"| 3. Compor | `Project` | Monta Markdown com seções, diagramas Mermaid, badges e SVGs | README + assets |\n",
	))
	b.WriteString(tr(en,
		"| 4. Publish | Artifacts | Writes `README.md` and `assets/*.svg` to the repository | GitHub docs |\n",
		"| 4. Publicar | Artefatos | Grava `README.md` e `assets/*.svg` no repositório | Documentação no GitHub |\n",
	))
	if len(p.SourceContext.Files) > 0 {
		fmt.Fprintf(&b, "\n%s: %s.", tr(en, "Sources used in scan", "Fontes usadas na varredura"), strings.Join(codeList(p.SourceContext.Files), ", "))
	}
	return b.String()
}

func codeList(items []string) []string {
	out := make([]string, 0, len(items))
	for _, x := range items {
		out = append(out, "`"+x+"`")
	}
	return out
}

func structureSection(p Project, align string) string {
	tree := StructureTree(p)
	if tree == "" {
		return ""
	}
	en := IsEnglish(p)
	var b strings.Builder
	b.WriteString(tr(en, "## Structure\n\n", "## Estrutura\n\n"))
	b.WriteString(tr(en,
		"Relevant files detected during scan. Use this view to locate entrypoints, configuration, routes, and documentation.\n\n",
		"Arquivos relevantes identificados na varredura. Use esta visão para localizar entrypoints, configuração, rotas e documentação.\n\n",
	))
	b.WriteString(p.assetBlock("structure", tr(en, "structure", "estrutura"), align))
	b.WriteString("\n\n")
	if p.Layout.Collapsible {
		fmt.Fprintf(&b, "<details>\n<summary>%s</summary>\n\n```text\n%s\n```\n\n</details>",
			tr(en, "File tree", "Árvore de arquivos"), tree)
	} else {
		b.WriteString("```text\n" + tree + "\n```")
	}
	return b.String()
}

func imageBlock(src, alt, align string) string {
	safeAlt := XMLSafe(alt)
	if align == "left" {
		return fmt.Sprintf(`<img src="%s" alt="%s" width="100%%" />`, src, safeAlt)
	}
	return fmt.Sprintf(`<p align="center"><img src="%s" alt="%s" width="100%%" /></p>`, src, safeAlt)
}

func (p Project) assetBlock(name, alt, align string) string {
	if p.Layout.ThemeMode == ModeAuto {
		safeAlt := XMLSafe(alt)
		pic := fmt.Sprintf(
			`<picture><source media="(prefers-color-scheme: dark)" srcset="./assets/%s-dark.svg"><source media="(prefers-color-scheme: light)" srcset="./assets/%s-light.svg"><img src="./assets/%s.svg" alt="%s" width="100%%" /></picture>`,
			name, name, name, safeAlt,
		)
		if align == "left" {
			return pic
		}
		return `<p align="center">` + pic + `</p>`
	}
	return imageBlock("./assets/"+name+".svg", alt, align)
}

func (p Project) joinSections(s []string) string {
	divider := p.Layout.DividerText()
	lines := strings.Split(strings.Join(s, "\n\n"), "\n")
	out := make([]string, 0, len(lines)+8)
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") && divider != "" && len(out) > 0 {
			for len(out) > 0 && out[len(out)-1] == "" {
				out = out[:len(out)-1]
			}
			out = append(out, "", divider, "")
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n") + "\n"
}

func configuration(p Project) string {
	en := IsEnglish(p)
	var b strings.Builder
	b.WriteString(tr(en, "## Configuration\n\n", "## Configuração\n\n"))
	b.WriteString(tr(en,
		"Document generation is driven by the `Project` payload sent to `/api/generate`. Generation is deterministic and has zero external runtime dependencies.\n\n",
		"A configuração do documento é feita pelo objeto `Project` enviado a `/api/generate`. O fluxo de geração é determinístico e não depende de gateway externo.\n\n",
	))
	b.WriteString(tr(en, "### Identity\n\n", "### Identidade\n\n"))
	b.WriteString(tr(en, "| Field | Type | Description |\n|:--|:--|:--|\n", "| Campo | Tipo | Descrição |\n|:--|:--|:--|\n"))
	b.WriteString(tr(en, "| `name` | string | Project name |\n", "| `name` | string | Nome do projeto |\n"))
	b.WriteString(tr(en, "| `owner` | string | Organization or author |\n", "| `owner` | string | Organização ou autor |\n"))
	b.WriteString(tr(en, "| `version` | string | Version shown in badges and title |\n", "| `version` | string | Versão exibida nos badges e no título |\n"))
	b.WriteString(tr(en, "| `license` | string | License shown in badge and footer |\n", "| `license` | string | Licença exibida no badge e rodapé |\n"))
	b.WriteString(tr(en, "| `status` | string | `stable`, `beta`, `experimental`, or `archived` |\n", "| `status` | string | `stable`, `beta`, `experimental` ou `archived` |\n"))
	b.WriteString(tr(en, "| `tagline` | string | Short summary below title |\n", "| `tagline` | string | Resumo curto abaixo do título |\n"))
	b.WriteString(tr(en, "| `description` | string | Primary project description |\n", "| `description` | string | Descrição principal |\n"))
	b.WriteString(tr(en, "| `repoUrl` | string | Repository URL |\n", "| `repoUrl` | string | Link do repositório |\n"))
	b.WriteString(tr(en, "| `homepage` | string | Website or docs URL |\n", "| `homepage` | string | Site ou documentação |\n"))
	b.WriteString(tr(en, "| `topics` | string[] | Project tags |\n", "| `topics` | string[] | Tags do projeto |\n"))

	b.WriteString(tr(en, "\n### Visual\n\n", "\n### Visual\n\n"))
	b.WriteString(tr(en, "| Field | Type | Description |\n|:--|:--|:--|\n", "| Campo | Tipo | Descrição |\n|:--|:--|:--|\n"))
	b.WriteString(tr(en, "| `accentPreset` | string | Built-in palette preset name |\n", "| `accentPreset` | string | Nome da paleta predefinida |\n"))
	b.WriteString(tr(en, "| `customTheme.mode` | string | `dark`, `light`, or `auto` |\n", "| `customTheme.mode` | string | `dark`, `light` ou `auto` |\n"))
	b.WriteString(tr(en, "| `customTheme.accent` | string | Primary color |\n", "| `customTheme.accent` | string | Cor principal |\n"))
	b.WriteString(tr(en, "| `customTheme.accent2` | string | Secondary color |\n", "| `customTheme.accent2` | string | Cor secundária |\n"))
	b.WriteString(tr(en, "| `customTheme.canvas` | string | Background canvas |\n", "| `customTheme.canvas` | string | Fundo |\n"))
	b.WriteString(tr(en, "| `customTheme.surface` | string | Card surface |\n", "| `customTheme.surface` | string | Superfície de cards |\n"))
	b.WriteString(tr(en, "| `customTheme.text` | string | Foreground text |\n", "| `customTheme.text` | string | Texto |\n"))
	b.WriteString(tr(en, "| `customTheme.ok` | string | Positive state |\n", "| `customTheme.ok` | string | Estado positivo |\n"))
	b.WriteString(tr(en, "| `customTheme.warn` | string | Warning state |\n", "| `customTheme.warn` | string | Estado de atenção |\n"))
	b.WriteString(tr(en, "| `customTheme.err` | string | Error state |\n", "| `customTheme.err` | string | Estado de erro |\n"))
	b.WriteString(tr(en, "| `customTheme.font` | string | Font family |\n", "| `customTheme.font` | string | Família tipográfica |\n"))
	b.WriteString(tr(en, "| `customTheme.iconStyle` | string | Icon style |\n", "| `customTheme.iconStyle` | string | Estilo de ícones |\n"))
	b.WriteString(tr(en, "| `customTheme.radius` | number | Border radius |\n", "| `customTheme.radius` | number | Raio de borda |\n"))
	b.WriteString(tr(en, "| `customTheme.glow` | number | Glow intensity |\n", "| `customTheme.glow` | number | Intensidade de brilho |\n"))

	b.WriteString(tr(en, "\n### Content & operation\n\n", "\n### Conteúdo e operação\n\n"))
	b.WriteString(tr(en, "| Field | Type | Description |\n|:--|:--|:--|\n", "| Campo | Tipo | Descrição |\n|:--|:--|:--|\n"))
	b.WriteString(tr(en, "| `stack` | string[] | Core technologies |\n", "| `stack` | string[] | Tecnologias principais |\n"))
	b.WriteString(tr(en, "| `features` | string[] | Key highlights |\n", "| `features` | string[] | Funcionalidades em destaque |\n"))
	b.WriteString(tr(en, "| `secondaryLanguages` | object[] | Languages with `name`, `percent`, `color` |\n", "| `secondaryLanguages` | object[] | Linguagens com `name`, `percent`, `color` |\n"))
	b.WriteString(tr(en, "| `commands` | object[] | Commands with `label` and `command` |\n", "| `commands` | object[] | Comandos com `label` e `command` |\n"))
	b.WriteString(tr(en, "| `envVars` | object[] | Environment variables with `name`, `default`, `required`, `description` |\n", "| `envVars` | object[] | Variáveis de ambiente com `name`, `default`, `required`, `description` |\n"))
	b.WriteString(tr(en, "| `apiRoutes` | object[] | Routes with `method`, `path`, `summary`, `group` |\n", "| `apiRoutes` | object[] | Rotas com `method`, `path`, `summary`, `group` |\n"))
	b.WriteString(tr(en, "| `listen` | object | `host`, `port`, `protocol` |\n", "| `listen` | object | `host`, `port`, `protocol` |\n"))
	b.WriteString(tr(en, "| `traffic` | object[] | Edges with `from`, `to`, `label` |\n", "| `traffic` | object[] | Arestas com `from`, `to`, `label` |\n"))
	b.WriteString(tr(en, "| `metrics` | object[] | Metrics with `label`, `value`, `hint` |\n", "| `metrics` | object[] | Métricas com `label`, `value`, `hint` |\n"))
	b.WriteString(tr(en, "| `findings` | object[] | Findings with `severity`, `title`, `detail`, `confidence` |\n", "| `findings` | object[] | Achados com `severity`, `title`, `detail`, `confidence` |\n"))
	b.WriteString(tr(en, "| `sourceContext.files` | string[] | Scanned source files |\n", "| `sourceContext.files` | string[] | Arquivos relevantes usados na varredura |\n"))

	t := ResolveTheme(p)
	b.WriteString(tr(en, "\n### Active theme\n\n", "\n### Tema atual\n\n"))
	b.WriteString(tr(en, "| Field | Value |\n|:--|:--|\n", "| Campo | Valor |\n|:--|:--|\n"))
	fmt.Fprintf(&b, "| `accentPreset` | `%s` |\n", t.Name)
	fmt.Fprintf(&b, "| `mode` | `%s` |\n", string(p.Layout.ThemeMode))
	fmt.Fprintf(&b, "| `accent` | %s |\n", themeValue(t.Accent))
	fmt.Fprintf(&b, "| `accent2` | %s |\n", themeValue(t.Accent2))
	fmt.Fprintf(&b, "| `canvas` | %s |\n", themeValue(t.Canvas))
	fmt.Fprintf(&b, "| `surface` | %s |\n", themeValue(t.Surface))
	fmt.Fprintf(&b, "| `text` | %s |\n", themeValue(t.Text))
	fmt.Fprintf(&b, "| `font` | %s |\n", themeValue(t.Font))
	fmt.Fprintf(&b, "| `iconStyle` | %s |\n", themeValue(t.IconStyle))
	fmt.Fprintf(&b, "| `radius` | `%d` |\n", t.Radius)
	fmt.Fprintf(&b, "| `glow` | `%d` |", t.Glow)
	return b.String()
}

func themeValue(v string) string {
	if strings.TrimSpace(v) == "" {
		return "—"
	}
	return "`" + cell(v) + "`"
}

func (p Project) Markdown() string {
	en := IsEnglish(p)
	var s []string
	align := p.Layout.Align
	if align == "" {
		align = "center"
	}

	title := XMLSafe(p.Title())
	if p.Version != "" {
		s = append(s, fmt.Sprintf(`<h1 align="%s">%s <sub>%s</sub></h1>`, align, title, XMLSafe(p.Version)))
	} else {
		s = append(s, fmt.Sprintf(`<h1 align="%s">%s</h1>`, align, title))
	}
	if p.Tagline != "" {
		s = append(s, fmt.Sprintf(`<p align="%s">%s</p>`, align, XMLSafe(p.Tagline)))
	}
	if p.Layout.Has("badges") {
		s = append(s, p.BadgesHTML())
	}

	switch p.Layout.HeaderKind() {
	case "bento":
		s = append(s, p.assetBlock("bento", p.Title()+" bento", align))
	case "pulse":
		s = append(s, p.assetBlock("pulse", p.Title()+" pulse", align))
	case "profile":
		s = append(s, p.assetBlock("profile", p.Title()+" profile", align))
	case "ascii":
		s = append(s, p.CardSection())
	case "minimal", "none":
	default:
		s = append(s, p.assetBlock("hero", p.Title(), align))
	}

	if p.Description != "" && p.Layout.Has("about") {
		s = append(s, tr(en, "## About", "## Sobre")+"\n\n"+p.Description)
	}
	if len(p.Topics) > 0 && p.Layout.Has("topics") {
		s = append(s, strings.Join(codeList(p.Topics), " "))
	}
	if len(p.Features) > 0 && p.Layout.Has("features") {
		var fb strings.Builder
		fb.WriteString(tr(en, "## Features", "## Funcionalidades"))
		for _, f := range p.Features {
			if strings.TrimSpace(f) != "" {
				fb.WriteString("\n- " + strings.TrimSpace(f))
			}
		}
		s = append(s, fb.String())
	}
	if p.Layout.Explicit("how-it-works") || (p.ID == "readkit" && p.Layout.Has("how-it-works")) {
		s = append(s, howItWorks(p))
	}
	if len(p.Commands) > 0 && p.Layout.Has("quickstart") {
		var b strings.Builder
		b.WriteString(tr(en, "## Quick start\n\n", "## Início rápido\n\n"))
		for i, c := range p.Commands {
			if i > 0 {
				b.WriteString("\n\n")
			}
			label := or(c.Label, tr(en, "Command", "Comando"))
			fmt.Fprintf(&b, "**%s**\n\n```sh\n%s\n```", label, c.Command)
		}
		s = append(s, b.String())
	}
	if p.Layout.Has("terminal") {
		s = append(s, p.assetBlock("terminal", "terminal", align))
	}
	if len(p.Stack) > 0 && p.Layout.Has("stack") {
		seen := map[string]bool{}
		var items []string
		for _, x := range p.Stack {
			n := StackName(x)
			if n != "" && !seen[n] {
				seen[n] = true
				items = append(items, "`"+n+"`")
			}
		}
		if len(items) > 0 {
			s = append(s, "## Stack\n\n"+p.assetBlock("stack", "stack", align)+"\n\n"+strings.Join(items, " · "))
		}
	}
	if p.Layout.Has("architecture") {
		a := Architecture(p)
		var ab strings.Builder
		ab.WriteString(tr(en, "## Architecture\n\n", "## Arquitetura\n\n"))
		ab.WriteString(tr(en,
			"Diagram generated from detected routes and sources. `client` represents consumers and agents, `api` the HTTP layer, `core` domain rules, and `docs` published artifacts.\n\n",
			"Diagrama gerado a partir das rotas e fontes detectadas. `cliente` representa consumidores e agentes, `api` a camada HTTP, `core` as regras de domínio e `docs` os artefatos publicados.\n\n",
		))
		ab.WriteString(p.assetBlock("architecture", tr(en, "architecture", "arquitetura"), align))
		ab.WriteString("\n\n")
		if p.Layout.Collapsible {
			fmt.Fprintf(&ab, "<details>\n<summary>%s</summary>\n\n```mermaid\n%s\n```\n\n</details>",
				tr(en, "Mermaid diagram", "Diagrama Mermaid"), a.Mermaid)
		} else {
			ab.WriteString("```mermaid\n" + a.Mermaid + "\n```")
		}
		s = append(s, ab.String())
	}
	if sec := structureSection(p, align); sec != "" && p.Layout.Has("structure") {
		s = append(s, sec)
	}
	if p.Layout.Has("languages") {
		langs := p.languages()
		var lb strings.Builder
		lb.WriteString(tr(en, "## Languages\n\n", "## Linguagens\n\n"))
		lb.WriteString(p.assetBlock("languages", tr(en, "languages", "linguagens"), align))
		if len(langs) > 0 {
			lb.WriteString(tr(en, "\n\n| Language | Share |\n|:--|:--:|", "\n\n| Linguagem | Participação |\n|:--|:--:|"))
			for _, l := range langs {
				fmt.Fprintf(&lb, "\n| %s | %.1f%% |", cell(l.Name), l.Percent)
			}
		}
		s = append(s, lb.String())
	}
	if len(p.Metrics) > 0 && p.Layout.Has("metrics") {
		var mb strings.Builder
		mb.WriteString(tr(en, "## Metrics\n\n", "## Métricas\n\n"))
		mb.WriteString(p.assetBlock("stats", tr(en, "metrics", "métricas"), align))
		mb.WriteString(tr(en, "\n\n| Metric | Value | Note |\n|:--|:--|:--|", "\n\n| Métrica | Valor | Nota |\n|:--|:--|:--|"))
		for _, m := range p.Metrics {
			fmt.Fprintf(&mb, "\n| %s | **%s** | %s |", cell(m.Label), cell(m.Value), cell(m.Hint))
		}
		s = append(s, mb.String())
	}
	if len(p.Findings) > 0 && p.Layout.Has("findings") {
		var fb strings.Builder
		fb.WriteString(tr(en, "## Findings\n\n", "## Achados\n\n"))
		fb.WriteString(p.assetBlock("findings", tr(en, "findings", "achados"), align))
		fb.WriteString(tr(en, "\n\n| Severity | Item | Detail |\n|:--|:--|:--|", "\n\n| Severidade | Ponto | Detalhe |\n|:--|:--|:--|"))
		for _, f := range p.Findings {
			fmt.Fprintf(&fb, "\n| %s | %s | %s |", cell(string(f.Severity)), cell(f.Title), cell(f.Detail))
		}
		s = append(s, fb.String())
	}
	if len(p.EnvVars) > 0 && p.Layout.Has("env") {
		var eb strings.Builder
		eb.WriteString(tr(en, "## Environment variables\n\n", "## Variáveis de ambiente\n\n"))
		eb.WriteString(tr(en, "| Variable | Default | Required | Description |\n|:--|:--|:--|:--|", "| Variável | Padrão | Obrigatória | Descrição |\n|:--|:--|:--|:--|"))
		for _, e := range p.EnvVars {
			def := "—"
			if strings.TrimSpace(e.Default) != "" {
				def = "`" + cell(e.Default) + "`"
			}
			req := tr(en, "no", "não")
			if e.Required {
				req = tr(en, "yes", "sim")
			}
			fmt.Fprintf(&eb, "\n| `%s` | %s | %s | %s |", cell(e.Name), def, req, cell(e.Description))
		}
		s = append(s, eb.String())
	}
	if p.Layout.Has("api") {
		var rt strings.Builder
		rt.WriteString("## API\n\n")
		if len(p.APIRoutes) == 0 {
			rt.WriteString(tr(en,
				"No HTTP routes were detected in the imported sources. When present, they appear here with method, path, description, and group — always read from code.\n\nTo add routes manually, populate `apiRoutes` in `Project` before generating.",
				"Nenhuma rota HTTP foi detectada nos fontes importados. Quando existirem, elas aparecem aqui com método, caminho, descrição e grupo — sempre lidos do código.\n\nPara incluir uma rota manualmente, preencha `apiRoutes` no `Project` antes de gerar.",
			))
			s = append(s, rt.String())
		} else {
			rt.WriteString(tr(en,
				"Each route below was detected in source code. Use the table as an index and the details section for usage.\n\n| Method | Route | Description | Group |\n|:--|:--|:--|:--|",
				"Cada rota abaixo foi detectada no código-fonte. Use a tabela como índice e a seção de detalhes para entender o uso de cada uma.\n\n| Método | Rota | Descrição | Grupo |\n|:--|:--|:--|:--|",
			))
			for _, r := range p.APIRoutes {
				fmt.Fprintf(&rt, "\n| %s | `%s` | %s | %s |", cell(r.Method), cell(r.Path), cell(r.Summary), cell(r.Group))
			}
			var dt strings.Builder
			if p.Layout.Collapsible {
				fmt.Fprintf(&dt, "<details>\n<summary>%s</summary>", tr(en, "Route details", "Detalhes das rotas"))
			} else {
				dt.WriteString(tr(en, "### Route details", "### Detalhes das rotas"))
			}
			for _, r := range p.APIRoutes {
				summary := or(r.Summary, tr(en, "Operation exposed by the service.", "Operação exposta pelo serviço."))
				group := cell(or(r.Group, "api"))
				if en {
					fmt.Fprintf(&dt, "\n\n#### `%s %s`\n\n%s\n\n- **Group:** `%s`\n- **Usage:** %s", cell(r.Method), cell(r.Path), summary, group, routeUse(r, true))
				} else {
					fmt.Fprintf(&dt, "\n\n#### `%s %s`\n\n%s\n\n- **Grupo:** `%s`\n- **Uso:** %s", cell(r.Method), cell(r.Path), summary, group, routeUse(r, false))
				}
			}
			if p.Layout.Collapsible {
				dt.WriteString("\n\n</details>")
			}
			s = append(s, rt.String(), dt.String())
		}
	}
	if p.Layout.Has("traffic") && (len(p.Traffic) > 0 || (p.Listen.Host != "" && p.Listen.Port != "")) {
		traffic := []string{"flowchart LR"}
		for _, e := range p.Traffic {
			traffic = append(traffic, fmt.Sprintf("  %s -->|%s| %s", mID(e.From), mSafe(e.Label), mID(e.To)))
		}
		net := fmt.Sprintf("Host: `%s:%s/%s`", or(p.Listen.Host, "localhost"), or(p.Listen.Port, "80"), or(p.Listen.Protocol, "http"))
		net += "\n\n" + tr(en,
			"Listening address detected in source code. Clients and agents connect here; each edge shows caller, target, and operation.",
			"Endereço de escuta encontrado no código. Clientes e agentes chegam por aqui; cada aresta do diagrama mostra quem chama quem e com qual operação.",
		)
		if len(p.Traffic) > 0 {
			net += "\n\n```mermaid\n" + strings.Join(traffic, "\n") + "\n```"
		}
		s = append(s, tr(en, "## Network", "## Rede")+"\n\n"+net)
	}
	if p.Layout.Explicit("card") {
		s = append(s, tr(en, "## Card", "## Cartão")+"\n\n"+p.CardSection())
	}
	if p.Layout.Explicit("config") || (p.ID == "readkit" && p.Layout.Has("config")) {
		s = append(s, configuration(p))
	}

	var footerParts []string
	switch {
	case p.License != "" && p.Owner != "":
		footerParts = append(footerParts, fmt.Sprintf("%s © %s", XMLSafe(p.License), XMLSafe(p.Owner)))
	case p.License != "":
		footerParts = append(footerParts, XMLSafe(p.License))
	case p.Owner != "":
		footerParts = append(footerParts, fmt.Sprintf("© %s", XMLSafe(p.Owner)))
	}
	if p.Homepage != "" {
		label := strings.TrimPrefix(strings.TrimPrefix(p.Homepage, "https://"), "http://")
		footerParts = append(footerParts, fmt.Sprintf(`<a href="%s">%s</a>`, XMLSafe(p.Homepage), XMLSafe(label)))
	}
	if p.RepoURL != "" {
		footerParts = append(footerParts, fmt.Sprintf(`<a href="%s">%s</a>`, XMLSafe(p.RepoURL), tr(en, "repository", "repositório")))
	}
	if len(footerParts) == 0 {
		footerParts = append(footerParts, XMLSafe(p.Title()))
	}
	s = append(s, "---\n<sub>"+strings.Join(footerParts, " · ")+"</sub>")
	return p.joinSections(s)
}
