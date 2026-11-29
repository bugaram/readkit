package core

import (
	"fmt"
	"strings"
)

func tr(en bool, enText, ptText string) string {
	if en {
		return enText
	}
	return ptText
}

func Audit(p Project) AuditReport {
	en := IsEnglish(p)
	score := 0
	checks := make([]AuditItem, 0, 8)

	hasName := strings.TrimSpace(p.Name) != ""
	hasDesc := strings.TrimSpace(p.Description) != ""
	hasTag := strings.TrimSpace(p.Tagline) != ""
	hasOwnerOrRepo := strings.TrimSpace(p.Owner) != "" || strings.TrimSpace(p.RepoURL) != ""
	switch {
	case hasName && hasOwnerOrRepo && ((hasDesc && hasTag) || len([]rune(strings.TrimSpace(p.Description))) >= 20):
		score += 15
		checks = append(checks, AuditItem{
			ID:    "identity",
			Level: "pass",
			Title: tr(en, "Project identity and description defined", "Identidade e descrição do projeto definidas"),
		})
	case hasName && (hasDesc || hasTag):
		score += 8
		checks = append(checks, AuditItem{
			ID:         "identity",
			Level:      "warn",
			Title:      tr(en, "Partial identity or short description", "Identidade parcial ou descrição curta"),
			Suggestion: tr(en, "Add owner, repoUrl, tagline, and a fuller description.", "Adicione owner, repoUrl, tagline e uma descrição mais completa."),
		})
	default:
		checks = append(checks, AuditItem{
			ID:         "identity",
			Level:      "fail",
			Title:      tr(en, "Missing project identity or description", "Identidade ou descrição do projeto ausente"),
			Suggestion: tr(en, "Set project name, tagline, and description.", "Defina nome, tagline e descrição do projeto."),
		})
	}

	lic := strings.TrimSpace(p.License)
	switch {
	case lic != "" && !strings.EqualFold(lic, "NOASSERTION") && !strings.EqualFold(lic, "unknown"):
		score += 10
		checks = append(checks, AuditItem{
			ID:    "license",
			Level: "pass",
			Title: tr(en, "License specified ("+lic+")", "Licença especificada ("+lic+")"),
		})
	case lic != "":
		score += 3
		checks = append(checks, AuditItem{
			ID:         "license",
			Level:      "warn",
			Title:      tr(en, "Unrecognized license ("+lic+")", "Licença não identificada ("+lic+")"),
			Suggestion: tr(en, "Set an explicit SPDX license such as MIT or Apache-2.0.", "Defina uma licença SPDX explícita como MIT ou Apache-2.0."),
		})
	default:
		checks = append(checks, AuditItem{
			ID:         "license",
			Level:      "fail",
			Title:      tr(en, "License not defined", "Licença não definida"),
			Suggestion: tr(en, "Add a LICENSE file and set the license field.", "Adicione um arquivo LICENSE e preencha o campo license."),
		})
	}

	hasVer := strings.TrimSpace(p.Version) != ""
	hasStatus := strings.TrimSpace(string(p.Status)) != ""
	switch {
	case hasVer && hasStatus:
		score += 10
		checks = append(checks, AuditItem{
			ID:    "release",
			Level: "pass",
			Title: tr(en, "Version and release status defined", "Versão e status de release definidos"),
		})
	case hasVer || hasStatus:
		score += 5
		checks = append(checks, AuditItem{
			ID:         "release",
			Level:      "warn",
			Title:      tr(en, "Version or status missing", "Versão ou status ausente"),
			Suggestion: tr(en, "Set both version (e.g. v1.0.0) and status (stable/beta).", "Defina versão (ex.: v1.0.0) e status (stable/beta)."),
		})
	default:
		checks = append(checks, AuditItem{
			ID:         "release",
			Level:      "fail",
			Title:      tr(en, "Version and status missing", "Versão e status não informados"),
			Suggestion: tr(en, "Add version and status metadata for clearer release tracking.", "Informe versão e status para dar visibilidade da maturidade do projeto."),
		})
	}

	validCmds := 0
	for _, c := range p.Commands {
		if strings.TrimSpace(c.Command) != "" {
			validCmds++
		}
	}
	if validCmds > 0 {
		score += 15
		checks = append(checks, AuditItem{
			ID:    "quickstart",
			Level: "pass",
			Title: tr(en, fmt.Sprintf("%d quickstart command(s) documented", validCmds), fmt.Sprintf("%d comando(s) de início rápido documentado(s)", validCmds)),
		})
	} else {
		checks = append(checks, AuditItem{
			ID:         "quickstart",
			Level:      "fail",
			Title:      tr(en, "No quickstart commands found", "Nenhum comando de início rápido encontrado"),
			Suggestion: tr(en, "Document install, run, or test commands in commands.", "Documente comandos de instalação, execução ou teste em commands."),
		})
	}

	hasLang := strings.TrimSpace(p.PrimaryLanguage) != ""
	hasStackOrSec := len(p.Stack) > 0 || len(p.SecondaryLanguages) > 0
	switch {
	case hasLang && hasStackOrSec:
		score += 15
		checks = append(checks, AuditItem{
			ID:    "stack",
			Level: "pass",
			Title: tr(en, "Language and stack breakdown detected", "Linguagem principal e stack detectadas"),
		})
	case hasLang || hasStackOrSec:
		score += 8
		checks = append(checks, AuditItem{
			ID:         "stack",
			Level:      "warn",
			Title:      tr(en, "Partial language or stack information", "Informação parcial de linguagem ou stack"),
			Suggestion: tr(en, "Include primaryLanguage, stack, and language share data.", "Inclua primaryLanguage, stack e distribuição de linguagens."),
		})
	default:
		checks = append(checks, AuditItem{
			ID:         "stack",
			Level:      "fail",
			Title:      tr(en, "Stack and languages not detected", "Stack e linguagens não detectadas"),
			Suggestion: tr(en, "Specify primaryLanguage and key technologies in stack.", "Especifique primaryLanguage e as tecnologias principais em stack."),
		})
	}

	hasRoutes := len(p.APIRoutes) > 0
	hasTraffic := len(p.Traffic) > 0
	hasFiles := len(p.SourceContext.Files) > 0
	switch {
	case hasRoutes || hasTraffic || hasFiles:
		score += 15
		checks = append(checks, AuditItem{
			ID:    "architecture",
			Level: "pass",
			Title: tr(en, "Architecture context available", "Contexto de arquitetura disponível"),
		})
	case strings.TrimSpace(p.Listen.Port) != "":
		score += 7
		checks = append(checks, AuditItem{
			ID:         "architecture",
			Level:      "warn",
			Title:      tr(en, "Listen port set without routes or file tree", "Porta de escuta definida sem rotas ou árvore de arquivos"),
			Suggestion: tr(en, "Scan source files or define apiRoutes and traffic edges.", "Escaneie os arquivos fonte ou defina apiRoutes e traffic."),
		})
	default:
		checks = append(checks, AuditItem{
			ID:         "architecture",
			Level:      "fail",
			Title:      tr(en, "No routes, traffic, or source structure detected", "Nenhuma rota, tráfego ou estrutura de fontes detectada"),
			Suggestion: tr(en, "Provide sourceContext.files or apiRoutes to map architecture.", "Forneça sourceContext.files ou apiRoutes para mapear a arquitetura."),
		})
	}

	hasEnvConfig := len(p.EnvVars) > 0 || strings.TrimSpace(p.Listen.Port) != "" || hasConfigFile(p.SourceContext.Files)
	if hasEnvConfig {
		score += 10
		checks = append(checks, AuditItem{
			ID:    "env",
			Level: "pass",
			Title: tr(en, "Configuration and runtime context documented", "Configuração e contexto de execução documentados"),
		})
	} else {
		score += 5
		checks = append(checks, AuditItem{
			ID:         "env",
			Level:      "warn",
			Title:      tr(en, "No environment variables or runtime config documented", "Nenhuma variável de ambiente ou configuração documentada"),
			Suggestion: tr(en, "Add envVars or .env.example so contributors know required settings.", "Adicione envVars ou .env.example para documentar variáveis necessárias."),
		})
	}

	highCount, medCount := 0, 0
	for _, f := range p.Findings {
		switch f.Severity {
		case SeverityHigh:
			highCount++
		case SeverityMedium:
			medCount++
		}
	}
	switch {
	case highCount > 0:
		checks = append(checks, AuditItem{
			ID:         "findings",
			Level:      "fail",
			Title:      tr(en, fmt.Sprintf("%d high-severity finding(s) reported", highCount), fmt.Sprintf("%d achado(s) de severidade alta", highCount)),
			Suggestion: tr(en, "Resolve high-severity findings and FIXME/BUG markers before release.", "Resolva os achados de severidade alta e marcadores críticos antes da release."),
		})
	case medCount > 0:
		score += 5
		checks = append(checks, AuditItem{
			ID:         "findings",
			Level:      "warn",
			Title:      tr(en, fmt.Sprintf("%d medium-severity finding(s) reported", medCount), fmt.Sprintf("%d achado(s) de severidade média", medCount)),
			Suggestion: tr(en, "Review medium-severity items and convert open tasks into tracked issues.", "Revise os achados de severidade média e registre pendências em issues."),
		})
	default:
		score += 10
		checks = append(checks, AuditItem{
			ID:    "findings",
			Level: "pass",
			Title: tr(en, "No high or medium findings", "Sem achados críticos ou médios"),
		})
	}

	grade := auditGrade(score)
	highlights := buildAuditHighlights(p, checks, en)
	return AuditReport{
		Score:      score,
		Grade:      grade,
		Checks:     checks,
		Highlights: highlights,
	}
}

