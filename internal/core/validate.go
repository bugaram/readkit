package core

import (
	"fmt"
	"net"
	"regexp"
	"strings"
)

var validMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true,
	"DELETE": true, "HEAD": true, "OPTIONS": true,
}

var hostRe = regexp.MustCompile(`^[a-zA-Z0-9.\-:]+$`)

const (
	MaxNameLen       = 120
	MaxTextLen       = 20000
	MaxDescLen       = 2000
	MaxArrayItems    = 200
	MaxRoutes        = 200
	MaxCommands      = 100
	MaxFindings      = 200
	MaxMetrics       = 50
	MaxLanguages     = 30
	MaxFiles         = 500
	MaxTraffic       = 300
	MaxTerminalLines = 100
	MaxStackItems    = 50
	MaxTopics        = 50
	MaxFeatures      = 30
	MaxEnvVars       = 100
)

func (p *Project) Normalize() {
	p.ID = strings.TrimSpace(p.ID)
	p.Name = strings.TrimSpace(p.Name)
	p.Owner = strings.TrimSpace(p.Owner)
	p.RepoURL = strings.TrimSpace(p.RepoURL)
	p.Homepage = strings.TrimSpace(p.Homepage)
	p.Tagline = clip(strings.TrimSpace(p.Tagline), MaxDescLen)
	p.Description = clip(strings.TrimSpace(p.Description), MaxTextLen)
	p.Language = strings.ToLower(strings.TrimSpace(p.Language))
	if p.Language != "en" && p.Language != "pt" {
		p.Language = "en"
	}
	p.PrimaryLanguage = strings.TrimSpace(p.PrimaryLanguage)
	p.License = strings.TrimSpace(p.License)
	p.Version = strings.TrimSpace(p.Version)
	p.AccentPreset = strings.ToLower(strings.TrimSpace(p.AccentPreset))
	p.UpdatedAt = strings.TrimSpace(p.UpdatedAt)

	p.Stack = normalizeStrings(p.Stack, MaxStackItems, 60)
	p.Topics = normalizeStrings(p.Topics, MaxTopics, 60)
	p.Features = normalizeStrings(p.Features, MaxFeatures, 200)
	p.SourceContext.Files = normalizeStrings(p.SourceContext.Files, MaxFiles, 300)
	p.SourceContext.Notes = normalizeStrings(p.SourceContext.Notes, MaxArrayItems, 300)
	p.SourceContext.Readme = clip(p.SourceContext.Readme, MaxTextLen)
	p.SourceContext.Manifest = clip(p.SourceContext.Manifest, MaxTextLen)

	if len(p.SecondaryLanguages) > MaxLanguages {
		p.SecondaryLanguages = p.SecondaryLanguages[:MaxLanguages]
	}
	for i := range p.SecondaryLanguages {
		p.SecondaryLanguages[i].Name = strings.TrimSpace(p.SecondaryLanguages[i].Name)
		p.SecondaryLanguages[i].Color = strings.TrimSpace(p.SecondaryLanguages[i].Color)
		if p.SecondaryLanguages[i].Percent < 0 {
			p.SecondaryLanguages[i].Percent = 0
		}
		if p.SecondaryLanguages[i].Percent > 100 {
			p.SecondaryLanguages[i].Percent = 100
		}
	}

	if len(p.Commands) > MaxCommands {
		p.Commands = p.Commands[:MaxCommands]
	}
	for i := range p.Commands {
		p.Commands[i].Label = clip(strings.TrimSpace(p.Commands[i].Label), 80)
		p.Commands[i].Command = clip(strings.TrimSpace(p.Commands[i].Command), 500)
	}

	if len(p.Metrics) > MaxMetrics {
		p.Metrics = p.Metrics[:MaxMetrics]
	}
	for i := range p.Metrics {
		p.Metrics[i].Label = clip(strings.TrimSpace(p.Metrics[i].Label), 80)
		p.Metrics[i].Value = clip(strings.TrimSpace(p.Metrics[i].Value), 80)
		p.Metrics[i].Hint = clip(strings.TrimSpace(p.Metrics[i].Hint), 120)
	}

	if len(p.Findings) > MaxFindings {
		p.Findings = p.Findings[:MaxFindings]
	}
	for i := range p.Findings {
		p.Findings[i].Title = clip(strings.TrimSpace(p.Findings[i].Title), 160)
		p.Findings[i].Detail = clip(strings.TrimSpace(p.Findings[i].Detail), 500)
		p.Findings[i].Confidence = clip(strings.TrimSpace(p.Findings[i].Confidence), 40)
	}

	if len(p.APIRoutes) > MaxRoutes {
		p.APIRoutes = p.APIRoutes[:MaxRoutes]
	}
	for i := range p.APIRoutes {
		p.APIRoutes[i].Method = strings.ToUpper(strings.TrimSpace(p.APIRoutes[i].Method))
		p.APIRoutes[i].Path = normalizePath(p.APIRoutes[i].Path)
		p.APIRoutes[i].Summary = clip(strings.TrimSpace(p.APIRoutes[i].Summary), 200)
		p.APIRoutes[i].Group = clip(strings.TrimSpace(p.APIRoutes[i].Group), 80)
	}

	if len(p.Traffic) > MaxTraffic {
		p.Traffic = p.Traffic[:MaxTraffic]
	}
	for i := range p.Traffic {
		p.Traffic[i].From = clip(strings.TrimSpace(p.Traffic[i].From), 120)
		p.Traffic[i].To = clip(strings.TrimSpace(p.Traffic[i].To), 120)
		p.Traffic[i].Label = clip(strings.TrimSpace(p.Traffic[i].Label), 120)
	}

	if len(p.EnvVars) > MaxEnvVars {
		p.EnvVars = p.EnvVars[:MaxEnvVars]
	}
	for i := range p.EnvVars {
		p.EnvVars[i].Name = clip(strings.TrimSpace(p.EnvVars[i].Name), 80)
		p.EnvVars[i].Default = clip(strings.TrimSpace(p.EnvVars[i].Default), 120)
		p.EnvVars[i].Description = clip(strings.TrimSpace(p.EnvVars[i].Description), 240)
	}

	p.Listen.Host = strings.TrimSpace(p.Listen.Host)
	p.Listen.Port = strings.TrimSpace(p.Listen.Port)
	p.Listen.Protocol = strings.ToLower(strings.TrimSpace(p.Listen.Protocol))

	if len(p.TerminalLines) > MaxTerminalLines {
		p.TerminalLines = p.TerminalLines[:MaxTerminalLines]
	}
	for i := range p.TerminalLines {
		p.TerminalLines[i].Text = clip(strings.TrimSpace(p.TerminalLines[i].Text), 300)
		p.TerminalLines[i].Type = clip(strings.TrimSpace(p.TerminalLines[i].Type), 40)
	}

	p.Layout.Normalize()
}

