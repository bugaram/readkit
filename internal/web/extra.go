package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

func svgHead(w, h int, label string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="100%%" role="img" aria-label="%s">`, w, h, esc(label))
}

func textLine(b *strings.Builder, x, y float64, text, color, font string, size float64, weight int, t theme) {
	textLineAnchor(b, x, y, text, color, font, size, weight, t, "")
}

func textLineEnd(b *strings.Builder, x, y float64, text, color, font string, size float64, weight int, t theme) {
	textLineAnchor(b, x, y, text, color, font, size, weight, t, "end")
}

func textLineAnchor(b *strings.Builder, x, y float64, text, color, font string, size float64, weight int, t theme, anchor string) {
	attr := ""
	if weight > 0 {
		attr = fmt.Sprintf(` font-weight="%d"`, weight)
	}
	if anchor != "" {
		attr += fmt.Sprintf(` text-anchor="%s"`, anchor)
	}
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" fill="%s" font-size="%.1f" font-family="%s"%s>%s</text>`,
		x, y, color, size, font, attr, esc(text))
	_ = t
}

func BannerSVG(p core.Project) string {
	t := resolveTheme(p)
	const w, h = 900, 220
	var b strings.Builder
	b.WriteString(svgHead(w, h, projectName(p)+" banner"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "banner", p, t, w, h)
	fmt.Fprintf(&b, `<linearGradient id="%s" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient>`, scopedID("banner", "title", p), t.Text, t.Accent2)
	b.WriteString(`</defs>`)
	cardFrame(&b, "banner", p, t, w, h)
	fmt.Fprintf(&b, `<rect x="0" y="0" width="4" height="%d" fill="url(#%s)"/>`, h, scopedID("banner", "acc", p))
	fmt.Fprintf(&b, `<circle cx="828" cy="34" r="96" fill="%s" opacity="%.2f"/>`, t.Accent, 0.08+glowFactor(t)*0.12)
	fmt.Fprintf(&b, `<circle cx="850" cy="196" r="72" fill="%s" opacity="%.2f"/>`, t.Accent2, 0.06+glowFactor(t)*0.1)

	sectionTag(&b, 52, 52, "readkit / banner", t)
	textLine(&b, 52, 112, clipText(projectName(p), 20), "url(#"+scopedID("banner", "title", p)+")", fontStack(t, "display"), 46, 800, t)
	textLine(&b, 54, 143, clipText(projectTagline(p), 62), rgba(t.Text, 0.6), fontStack(t, "sans"), 15, 0, t)

	pill(&b, 52, 165, projectVersion(p), rgba(t.Accent, 0.18), t.Accent, t.Accent2, 1, 0.5, t)
	pill(&b, 190, 165, strings.ToUpper(string(p.Status)), rgba(t.OK, 0.14), t.OK, t.OK, 1, 0.4, t)
	if p.License != "" {
		pill(&b, 330, 165, p.License, rgba(t.Text, 0.06), t.Muted, rgba(t.Text, 0.72), 1, 0.3, t)
	}

	langs := projectLanguages(p)
	for i, l := range langs {
		if i >= 3 {
			break
		}
		x := 590.0
		y := 88.0 + float64(i)*38
		c := pickLangColor(l.Name, l.Color, i, p, t)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="5" rx="2.5" fill="%s" fill-opacity="0.12"/>`, x, y+4, 250.0, t.Text)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="5" rx="2.5" fill="%s"/>`, x, y+4, 250.0*l.Percent/100, c)
		textLine(&b, x, y, clipText(l.Name, 14), rgba(t.Text, 0.7), fontStack(t, "sans"), 11, 600, t)
		textLine(&b, x+250, y, fmt.Sprintf("%.0f%%", l.Percent), rgba(t.Text, 0.45), fontStack(t, "mono"), 11, 0, t)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func BentoSVG(p core.Project) string {
	t := resolveTheme(p)
	const w, h = 760, 300
	var b strings.Builder
	b.WriteString(svgHead(w, h, projectName(p)+" bento"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "bento", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "bento", p, t, w, h)
	sectionTag(&b, 28, 34, "project atlas", t)

	type cell struct {
		x, y, w, h int
		label      string
		value      string
		hint       string
		accent     bool
	}
	metrics := p.Metrics
	if len(metrics) > 4 {
		metrics = metrics[:4]
	}
	cells := []cell{
		{28, 52, 340, 92, "PROJECT", clipText(projectName(p), 18), projectOwner(p), true},
		{382, 52, 350, 92, "VERSION", projectVersion(p), string(p.Status), false},
	}
	for i, m := range metrics {
		cells = append(cells, cell{28 + (i%2)*354, 150 + (i/2)*74, 340, 68, strings.ToUpper(clipText(m.Label, 16)), clipText(m.Value, 12), clipText(m.Hint, 28), i == 0})
	}
	for _, c := range cells {
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s" fill-opacity="%.2f" stroke="%s" stroke-opacity="%.2f"/>`,
			c.x, c.y, c.w, c.h, minInt(cardRadius(t), 14), t.Surface2, 0.78, t.Text, 0.1)
		fill := t.Accent2
		if c.accent {
			fill = t.Accent
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="3" height="%d" rx="1.5" fill="%s"/>`, c.x, c.y+12, c.h-24, fill)
		valueY, hintY := 48, c.h-14
		if c.h <= 72 {
			valueY, hintY = 46, 62
		}
		textLine(&b, float64(c.x+16), float64(c.y+22), c.label, rgba(t.Text, 0.4), fontStack(t, "sans"), 9.5, 700, t)
		textLine(&b, float64(c.x+16), float64(c.y+valueY), c.value, t.Text, fontStack(t, "display"), 21, 700, t)
		if c.hint != "" {
			textLine(&b, float64(c.x+16), float64(c.y+hintY), c.hint, rgba(t.Text, 0.38), fontStack(t, "mono"), 10.5, 0, t)
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func StackSVG(p core.Project) string {
	t := resolveTheme(p)
	stack := p.Stack
	if len(stack) == 0 {
		stack = []string{p.PrimaryLanguage}
	}
	topics := p.Topics
	const w = 760
	rows := (len(stack)+5)/6 + (len(topics)+6)/7
	if rows < 2 {
		rows = 2
	}
	h := 66 + rows*44 + 16
	var b strings.Builder
	b.WriteString(svgHead(w, h, "stack e tópicos"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "stack", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "stack", p, t, w, h)
	sectionTag(&b, 28, 32, "stack & topics", t)

	x, y := 28.0, 62.0
	for i, s := range stack {
		label := core.StackName(s)
		advance := pill(&b, x, y, label, rgba(t.Accent, 0.12), t.Accent, t.Accent2, 1, 0.45, t)
		x += advance + 8
		if x+advance > w-28 {
			x = 28
			y += 38
		}
		_ = i
	}
	y += 50
	sectionTag(&b, 28, int(y)-8, "topics", t)
	x = 28
	y += 14
	for _, topic := range topics {
		if x > w-120 {
			x = 28
			y += 36
		}
		advance := pill(&b, x, y, clipText(topic, 18), rgba(t.Text, 0.05), t.Muted, rgba(t.Text, 0.68), 1, 0.3, t)
		x += advance + 8
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func StructureSVG(p core.Project) string {
	t := resolveTheme(p)
	files := p.SourceContext.Files
	if len(files) > 9 {
		files = files[:9]
	}
	const w = 760
	h := 68 + len(files)*23 + 18
	var b strings.Builder
	b.WriteString(svgHead(w, h, "estrutura"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "structure", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "structure", p, t, w, h)
	sectionTag(&b, 28, 34, "file map", t)
	textLine(&b, 28, 61, projectName(p)+"/", t.Accent2, fontStack(t, "mono"), 12.5, 600, t)
	for i, f := range files {
		y := 86 + i*23
		depth := strings.Count(f, "/")
		indent := 44 + depth*14
		name := f
		if n := strings.LastIndex(f, "/"); n >= 0 {
			name = f[n+1:]
		}
		fmt.Fprintf(&b, `<path d="M%d %d h10 v-10" fill="none" stroke="%s" stroke-opacity="0.28" stroke-width="1"/>`, indent-14, y-4, t.Muted)
		dotColor := t.Muted
		if i == 0 {
			dotColor = t.Accent
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="2" fill="%s"/>`, indent-4, y-4, dotColor)
		textLine(&b, float64(indent), float64(y), clipText(name, 40), rgba(t.Text, 0.76), fontStack(t, "mono"), 11.5, 0, t)
		if depth > 0 {
			textLineEnd(&b, w-28, float64(y), clipText(f[:strings.LastIndex(f, "/")], 32), rgba(t.Text, 0.25), fontStack(t, "mono"), 10, 0, t)
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func ArchitectureSVG(p core.Project) string {
	t := resolveTheme(p)
	groups := map[string]int{}
	for _, r := range p.APIRoutes {
		g := strings.ToLower(strings.TrimSpace(r.Group))
		if g == "" {
			g = "routes"
		}
		groups[g]++
	}
	const w, h = 760, 230
	var b strings.Builder
	b.WriteString(svgHead(w, h, "arquitetura"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "architecture", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "architecture", p, t, w, h)
	sectionTag(&b, 28, 34, "architecture map", t)

	nodes := []struct {
		x, y int
		name string
		sub  string
	}{
		{28, 92, "cliente", "HTTP / agente"},
		{210, 92, "api", fmt.Sprintf("%d rotas", len(p.APIRoutes))},
		{392, 92, "core", "Project"},
		{574, 92, "docs", "README / SVG"},
	}
	for i := 0; i < len(nodes)-1; i++ {
		fmt.Fprintf(&b, `<path d="M%d 118 H%d" stroke="%s" stroke-opacity="0.42" stroke-width="1.4"/>`,
			nodes[i].x+126, nodes[i+1].x, t.Accent)
		fmt.Fprintf(&b, `<path d="M%d 118 l-6 -3 v6 Z" fill="%s"/>`, nodes[i+1].x, t.Accent)
	}
	for _, n := range nodes {
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="126" height="52" rx="%d" fill="%s" fill-opacity="0.85" stroke="%s" stroke-opacity="0.18"/>`,
			n.x, n.y, minInt(cardRadius(t), 10), t.Surface2, t.Text)
		textLine(&b, float64(n.x+12), float64(n.y+22), n.name, t.Text, fontStack(t, "sans"), 13, 700, t)
		textLine(&b, float64(n.x+12), float64(n.y+40), n.sub, rgba(t.Text, 0.42), fontStack(t, "mono"), 10, 0, t)
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	x := 28.0
	for _, k := range keys {
		if x > w-150 {
			break
		}
		advance := pill(&b, x, 174, fmt.Sprintf("%s %d", k, groups[k]), rgba(t.Accent2, 0.1), t.Accent2, rgba(t.Text, 0.72), 1, 0.35, t)
		x += advance + 8
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func NetworkSVG(p core.Project) string {
	t := resolveTheme(p)
	host := or(p.Listen.Host, "127.0.0.1")
	port := or(p.Listen.Port, "8080")
	proto := or(p.Listen.Protocol, "http")
	addr := host + ":" + port
	edges := p.Traffic
	if len(edges) > 5 {
		edges = edges[:5]
	}
	const w, h = 760, 218
	var b strings.Builder
	b.WriteString(svgHead(w, h, "rede"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "network", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "network", p, t, w, h)
	sectionTag(&b, 28, 34, "network / "+proto, t)
	textLine(&b, 28, 69, addr, t.Text, fontStack(t, "mono"), 23, 700, t)

	fmt.Fprintf(&b, `<rect x="430" y="52" width="302" height="126" rx="%d" fill="%s" fill-opacity="0.7" stroke="%s" stroke-opacity="0.12"/>`, minInt(cardRadius(t), 12), t.Surface2, t.Text)
	for i, e := range edges {
		y := 76 + i*20
		fmt.Fprintf(&b, `<circle cx="446" cy="%d" r="3" fill="%s"/>`, y-4, t.Accent)
		textLine(&b, 458, float64(y), clipText(e.From, 12), rgba(t.Text, 0.62), fontStack(t, "mono"), 10.5, 0, t)
		fmt.Fprintf(&b, `<path d="M534 %d H562" stroke="%s" stroke-opacity="0.4"/>`, y-4, t.Muted)
		textLine(&b, 568, float64(y), strings.ToUpper(or(e.Label, "→")), t.Accent2, fontStack(t, "mono"), 10, 700, t)
		textLine(&b, 606, float64(y), clipText(e.To, 14), rgba(t.Text, 0.56), fontStack(t, "mono"), 10.5, 0, t)
	}
	for i, v := range p.EnvVars {
		if i >= 2 {
			break
		}
		pill(&b, 28+float64(i)*190, 116, clipText(v.Name, 18), rgba(t.Accent2, 0.1), t.Accent2, rgba(t.Text, 0.72), 1, 0.3, t)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func QuickstartSVG(p core.Project) string {
	t := resolveTheme(p)
	cmds := p.Commands
	if len(cmds) > 5 {
		cmds = cmds[:5]
	}
	if len(cmds) == 0 {
		cmds = []core.Command{{Label: "help", Command: projectName(p) + " --help"}}
	}
	const w = 760
	h := 62 + len(cmds)*34 + 18
	var b strings.Builder
	b.WriteString(svgHead(w, h, "início rápido"))
	b.WriteString(`<defs>`)
	cardDefs(&b, "quickstart", p, t, w, h)
	b.WriteString(`</defs>`)
	cardFrame(&b, "quickstart", p, t, w, h)
	sectionTag(&b, 28, 34, "quickstart", t)
	for i, c := range cmds {
		y := 68 + i*34
		fmt.Fprintf(&b, `<rect x="28" y="%d" width="24" height="24" rx="7" fill="%s" fill-opacity="0.14"/>`, y, t.Accent)
		textLine(&b, 40, float64(y+16), fmt.Sprintf("%d", i+1), t.Accent2, fontStack(t, "mono"), 11, 700, t)
		textLine(&b, 64, float64(y+16), clipText(c.Label, 18), rgba(t.Text, 0.38), fontStack(t, "sans"), 10, 600, t)
		textLine(&b, 166, float64(y+16), "$ "+clipText(c.Command, 56), rgba(t.Text, 0.82), fontStack(t, "mono"), 12, 0, t)
		if i < len(cmds)-1 {
			fmt.Fprintf(&b, `<line x1="64" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-opacity="0.08"/>`, y+30, w-28, y+30, t.Text)
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func or(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
