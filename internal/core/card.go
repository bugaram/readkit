package core

import (
	"fmt"
	"strings"
)

func ASCIIInfoCard(p Project) string {
	const width = 56
	const labelW = 9
	content := width - 4

	header := p.Title()
	if p.Owner != "" {
		header += "@" + p.Owner
	}
	header = clip(header, content-4)

	var lines []string
	lines = append(lines, "┌ "+header+" ─"+strings.Repeat("─", atLeast(0, width-5-len([]rune(header))))+"┐")
	for _, f := range p.Fields() {
		label := f.Label
		if label == "" {
			continue
		}
		if len([]rune(label)) > labelW {
			label = clip(label, labelW)
		}
		room := content - labelW - 2
		value := clip(f.Value, room)
		lines = append(lines, "│ "+label+strings.Repeat(" ", labelW-len([]rune(label)))+"  "+value+
			strings.Repeat(" ", atLeast(0, room-len([]rune(value))))+" │")
	}

	if prompts := p.Prompts(); len(prompts) > 0 {
		lines = append(lines, "├"+strings.Repeat("─", width-2)+"┤")
		for _, pr := range prompts {
			text := clip("$ "+pr, content)
			lines = append(lines, "│ "+text+strings.Repeat(" ", atLeast(0, content-len([]rune(text))))+" │")
		}
	}
	lines = append(lines, "└"+strings.Repeat("─", width-2)+"┘")
	return strings.Join(lines, "\n")
}

func (p Project) CardSection() string {
	return "```text\n" + ASCIIInfoCard(p) + "\n```"
}

func atLeast(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (p Project) Title() string {
	if strings.TrimSpace(p.Name) == "" {
		return tr(IsEnglish(p), "project", "projeto")
	}
	return p.Name
}

func (p Project) Slug() string {
	s := strings.ToLower(or(p.ID, p.Name))
	if s == "" {
		return "readkit"
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '.':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "readkit"
	}
	return out
}

func (p Project) Summary() string {
	return or(p.Tagline, clip(p.Description, 120))
}

func (p Project) metaLine() string {
	parts := []string{}
	if p.Owner != "" {
		parts = append(parts, p.Owner)
	}
	if p.Version != "" {
		parts = append(parts, p.Version)
	}
	if p.License != "" {
		parts = append(parts, p.License)
	}
	if p.Status != "" {
		parts = append(parts, string(p.Status))
	}
	return strings.Join(parts, " · ")
}

func (p Project) listenAddr() string {
	if p.Listen.Port == "" {
		return ""
	}
	return fmt.Sprintf("%s:%s", or(p.Listen.Host, "localhost"), p.Listen.Port)
}