func hasConfigFile(files []string) bool {
	for _, f := range files {
		lower := strings.ToLower(strings.TrimSpace(f))
		switch {
		case strings.Contains(lower, ".env"),
			strings.HasSuffix(lower, "dockerfile"),
			strings.HasSuffix(lower, "makefile"),
			strings.HasSuffix(lower, "go.mod"),
			strings.HasSuffix(lower, "package.json"),
			strings.HasSuffix(lower, "cargo.toml"),
			strings.HasSuffix(lower, "pyproject.toml"),
			strings.HasSuffix(lower, "pubspec.yaml"):
			return true
		}
	}
	return false
}

func auditGrade(score int) string {
	switch {
	case score >= 90:
		return "A+"
	case score >= 80:
		return "A"
	case score >= 70:
		return "B"
	case score >= 55:
		return "C"
	default:
		return "D"
	}
}

func buildAuditHighlights(p Project, checks []AuditItem, en bool) []string {
	passed := 0
	for _, c := range checks {
		if c.Level == "pass" {
			passed++
		}
	}
	out := []string{
		tr(en, fmt.Sprintf("%d/%d checks passed", passed, len(checks)), fmt.Sprintf("%d/%d verificações aprovadas", passed, len(checks))),
	}
	if p.PrimaryLanguage != "" {
		if len(p.Stack) > 0 {
			out = append(out, tr(en,
				fmt.Sprintf("Primary language %s with %d stack items", p.PrimaryLanguage, len(p.Stack)),
				fmt.Sprintf("Linguagem principal %s com %d itens na stack", p.PrimaryLanguage, len(p.Stack)),
			))
		} else {
			out = append(out, tr(en, "Primary language: "+p.PrimaryLanguage, "Linguagem principal: "+p.PrimaryLanguage))
		}
	}
	if len(p.APIRoutes) > 0 {
		out = append(out, tr(en,
			fmt.Sprintf("%d HTTP route(s) mapped", len(p.APIRoutes)),
			fmt.Sprintf("%d rota(s) HTTP mapeada(s)", len(p.APIRoutes)),
		))
	}
	if len(p.EnvVars) > 0 {
		out = append(out, tr(en,
			fmt.Sprintf("%d environment variable(s) documented", len(p.EnvVars)),
			fmt.Sprintf("%d variável(is) de ambiente documentada(s)", len(p.EnvVars)),
		))
	}
	return out
}
