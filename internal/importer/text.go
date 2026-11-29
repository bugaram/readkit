package importer

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"readkit/internal/core"
	"readkit/internal/scan"
)

var (
	nameRe = regexp.MustCompile(`(?i)^\s*(?:#{1,2}\s+|name\s*[:=]\s*|project\s*[:=]\s*)(.+)$`)
	descRe = regexp.MustCompile(`(?i)^\s*description\s*[:=]\s*(.+)$`)
	langRe = regexp.MustCompile(`(?i)^\s*(?:language|linguagem)\s*[:=]\s*(.+)$`)
)

func FromText(input string) core.Project {
	var name, description, language string
	for _, raw := range strings.Split(input, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if m := descRe.FindStringSubmatch(line); len(m) > 1 && description == "" {
			description = strings.Trim(m[1], " \"'`")
			continue
		}
		if m := langRe.FindStringSubmatch(line); len(m) > 1 && language == "" {
			language = core.StackName(strings.Trim(m[1], " \"'`"))
			continue
		}
		if m := nameRe.FindStringSubmatch(line); len(m) > 1 && name == "" {
			candidate := strings.Trim(m[1], " #*`'\"")
			if len(candidate) < 80 && !strings.Contains(candidate, " ") {
				name = candidate
			} else if strings.HasPrefix(line, "#") {
				name = candidate
			}
		}
	}
	if name == "" {
		sc := bufio.NewScanner(strings.NewReader(input))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") || strings.HasPrefix(line, "$") {
				continue
			}
			if len(line) < 60 && !strings.HasSuffix(line, ".") {
				name = strings.Trim(line, " `\"'")
				break
			}
		}
	}
	if language == "" {
		language = scan.Language(input)
	}

	routes := scan.Routes(input)
	commands := scan.Commands(input)
	findings := scan.Findings(input)
	listen := scan.Listen(input)
	stack := scan.Stack(nil, input)

	p := core.Project{
		ID:              slug(name),
		Name:            or(name, "projeto"),
		PrimaryLanguage: language,
		Description:     description,
		Tagline:         or(description, "Projeto organizado automaticamente pela Readkit API"),
		Version:         or(scan.Version(input), "v0.1.0"),
		License:         or(scan.License(input), "MIT"),
		Status:          core.StatusStable,
		AccentPreset:    "indigo",
		Commands:        commands,
		Findings:        findings,
		APIRoutes:       routes,
		Listen:          listen,
		Stack:           stack,
		SourceContext: core.SourceContext{
			Readme: input,
			Notes:  []string{"Importado de texto pela Readkit API"},
		},
	}
	p.Metrics = []core.Metric{
		{Label: "APIs", Value: strconv.Itoa(len(routes)), Hint: "rotas detectadas"},
		{Label: "Comandos", Value: strconv.Itoa(len(commands)), Hint: "no quick start"},
		{Label: "Findings", Value: strconv.Itoa(len(findings)), Hint: "pontos de atenção"},
	}
	for _, r := range routes {
		p.Traffic = append(p.Traffic, core.TrafficEdge{From: "cliente", To: r.Path, Label: r.Method})
	}
	p.TerminalLines = terminalLines(p)
	return p
}

func slug(s string) string {
	var b strings.Builder
	lower := strings.ToLower(s)
	for _, r := range lower {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' || r == '_' {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func or(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func terminalLines(p core.Project) []core.TerminalLine {
	repo := p.RepoURL
	if repo == "" {
		repo = "https://github.com/fraudar/" + p.ID
	}
	return []core.TerminalLine{
		{Text: fmt.Sprintf("%s · %s", p.Name, or(p.Owner, "GitHub")), Type: "muted"},
		{Text: "GI", Type: "accent"},
		{Text: "$ git clone " + repo, Type: "command"},
		{Text: fmt.Sprintf("added %s %s", p.Name, p.Version), Type: "muted"},
		{Text: "$ cd " + p.Name, Type: "info"},
		{Text: "resolving deps", Type: "spinner"},
	}
}
