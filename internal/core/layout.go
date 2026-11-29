package core

import (
	"fmt"
	"strings"
)

type Field struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Layout struct {
	Header      string   `json:"header"`
	Align       string   `json:"align"`
	Divider     string   `json:"divider"`
	BadgeStyle  string   `json:"badgeStyle"`
	ThemeMode   Mode     `json:"themeMode,omitempty"`
	Collapsible bool     `json:"collapsible,omitempty"`
	Sections    []string `json:"sections"`
	Fields      []Field  `json:"fields"`
	Prompts     []string `json:"prompts"`
}

var AllSections = []string{
	"about", "badges", "topics", "features", "quickstart", "terminal",
	"stack", "architecture", "structure", "languages", "metrics",
	"findings", "api", "env", "traffic", "card", "how-it-works", "config",
}

var headerKinds = map[string]bool{
	"hero": true, "bento": true, "profile": true, "pulse": true,
	"ascii": true, "minimal": true, "none": true,
}

var aligns = map[string]bool{"center": true, "left": true}
var dividers = map[string]bool{"none": true, "line": true, "dots": true, "ascii": true}
var badgeStyles = map[string]bool{"flat-square": true, "flat": true, "plastic": true, "for-the-badge": true, "social": true}

const (
	MaxFields  = 12
	MaxPrompts = 4
)

func (l *Layout) Normalize() {
	l.Header = strings.ToLower(strings.TrimSpace(l.Header))
	if !headerKinds[l.Header] {
		l.Header = "hero"
	}
	l.Align = strings.ToLower(strings.TrimSpace(l.Align))
	if !aligns[l.Align] {
		l.Align = "center"
	}
	l.Divider = strings.ToLower(strings.TrimSpace(l.Divider))
	if !dividers[l.Divider] {
		l.Divider = "none"
	}
	l.BadgeStyle = strings.ToLower(strings.TrimSpace(l.BadgeStyle))
	if !badgeStyles[l.BadgeStyle] {
		l.BadgeStyle = "flat-square"
	}
	switch Mode(strings.ToLower(strings.TrimSpace(string(l.ThemeMode)))) {
	case ModeLight:
		l.ThemeMode = ModeLight
	case ModeAuto:
		l.ThemeMode = ModeAuto
	default:
		l.ThemeMode = ModeDark
	}

	if len(l.Sections) > 0 {
		seen := map[string]bool{}
		out := make([]string, 0, len(l.Sections))
		for _, s := range l.Sections {
			s = strings.ToLower(strings.TrimSpace(s))
			if !sectionKnown(s) || seen[s] {
				continue
			}
			seen[s] = true
			out = append(out, s)
		}
		if len(out) == 0 {
			l.Sections = nil
		} else {
			l.Sections = out
		}
	}

	if len(l.Fields) > MaxFields {
		l.Fields = l.Fields[:MaxFields]
	}
	for i := range l.Fields {
		l.Fields[i].Label = clip(strings.TrimSpace(l.Fields[i].Label), 40)
		l.Fields[i].Value = clip(strings.TrimSpace(l.Fields[i].Value), 120)
	}
	if len(l.Prompts) > MaxPrompts {
		l.Prompts = l.Prompts[:MaxPrompts]
	}
	for i := range l.Prompts {
		l.Prompts[i] = clip(strings.TrimSpace(l.Prompts[i]), 120)
	}
}

func sectionKnown(s string) bool {
	for _, k := range AllSections {
		if k == s {
			return true
		}
	}
	return false
}

func (l Layout) Has(section string) bool {
	if len(l.Sections) == 0 {
		return true
	}
	for _, s := range l.Sections {
		if s == section {
			return true
		}
	}
	return false
}

func (l Layout) HeaderKind() string {
	if l.Header == "" {
		return "hero"
	}
	return l.Header
}

func (l Layout) Explicit(section string) bool {
	for _, s := range l.Sections {
		if s == section {
			return true
		}
	}
	return false
}

func (l Layout) BadgeFlavor() string {
	if l.BadgeStyle == "" {
		return "flat-square"
	}
	return l.BadgeStyle
}

func (l Layout) DividerText() string {
	switch l.Divider {
	case "line":
		return "---"
	case "dots":
		return `<p align="center">· · ·</p>`
	case "ascii":
		return "```text\n────────────────────────────────\n```"
	}
	return ""
}

func (p Project) Fields() []Field {
	if len(p.Layout.Fields) > 0 {
		return p.Layout.Fields
	}
	var out []Field
	repo := p.Name
	if p.Owner != "" && p.Name != "" {
		repo = p.Owner + "/" + p.Name
	}
	if repo == "" {
		repo = "project"
	}
	out = append(out, Field{"repo", repo})

	if p.PrimaryLanguage != "" {
		share := ""
		if langs := p.languages(); len(langs) > 0 && langs[0].Percent > 0 {
			share = fmt.Sprintf(" %.0f%%", langs[0].Percent)
		}
		out = append(out, Field{"lang", p.PrimaryLanguage + share})
	}
	if len(p.Stack) > 0 {
		stack := p.Stack
		if len(stack) > 4 {
			stack = stack[:4]
		}
		names := make([]string, 0, len(stack))
		for _, s := range stack {
			names = append(names, StackName(s))
		}
		out = append(out, Field{"stack", strings.Join(names, " · ")})
	}
	if len(p.APIRoutes) > 0 {
		out = append(out, Field{"api", fmt.Sprintf("%d routes", len(p.APIRoutes))})
	}
	if p.Listen.Port != "" {
		host := or(p.Listen.Host, "localhost")
		out = append(out, Field{"listen", host + ":" + p.Listen.Port})
	}
	if p.Version != "" {
		out = append(out, Field{"version", p.Version})
	}
	if p.License != "" {
		out = append(out, Field{"license", p.License})
	}
	if p.Status != "" {
		out = append(out, Field{"status", string(p.Status)})
	}
	if len(p.SourceContext.Files) > 0 {
		out = append(out, Field{"files", fmt.Sprintf("%d", len(p.SourceContext.Files))})
	}
	return out
}

func (p Project) Prompts() []string {
	if len(p.Layout.Prompts) > 0 {
		return p.Layout.Prompts
	}
	var out []string
	if p.RepoURL != "" {
		out = append(out, "git clone "+p.RepoURL)
	}
	if len(p.Commands) > 0 && p.Commands[0].Command != "" {
		out = append(out, p.Commands[0].Command)
	}
	if len(out) == 0 {
		out = append(out, or(p.Name, "readkit")+" --help")
	}
	return out
}
