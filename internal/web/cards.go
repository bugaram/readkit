package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

// LanguagesSVG renders a compact language distribution with canonical theme
// tokens, scoped SVG ids, and the configured icon/pattern/border style.
func LanguagesSVG(p core.Project) string {
	t := resolveTheme(p)
	langs := projectLanguages(p)
	if len(langs) > 6 {
		langs = langs[:6]
	}

	const w, padX = 760, 28
	const headH, rowH, padB = 54, 32, 16
	h := headH + len(langs)*rowH + padB
	sans := fontStack(t, "sans")
	mono := fontStack(t, "mono")

	count := fmt.Sprintf("%d linguagens", len(langs))
	if len(langs) == 1 {
		count = "1 linguagem"
	}

	var b strings.Builder
	b.WriteString(svgHead(w, h, "linguagens"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "languages", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "languages", p, t, w, h)

	fmt.Fprintf(&b, `<text x="%d" y="31" fill="%s" font-size="9.5" font-family="%s" font-weight="700" letter-spacing="1.4">LINGUAGENS</text>`, padX, rgba(t.Text, 0.34), sans)
	fmt.Fprintf(&b, `<text x="%d" y="31" text-anchor="end" fill="%s" font-size="11.5" font-family="%s">%s</text>`, w-padX, rgba(t.Text, 0.3), mono, esc(count))
	fmt.Fprintf(&b, `<line x1="%d" y1="44" x2="%d" y2="44" stroke="%s" stroke-opacity="0.08"/>`, padX, w-padX, t.Text)

	barX, barW := 336.0, 326.0
	for i, l := range langs {
		top := float64(headH + i*rowH)
		base := top + 21
		c := pickLangColor(l.Name, l.Color, i, p, t)

		if !renderIcon(&b, l.Name, float64(padX), top+8, 16, c, t) {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.5" fill="%s"/>`, float64(padX)+7, base-4, c)
		}

		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="%s" font-size="13.5" font-family="%s" font-weight="500">%s</text>`,
			float64(padX)+27, base, rgba(t.Text, 0.88), sans, esc(l.Name))
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="4" rx="2" fill="%s" fill-opacity="0.08"/>`, barX, base-7, barW, t.Text)
		if fill := barW * l.Percent / 100; fill > 0 {
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="4" rx="2" fill="%s"/>`, barX, base-7, fill, c)
		}
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" text-anchor="end" fill="%s" font-size="11.5" font-family="%s">%.1f%%</text>`,
			w-padX, base, rgba(t.Text, 0.46), mono, l.Percent)
	}

	b.WriteString(`</svg>`)
	return b.String()
}

