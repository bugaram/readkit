package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

func HeroSVG(p core.Project) string {
	t := resolveTheme(p)
	name := projectName(p)
	tag := clipText(projectTagline(p), 58)
	version := projectVersion(p)

	type tline struct{ kind, text string }
	lines := []tline{}
	for i, l := range p.TerminalLines {
		if i >= 3 {
			break
		}
		kind := "info"
		switch strings.ToLower(strings.TrimSpace(l.Type)) {
		case "cmd", "command", "input":
			kind = "cmd"
		case "ok", "success":
			kind = "ok"
		}
		lines = append(lines, tline{kind, strings.TrimSpace(l.Text)})
	}
	if len(lines) == 0 {
		cmd := name + " generate ./repo"
		if len(p.Commands) > 0 && strings.TrimSpace(p.Commands[0].Command) != "" {
			cmd = p.Commands[0].Command
		}
		lines = []tline{
			{"cmd", cmd},
			{"ok", "README.md pronto · 15 assets gerados"},
			{"info", name + " " + version},
		}
	}

	const W, H = 900, 220
	const wx, wy, ww, wh = 490, 24, 384, 172
	const titleH = 34
	mono := fontStack(t, "mono")
	sans := fontStack(t, "sans")
	display := fontStack(t, "display")

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="100%%" role="img" aria-label="%s banner">`, W, H, esc(name)))
	b.WriteString(`<defs>`)
	cardDefs(&b, "hero", p, t, W, H)
	fmt.Fprintf(&b, `<linearGradient id="%s" x1="0" y1="0" x2="0.35" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="62%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient>`,
		scopedID("hero", "name", p), t.Text, t.Text, t.Accent2)
	fmt.Fprintf(&b, `<linearGradient id="%s" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="%s" stop-opacity="0.95"/><stop offset="100%%" stop-color="%s" stop-opacity="0.25"/></linearGradient>`,
		scopedID("hero", "rail", p), t.Accent2, t.Accent)
	fmt.Fprintf(&b, `<linearGradient id="%s" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="%s" stop-opacity="0"/><stop offset="100%%" stop-color="%s" stop-opacity="0.8"/></linearGradient>`,
		scopedID("hero", "fade", p), t.Canvas, t.Canvas)
	b.WriteString(`</defs>`)
	cardFrame(&b, "hero", p, t, W, H)
	fmt.Fprintf(&b, `<rect x="320" width="220" height="%d" fill="url(#%s)"/>`, H, scopedID("hero", "fade", p))
	fmt.Fprintf(&b, `<rect x="0" y="0" width="3" height="%d" fill="url(#%s)"/>`, H, scopedID("hero", "rail", p))

	fmt.Fprintf(&b, `<text x="51" y="103" fill="url(#%s)" font-size="%d" font-family="%s" font-weight="800" letter-spacing="-2.2">%s</text>`,
		scopedID("hero", "name", p), titleFontSize(name, 56), display, esc(clipText(name, 22)))
	fmt.Fprintf(&b, `<text x="53" y="134" fill="%s" font-size="15.5" font-family="%s">%s</text>`, rgba(t.Text, 0.56), sans, esc(tag))

	mx := 52.0
	pillW := float64(len([]rune(version)))*7.8 + 26
	fmt.Fprintf(&b, `<rect x="%.0f" y="147" width="%.0f" height="27" rx="13.5" fill="%s" fill-opacity="0.16" stroke="%s" stroke-opacity="0.38"/>`,
		mx, pillW, t.Accent, t.Accent)
	fmt.Fprintf(&b, `<text x="%.0f" y="165.5" fill="%s" font-size="12.5" font-family="%s" font-weight="600">%s</text>`,
		mx+13, t.Accent2, mono, esc(version))
	mx += pillW + 16

	meta := []string{}
	if p.Owner != "" {
		meta = append(meta, "por "+p.Owner)
	}
	if p.License != "" {
		meta = append(meta, p.License)
	}
	if len(meta) > 0 {
		line := strings.Join(meta, "   ·   ")
		fmt.Fprintf(&b, `<text x="%.0f" y="165" fill="%s" font-size="12.5" font-family="%s">%s</text>`,
			mx, rgba(t.Text, 0.42), sans, esc(clipText(line, 40)))
	}

	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s" fill-opacity="0.86" stroke="%s" stroke-opacity="0.16"/>`,
		wx, wy, ww, wh, cardRadius(t), t.Canvas, t.Text)
	windowBar(&b, wx, wy, ww, "zsh", p, t)

	x0 := wx + 22
	const cycle = 9.0
	for i, l := range lines {
		ly := wy + 64 + i*32
		txt := clipText(l.text, 42)
		advance := float64(len([]rune(txt))) * 7.2
		textW := advance + 8
		start := 1.0 + float64(i)*1.7
		finish := start + 0.3 + float64(len([]rune(txt)))*0.035
		clipID := scopedID("hero", fmt.Sprintf("type%d", i), p)

		prefix, prefixColor, textColor := "↳", rgba(t.Text, 0.28), rgba(t.Text, 0.45)
		prefixSize := 13
		switch l.kind {
		case "cmd":
			prefix, prefixColor, textColor = "$", t.Accent, t.Accent2
		case "ok":
			prefix, prefixColor, textColor = "✓", t.OK, rgba(t.Text, 0.58)
			prefixSize = 12
		}

		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-size="%d" font-family="%s">%s</text>`, x0, ly, prefixColor, prefixSize, mono, prefix)
		fmt.Fprintf(&b, `<clipPath id="%s" clipPathUnits="userSpaceOnUse"><rect x="%d" y="%d" width="%.0f" height="19"><animate attributeName="width" values="0;0;%.0f;%.0f" keyTimes="0;%.3f;%.3f;1" dur="%.0fs" repeatCount="indefinite"/></rect></clipPath>`,
			clipID, x0+16, ly-14, textW, textW, textW, start/cycle, finish/cycle, cycle)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-size="13" font-family="%s" clip-path="url(#%s)">%s</text>`,
			x0+16, ly, textColor, mono, clipID, esc(txt))

		cx0 := float64(x0 + 16)
		cx1 := cx0 + advance + 1
		gate := fmt.Sprintf(`values="0;0;1;1" keyTimes="0;%.4f;%.4f;1" dur="%.0fs" repeatCount="indefinite"`, start/cycle, start/cycle+0.002, cycle)
		if i < len(lines)-1 {
			gate = fmt.Sprintf(`values="0;0;1;1;0;0" keyTimes="0;%.4f;%.4f;%.4f;%.4f;1" dur="%.0fs" repeatCount="indefinite"`,
				start/cycle, start/cycle+0.002, finish/cycle, finish/cycle+0.02, cycle)
		}
		fmt.Fprintf(&b, `<g opacity="0"><animate attributeName="opacity" %s/><rect x="%.1f" y="%d" width="6.5" height="13" rx="1.5" fill="%s"><animate attributeName="x" values="%.1f;%.1f;%.1f;%.1f" keyTimes="0;%.4f;%.4f;1" dur="%.0fs" repeatCount="indefinite"/><animate attributeName="opacity" values="0.9;0.12;0.9" dur="1.1s" repeatCount="indefinite"/></rect></g>`,
			gate, cx0, ly-11, t.Accent2, cx0, cx0, cx1, cx1, start/cycle, finish/cycle, cycle)
	}

	b.WriteString(`</svg>`)
	return b.String()
}

