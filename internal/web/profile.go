package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

// ProfileSVG is the neofetch-style card: a terminal window with label/value
// rows, a palette strip and a prompt that types itself. It uses the same
// theme helpers as every other card, so custom palettes and styles propagate.
func ProfileSVG(p core.Project) string {
	t := resolveTheme(p)
	fields := p.Fields()
	if len(fields) > 9 {
		fields = fields[:9]
	}
	prompts := p.Prompts()
	if len(prompts) > 1 {
		prompts = prompts[:1]
	}

	const w = 760
	const headerH = 44
	const headBlock = 40
	const rowH = 24
	h := headerH + headBlock + len(fields)*rowH + 96
	mono := fontStack(t, "mono")

	user := or(p.Owner, "local")
	title := projectName(p) + "@" + user

	var b strings.Builder
	b.WriteString(svgHead(w, h, title))
	b.WriteString(`<defs>`)
	cardDefs(&b, "profile", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "profile", p, t, w, h)
	windowBar(&b, 0, 0, w, title, p, t)

	hy := headerH + 26
	fmt.Fprintf(&b, `<text x="28" y="%d" fill="%s" font-size="14.5" font-family="%s" font-weight="600">%s</text>`,
		hy, t.Accent2, mono, esc(title))
	lineW := float64(len([]rune(title))) * 8.7
	fmt.Fprintf(&b, `<rect x="28" y="%d" width="%.1f" height="1" fill="%s" fill-opacity="0.38"/>`, hy+7, minFloat(lineW, w-56), t.Accent2)

	for i, f := range fields {
		ry := headerH + headBlock + 22 + i*rowH
		label := strings.ToUpper(f.Label)
		if len([]rune(label)) > 9 {
			label = string([]rune(label)[:9])
		}
		fmt.Fprintf(&b, `<text x="28" y="%d" fill="%s" font-size="10" font-family="%s" font-weight="700" letter-spacing="0.8">%s</text>`,
			ry, t.Accent, mono, esc(label))
		fmt.Fprintf(&b, `<text x="118" y="%d" fill="%s" font-size="12" font-family="%s">%s</text>`,
			ry, rgba(t.Text, 0.8), mono, esc(clipRunes(f.Value, 78)))
	}

	palY := headerH + headBlock + 22 + len(fields)*rowH + 6
	swatches := []string{t.Accent, t.Accent2, rgba(t.Text, 0.75), rgba(t.Text, 0.4), t.OK, t.Muted}
	for i, c := range swatches {
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="12" height="12" rx="2" fill="%s"/>`, 28+i*16, palY, c)
	}

	py := palY + 42
	if len(prompts) > 0 {
		txt := clipRunes(prompts[0], 62)
		advance := float64(len([]rune(txt))) * 7.2
		const cycle = 7.0
		start := 0.8
		finish := start + 0.35 + float64(len([]rune(txt)))*0.035
		clipID := scopedID("profile", "typed", p)

		fmt.Fprintf(&b, `<text x="28" y="%d" fill="%s" font-size="13" font-family="%s">$</text>`, py, t.Accent, mono)
		fmt.Fprintf(&b, `<clipPath id="%s" clipPathUnits="userSpaceOnUse"><rect x="44" y="%d" width="%.0f" height="19"><animate attributeName="width" values="0;0;%.0f;%.0f" keyTimes="0;%.4f;%.4f;1" dur="%.0fs" repeatCount="indefinite"/></rect></clipPath>`,
			clipID, py-14, advance+8, advance+8, advance+8, start/cycle, finish/cycle, cycle)
		fmt.Fprintf(&b, `<text x="44" y="%d" fill="%s" font-size="13" font-family="%s" clip-path="url(#%s)">%s</text>`,
			py, rgba(t.Text, 0.76), mono, clipID, esc(txt))
		fmt.Fprintf(&b,
			`<g opacity="0"><animate attributeName="opacity" values="0;0;1;1" keyTimes="0;%.4f;%.4f;1" dur="%.0fs" repeatCount="indefinite"/><rect x="44" y="%d" width="6.5" height="13" rx="1.5" fill="%s"><animate attributeName="x" values="44;44;%.1f;%.1f" keyTimes="0;%.4f;%.4f;1" dur="%.0fs" repeatCount="indefinite"/><animate attributeName="opacity" values="0.9;0.12;0.9" dur="1.1s" repeatCount="indefinite"/></rect></g>`,
			start/cycle, start/cycle+0.002, cycle, py-11, t.Accent2,
			44.0+advance+1, 44.0+advance+1, start/cycle, finish/cycle, cycle)
	}

	b.WriteString(`</svg>`)
	return b.String()
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
