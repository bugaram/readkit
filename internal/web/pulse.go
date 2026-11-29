package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

// PulseSVG is a compact animated card that summarizes project identity,
// status, and language mix with the canonical theme tokens and scoped ids.
func PulseSVG(p core.Project) string {
	t := resolveTheme(p)
	name := projectName(p)
	version := projectVersion(p)
	tag := clipText(projectTagline(p), 42)
	langs := projectLanguages(p)
	top := langs[0]
	langName := top.Name
	langHex := pickLangColor(langName, top.Color, 0, p, t)

	const w, h, padX = 920, 200, 28
	versionW := float64(len([]rune(version)))*7.8 + 26
	sans := fontStack(t, "sans")
	mono := fontStack(t, "mono")

	var b strings.Builder
	b.WriteString(svgHead(w, h, "pulse "+name))
	b.WriteString(`<defs>`)
	cardDefs(&b, "pulse", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "pulse", p, t, w, h)
	fmt.Fprintf(&b, `<rect x="0" y="0" width="3" height="%d" fill="url(#%s)"/>`, h, scopedID("pulse", "acc", p))

	sectionTag(&b, padX, 42, "pulse", t)
	textLine(&b, padX, 78, clipText(name, 24), t.Text, fontStack(t, "display"), 22, 700, t)
	fmt.Fprintf(&b, `<rect x="%d" y="92" width="%.0f" height="24" rx="12" fill="%s" fill-opacity="0.16" stroke="%s" stroke-opacity="0.38"/>`,
		padX, versionW, t.Accent, t.Accent)
	fmt.Fprintf(&b, `<text x="%d" y="109" fill="%s" font-size="11" font-family="%s" font-weight="600">%s</text>`,
		padX+13, t.Accent2, mono, esc(version))
	textLine(&b, padX, 134, tag, rgba(t.Text, 0.42), sans, 12.5, 0, t)

	const rx, ry, rw, rh = 560, 28, 344, 144
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s" fill-opacity="0.72" stroke="%s" stroke-opacity="0.14"/>`,
		rx, ry, rw, rh, minInt(cardRadius(t), 12), t.Surface2, t.Text)
	fmt.Fprintf(&b, `<circle cx="%d" cy="66" r="10" fill="%s"><animate attributeName="r" values="6;14;6" dur="2.4s" repeatCount="indefinite"/><animate attributeName="opacity" values="0.85;0.2;0.85" dur="2.4s" repeatCount="indefinite"/></circle>`,
		rx+rw-22, t.Accent)
	fmt.Fprintf(&b, `<text x="%d" y="48" fill="%s" font-size="10" font-family="%s" font-weight="700" letter-spacing="1.2">STATUS</text>`, rx+18, rgba(t.Text, 0.36), sans)
	fmt.Fprintf(&b, `<text x="%d" y="70" fill="%s" font-size="16" font-family="%s" font-weight="600">%s</text>`,
		rx+18, t.Text, sans, esc(statusLabel(p.Status, core.IsEnglish(p))))
	fmt.Fprintf(&b, `<text x="%d" y="104" fill="%s" font-size="13" font-family="%s" font-weight="500">%s</text>`,
		rx+18, rgba(t.Text, 0.86), sans, esc(langName))
	fmt.Fprintf(&b, `<rect x="%d" y="116" width="%d" height="6" rx="3" fill="%s" fill-opacity="0.08"/>`, rx+18, rw-36, t.Text)
	fmt.Fprintf(&b, `<rect x="%d" y="116" width="%.1f" height="6" rx="3" fill="%s"/>`, rx+18, float64(rw-36)*top.Percent/100, langHex)
	fmt.Fprintf(&b, `<text x="%d" y="140" fill="%s" font-size="11.5" font-family="%s">%.1f%%</text>`,
		rx+18, rgba(t.Text, 0.4), mono, top.Percent)

	b.WriteString(`</svg>`)
	return b.String()
}