func FindingsSVG(p core.Project) string {
	t := resolveTheme(p)
	findings := p.Findings
	if len(findings) == 0 {
		findings = []core.Finding{
			{Severity: core.SeverityLow, Title: "Nenhum finding crítico", Detail: "Varredura inicial sem alertas críticos.", Confidence: "high"},
		}
	}
	if len(findings) > 5 {
		findings = findings[:5]
	}

	const W = 760
	const padX = 28
	const headerH = 60
	const rowH = 56
	H := headerH + len(findings)*rowH + 20

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="100%%" role="img" aria-label="findings">`, W, H)
	b.WriteString(`<defs>`)
	cardDefs(&b, "findings", p, t, W, H)
	b.WriteString(`</defs>`)
	cardFrame(&b, "findings", p, t, W, H)
	sectionTag(&b, padX, 38, "findings", t)

	for i, f := range findings {
		y := headerH + i*rowH
		if i > 0 {
			fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-opacity="0.08" stroke-width="1"/>`,
				padX, y, W-padX, y, t.Text)
		}

		sevColor := t.OK
		sevLabel := "LOW"
		switch f.Severity {
		case core.SeverityHigh:
			sevColor = t.Err
			sevLabel = "HIGH"
		case core.SeverityMedium:
			sevColor = t.Warn
			sevLabel = "MED"
		}
		pillW := 42.0
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.0f" height="20" rx="5" fill="%s" fill-opacity="0.18"/>`, padX, y+12, pillW, sevColor)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" fill="%s" font-size="10" font-family="%s" font-weight="700">%s</text>`,
			float64(padX)+pillW/2, y+26, sevColor, fontStack(t, "mono"), sevLabel)

		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="%s" font-size="13.5" font-family="%s" font-weight="600">%s</text>`,
			float64(padX)+pillW+12, y+26, t.Text, fontStack(t, "sans"), esc(clipText(f.Title, 62)))
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="%s" font-size="12" font-family="%s">%s</text>`,
			float64(padX)+pillW+12, y+45, rgba(t.Text, 0.4), fontStack(t, "sans"), esc(clipText(f.Detail, 72)))

		if f.Confidence == "high" {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="4" fill="%s" opacity="0.7"/>`, W-padX-4, y+22, t.OK)
		}
	}

	b.WriteString(`</svg>`)
	return b.String()
}