func (p *Project) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("campo 'project.name' é obrigatório")
	}
	if len([]rune(p.Name)) > MaxNameLen {
		return fmt.Errorf("campo 'project.name' excede %d caracteres", MaxNameLen)
	}
	if len([]rune(p.Description)) > MaxTextLen {
		return fmt.Errorf("campo 'project.description' excede %d caracteres", MaxTextLen)
	}
	if len([]rune(p.SourceContext.Readme)) > MaxTextLen {
		return fmt.Errorf("campo 'project.sourceContext.readme' excede %d caracteres", MaxTextLen)
	}
	if len(p.APIRoutes) > MaxRoutes {
		return fmt.Errorf("campo 'project.apiRoutes' excede %d itens", MaxRoutes)
	}
	for i, r := range p.APIRoutes {
		if r.Method == "" || r.Path == "" {
			return fmt.Errorf("apiRoutes[%d]: method e path são obrigatórios", i)
		}
		if !validMethods[r.Method] {
			return fmt.Errorf("apiRoutes[%d]: método HTTP inválido: %s", i, r.Method)
		}
		if !strings.HasPrefix(r.Path, "/") {
			return fmt.Errorf("apiRoutes[%d]: path deve começar com '/'", i)
		}
	}
	if p.Listen.Port != "" {
		if len(p.Listen.Port) > 5 {
			return fmt.Errorf("listen.port inválido")
		}
		for _, c := range p.Listen.Port {
			if c < '0' || c > '9' {
				return fmt.Errorf("listen.port deve ser numérico")
			}
		}
	}
	if p.Listen.Host != "" {
		h := p.Listen.Host
		if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") {
			h = h[1 : len(h)-1]
		}
		if net.ParseIP(h) == nil && !hostRe.MatchString(h) {
			return fmt.Errorf("listen.host inválido")
		}
	}
	if p.Listen.Protocol != "" {
		switch p.Listen.Protocol {
		case "http", "https", "tcp", "udp", "grpc", "ws", "wss":
		default:
			return fmt.Errorf("listen.protocol inválido: %s", p.Listen.Protocol)
		}
	}
	return nil
}

func clip(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func normalizeStrings(in []string, maxItems, maxLen int) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = clip(strings.TrimSpace(v), maxLen)
		if v == "" {
			continue
		}
		k := strings.ToLower(v)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, v)
		if len(out) >= maxItems {
			break
		}
	}
	return out
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	if len(path) > 300 {
		path = clip(path, 300)
	}
	return path
}