// StatsSVG renders four typographic metrics. It stays at 760x118 so GitHub
// previews keep a predictable aspect ratio.
func StatsSVG(p core.Project) string {
	t := resolveTheme(p)
	metrics := p.Metrics
	if len(metrics) == 0 {
		metrics = []core.Metric{
			{Label: "Stars", Value: fmt.Sprintf("%d", p.Stars), Hint: "no GitHub"},
			{Label: "Forks", Value: fmt.Sprintf("%d", p.Forks), Hint: "no GitHub"},
			{Label: "APIs", Value: fmt.Sprintf("%d", len(p.APIRoutes)), Hint: "rotas detectadas"},
			{Label: "Linguagens", Value: fmt.Sprintf("%d", len(p.SecondaryLanguages)+1), Hint: "no repositório"},
		}
	}
	if len(metrics) > 4 {
		metrics = metrics[:4]
	}

	const w, h, padX = 760, 118, 28
	colW := float64(w-2*padX) / float64(len(metrics))
	sans := fontStack(t, "sans")
	mono := fontStack(t, "mono")

	var b strings.Builder
	b.WriteString(svgHead(w, h, "números do projeto"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "stats", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "stats", p, t, w, h)

	for i, m := range metrics {
		x := float64(padX) + float64(i)*colW
		if i > 0 {
			fmt.Fprintf(&b, `<line x1="%.1f" y1="26" x2="%.1f" y2="%d" stroke="%s" stroke-opacity="0.07"/>`, x-14, x-14, h-26, t.Text)
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="38" fill="%s" font-size="9.5" font-family="%s" font-weight="700" letter-spacing="1.3">%s</text>`,
			x, rgba(t.Text, 0.36), sans, esc(strings.ToUpper(m.Label)))

		value := clipText(m.Value, 9)
		size := 25.0
		if len([]rune(value)) > 5 {
			size = 19
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="72" fill="%s" font-size="%.0f" font-family="%s" font-weight="600" letter-spacing="-0.4">%s</text>`,
			x, t.Text, size, mono, esc(value))
		if m.Hint != "" {
			fmt.Fprintf(&b, `<text x="%.1f" y="92" fill="%s" font-size="11.5" font-family="%s">%s</text>`,
				x, rgba(t.Text, 0.38), sans, esc(clipText(m.Hint, int(colW/6.2))))
		}
	}

	b.WriteString(`</svg>`)
	return b.String()
}

// RuntimeSVG shows detected routes, method colors, a deterministic latency
// visualization, and the real listen address from the project payload.
func RuntimeSVG(p core.Project) string {
	t := resolveTheme(p)
	routes := p.APIRoutes
	if len(routes) > 5 {
		routes = routes[:5]
	}
	addr := or(p.Listen.Host, "127.0.0.1") + ":" + or(p.Listen.Port, "8080")
	proto := or(p.Listen.Protocol, "http")

	const w = 760
	const headerH, colsH, rowH, footerH = 44, 26, 28, 34
	h := headerH + colsH + len(routes)*rowH + footerH
	sans := fontStack(t, "sans")
	mono := fontStack(t, "mono")

	var b strings.Builder
	b.WriteString(svgHead(w, h, "servidor "+addr))
	b.WriteString(`<defs>`)
	cardDefs(&b, "runtime", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "runtime", p, t, w, h)
	windowBar(&b, 0, 0, w, projectName(p), p, t)

	cy := headerH + 18
	fmt.Fprintf(&b, `<text x="28" y="%d" fill="%s" font-size="9.5" font-family="%s" font-weight="700" letter-spacing="1.2">MÉTODO</text>`, cy, rgba(t.Text, 0.34), sans)
	fmt.Fprintf(&b, `<text x="92" y="%d" fill="%s" font-size="9.5" font-family="%s" font-weight="700" letter-spacing="1.2">ROTA</text>`, cy, rgba(t.Text, 0.34), sans)
	fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-size="9.5" font-family="%s" font-weight="700" letter-spacing="1.2">STATUS</text>`, w-196, cy, rgba(t.Text, 0.34), sans)
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" fill="%s" font-size="9.5" font-family="%s" font-weight="700" letter-spacing="1.2">LATÊNCIA</text>`, w-28, cy, rgba(t.Text, 0.34), sans)

	y0 := headerH + colsH
	for i, r := range routes {
		y := y0 + i*rowH + rowH/2 + 4
		if i > 0 {
			fmt.Fprintf(&b, `<line x1="28" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-opacity="0.07"/>`, y0+i*rowH, w-28, y0+i*rowH, t.Text)
		}
		mc := methodColor(r.Method, t)
		fmt.Fprintf(&b, `<rect x="28" y="%d" width="46" height="18" rx="5" fill="%s" fill-opacity="0.16"/>`, y-13, mc)
		fmt.Fprintf(&b, `<text x="51" y="%d" text-anchor="middle" fill="%s" font-size="10" font-family="%s" font-weight="700">%s</text>`,
			y-1, mc, mono, esc(strings.ToUpper(r.Method)))
		fmt.Fprintf(&b, `<text x="92" y="%d" fill="%s" font-size="12.5" font-family="%s">%s</text>`, y, rgba(t.Text, 0.82), mono, esc(r.Path))
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-size="12" font-family="%s">200</text>`, w-196, y, rgba(t.OK, 0.88), mono)

		lat := 6 + (len([]rune(r.Path))*7+len(r.Method)*11)%32
		wide := float64(lat) / 48 * 58
		if wide > 58 {
			wide = 58
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="58" height="3" rx="1.5" fill="%s" fill-opacity="0.09"/>`, w-158, y-3, t.Text)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="3" rx="1.5" fill="%s"/>`, w-158, y-3, wide, mc)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" fill="%s" font-size="11.5" font-family="%s">%d ms</text>`, w-28, y, rgba(t.Text, 0.46), mono, lat)
	}

	fy := h - 14
	fmt.Fprintf(&b, `<line x1="1" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-opacity="0.08"/>`, h-footerH, w-1, h-footerH, t.Text)
	fmt.Fprintf(&b, `<text x="28" y="%d" fill="%s" font-size="11.5" font-family="%s">listening on %s</text>`, fy, rgba(t.Text, 0.44), mono, esc(addr))
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" fill="%s" font-size="11.5" font-family="%s">%s</text>`, w-28, fy, rgba(t.Text, 0.28), mono, esc(proto))
	b.WriteString(`</svg>`)
	return b.String()
}
