package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

func esc(s string) string {
	return core.XMLSafe(s)
}

func clipText(s string, max int) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	cut := string(r[:max-1])
	if i := strings.LastIndex(cut, " "); i > max/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:-") + "…"
}

func clipRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

func sanitizeIDPart(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "item"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "item"
	}
	return out
}

func scopedID(card, part string, p core.Project) string {
	return "rk-" + sanitizeIDPart(p.Slug()) + "-" + sanitizeIDPart(card) + "-" + sanitizeIDPart(part)
}

func sanitizeFontName(f string) string {
	var b strings.Builder
	for _, r := range f {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func fontStack(t theme, role string) string {
	const monoStack = "'JetBrains Mono',ui-monospace,SFMono-Regular,Menlo,Consolas,monospace"
	const sansStack = "Inter,ui-sans-serif,system-ui,-apple-system,'Segoe UI',Roboto,sans-serif"
	const displayStack = "'Inter Tight',Inter,'SF Pro Display','Segoe UI Variable Display','Segoe UI','Helvetica Neue',Arial,sans-serif"
	const serifStack = "Georgia,'Times New Roman',Times,serif"

	if role == "mono" {
		if f := sanitizeFontName(t.Font); f != "" && !isBuiltinFont(f) && strings.Contains(strings.ToLower(f), "mono") {
			return "'" + f + "'," + monoStack
		}
		return monoStack
	}

	switch strings.ToLower(strings.TrimSpace(t.Font)) {
	case "mono":
		return monoStack
	case "serif":
		return serifStack
	case "display", "geometric":
		return displayStack
	case "sans", "":
		if role == "display" {
			return displayStack
		}
		return sansStack
	default:
		f := sanitizeFontName(t.Font)
		if f == "" {
			return sansStack
		}
		if role == "display" {
			return "'" + f + "'," + displayStack
		}
		return "'" + f + "'," + sansStack
	}
}

func isBuiltinFont(f string) bool {
	switch strings.ToLower(strings.TrimSpace(f)) {
	case "sans", "mono", "serif", "display", "geometric":
		return true
	}
	return false
}

func isMonoTheme(p core.Project, t theme) bool {
	return strings.EqualFold(p.AccentPreset, "mono") || strings.EqualFold(t.Name, "mono")
}

func monoShade(i int, t theme) string {
	if t.Mode == core.ModeLight {
		shades := []string{"#171717", "#404040", "#666666", "#858585", "#2E2E2E", "#A3A3A3"}
		return shades[i%len(shades)]
	}
	shades := []string{"#F5F5F5", "#D4D4D4", "#A3A3A3", "#8A8A8A", "#E5E5E5", "#737373"}
	return shades[i%len(shades)]
}

func pickLangColor(name, custom string, idx int, p core.Project, t theme) string {
	if isMonoTheme(p, t) {
		return monoShade(idx, t)
	}
	return core.LanguageHex(name, custom)
}

func windowDots(p core.Project, t theme) []string {
	if isMonoTheme(p, t) {
		if t.Mode == core.ModeLight {
			return []string{"#A3A3A3", "#737373", "#404040"}
		}
		return []string{"#4A4A4A", "#6B6B6B", "#8F8F8F"}
	}
	return []string{"#E1615A", "#E2A94F", "#6FBF7F"}
}

func cardRadius(t theme) int {
	if t.Radius <= 0 {
		return 16
	}
	if t.Radius > 28 {
		return 28
	}
	return t.Radius
}

func glowFactor(t theme) float64 {
	if t.Glow <= 0 {
		return 0
	}
	if t.Glow >= 100 {
		return 1
	}
	return float64(t.Glow) / 100.0
}

func cardDefs(b *strings.Builder, card string, p core.Project, t theme, w, h int) {
	rx := cardRadius(t)
	gf := glowFactor(t)
	glowMain := 0.24 * gf
	glowSoft := 0.08 * gf
	glowAlt := 0.14 * gf
	if t.Mode == core.ModeLight {
		glowMain *= 0.65
		glowSoft *= 0.65
		glowAlt *= 0.65
	}
	sheenTop := 0.07
	if t.Mode == core.ModeLight {
		sheenTop = 0.45
	}

	fmt.Fprintf(b, `<linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient>`,
		scopedID(card, "bg", p), t.Surface, t.Canvas)
	fmt.Fprintf(b, `<linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient>`,
		scopedID(card, "s2", p), t.Surface2, t.Surface)
	fmt.Fprintf(b, `<linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="%s" stop-opacity="%.3f"/><stop offset="100%%" stop-color="%s" stop-opacity="0"/></linearGradient>`,
		scopedID(card, "sheen", p), t.Text, sheenTop, t.Text)
	fmt.Fprintf(b, `<linearGradient id="%s" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient>`,
		scopedID(card, "acc", p), t.Accent, t.Accent2)
	fmt.Fprintf(b, `<radialGradient id="%s" cx="0.14" cy="0.22" r="0.72"><stop offset="0%%" stop-color="%s" stop-opacity="%.3f"/><stop offset="55%%" stop-color="%s" stop-opacity="%.3f"/><stop offset="100%%" stop-color="%s" stop-opacity="0"/></radialGradient>`,
		scopedID(card, "glow", p), t.Accent, glowMain, t.Accent, glowSoft, t.Canvas)
	fmt.Fprintf(b, `<radialGradient id="%s" cx="0.86" cy="0.78" r="0.56"><stop offset="0%%" stop-color="%s" stop-opacity="%.3f"/><stop offset="100%%" stop-color="%s" stop-opacity="0"/></radialGradient>`,
		scopedID(card, "glow2", p), t.Accent2, glowAlt, t.Canvas)
	fmt.Fprintf(b, `<clipPath id="%s"><rect width="%d" height="%d" rx="%d"/></clipPath>`,
		scopedID(card, "frameclip", p), w, h, rx)

	switch strings.ToLower(strings.TrimSpace(t.Pattern)) {
	case "dots":
		fmt.Fprintf(b, `<pattern id="%s" width="18" height="18" patternUnits="userSpaceOnUse"><circle cx="2" cy="2" r="1" fill="%s"/></pattern>`,
			scopedID(card, "pat", p), t.Text)
	case "mesh":
		fmt.Fprintf(b, `<pattern id="%s" width="24" height="24" patternUnits="userSpaceOnUse"><path d="M0 24L24 0M-6 6L6 -6M18 30L30 18" stroke="%s" stroke-width="0.8" fill="none"/><path d="M0 0L24 24M18 -6L30 6M-6 18L6 30" stroke="%s" stroke-width="0.6" fill="none"/></pattern>`,
			scopedID(card, "pat", p), t.Text, t.Accent)
	case "lines":
		fmt.Fprintf(b, `<pattern id="%s" width="12" height="8" patternUnits="userSpaceOnUse"><line x1="0" y1="4" x2="12" y2="4" stroke="%s" stroke-width="0.8"/></pattern>`,
			scopedID(card, "pat", p), t.Text)
	case "none":
	default:
		fmt.Fprintf(b, `<pattern id="%s" width="28" height="28" patternUnits="userSpaceOnUse"><path d="M28 0H0V28" fill="none" stroke="%s" stroke-width="0.8"/></pattern>`,
			scopedID(card, "pat", p), t.Text)
	}
}

func bgPattern(b *strings.Builder, card string, p core.Project, t theme, w, h int) {
	pat := strings.ToLower(strings.TrimSpace(t.Pattern))
	if pat == "none" {
		return
	}
	op := 0.045
	if pat == "dots" {
		op = 0.09
	} else if pat == "mesh" {
		op = 0.055
	} else if pat == "lines" {
		op = 0.038
	}
	if t.Mode == core.ModeLight {
		op *= 1.15
	}
	fmt.Fprintf(b, `<rect width="%d" height="%d" fill="url(#%s)" opacity="%.3f" clip-path="url(#%s)"/>`,
		w, h, scopedID(card, "pat", p), op, scopedID(card, "frameclip", p))
}

func cardFrame(b *strings.Builder, card string, p core.Project, t theme, w, h int) {
	rx := cardRadius(t)
	innerRx := rx - 1
	if innerRx < 0 {
		innerRx = 0
	}
	fmt.Fprintf(b, `<rect width="%d" height="%d" rx="%d" fill="url(#%s)"/>`,
		w, h, rx, scopedID(card, "bg", p))
	bgPattern(b, card, p, t, w, h)
	if t.Glow > 0 {
		fmt.Fprintf(b, `<rect width="%d" height="%d" rx="%d" fill="url(#%s)"/>`,
			w, h, rx, scopedID(card, "glow", p))
		fmt.Fprintf(b, `<rect width="%d" height="%d" rx="%d" fill="url(#%s)"/>`,
			w, h, rx, scopedID(card, "glow2", p))
	}
	border := strings.ToLower(strings.TrimSpace(t.BorderStyle))
	if border != "none" {
		fmt.Fprintf(b, `<rect x="1" y="1" width="%d" height="%d" rx="%d" fill="url(#%s)"/>`,
			w-2, minInt(68, h-2), innerRx, scopedID(card, "sheen", p))
	}
	switch border {
	case "none":
	case "solid":
		fmt.Fprintf(b, `<rect x="0.5" y="0.5" width="%d" height="%d" rx="%d" fill="none" stroke="%s" stroke-opacity="0.30" stroke-width="1"/>`,
			w-1, h-1, rx, t.Muted)
	case "dashed":
		fmt.Fprintf(b, `<rect x="0.5" y="0.5" width="%d" height="%d" rx="%d" fill="none" stroke="%s" stroke-opacity="0.38" stroke-dasharray="6 4" stroke-width="1"/>`,
			w-1, h-1, rx, t.Accent)
	case "glow":
		fmt.Fprintf(b, `<rect x="0.75" y="0.75" width="%d" height="%d" rx="%d" fill="none" stroke="%s" stroke-opacity="0.48" stroke-width="1.5"/>`,
			w-2, h-2, rx, t.Accent)
		fmt.Fprintf(b, `<rect x="2" y="2" width="%d" height="%d" rx="%d" fill="none" stroke="%s" stroke-opacity="0.16" stroke-width="1"/>`,
			w-4, h-4, innerRx, t.Accent2)
	default:
		strokeOp := 0.14
		if t.Mode == core.ModeLight {
			strokeOp = 0.11
		}
		fmt.Fprintf(b, `<rect x="0.5" y="0.5" width="%d" height="%d" rx="%d" fill="none" stroke="%s" stroke-opacity="%.2f" stroke-width="1"/>`,
			w-1, h-1, rx, t.Text, strokeOp)
	}
}

func windowBar(b *strings.Builder, x, y, w int, title string, p core.Project, t theme) {
	const barH = 42
	for i, c := range windowDots(p, t) {
		fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="4.5" fill="%s" fill-opacity="0.92"/>`, x+22+i*16, y+21, c)
	}
	if title != "" {
		fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="%s" font-size="11.5" font-family="%s" font-weight="500">%s</text>`,
			x+w/2, y+25, t.Muted, fontStack(t, "mono"), esc(clipRunes(title, 48)))
	}
	fmt.Fprintf(b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-opacity="0.09" stroke-width="1"/>`,
		x, y+barH, x+w, y+barH, t.Text)
}

func sectionTag(b *strings.Builder, x, y int, label string, t theme) {
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="7" height="7" rx="2" fill="%s"/>`, x, y-8, t.Accent)
	fmt.Fprintf(b, `<text x="%d" y="%d" fill="%s" font-size="10.5" font-family="%s" font-weight="700" letter-spacing="1.5">%s</text>`,
		x+13, y-1, t.Muted, fontStack(t, "sans"), esc(strings.ToUpper(label)))
}

func pill(b *strings.Builder, x, y float64, text, fillColor, strokeColor, textColor string, fillOp, strokeOp float64, t theme) float64 {
	r := []rune(text)
	w := float64(len(r))*6.8 + 20
	if w < 36 {
		w = 36
	}
	const h = 24.0
	rx := 12.0
	if cardRadius(t) <= 6 {
		rx = 5
	}
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="%s" fill-opacity="%.2f" stroke="%s" stroke-opacity="%.2f" stroke-width="1"/>`,
		x, y, w, h, rx, fillColor, fillOp, strokeColor, strokeOp)
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" text-anchor="middle" fill="%s" font-size="11" font-family="%s" font-weight="600">%s</text>`,
		x+w/2, y+15.5, textColor, fontStack(t, "mono"), esc(text))
	return w
}

func renderIcon(b *strings.Builder, name string, x, y, size float64, color string, t theme) bool {
	style := strings.ToLower(strings.TrimSpace(t.IconStyle))
	if style == "none" {
		return false
	}
	if style == "minimal" {
		r := size * 0.28
		fmt.Fprintf(b, `<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s" fill-opacity="0.9"/>`,
			x+size/2, y+size/2, r, color)
		return true
	}
	d, ok := langIcon(name)
	if !ok {
		return false
	}
	scale := size / 24.0
	if style == "outline" {
		fmt.Fprintf(b, `<g transform="translate(%.2f,%.2f) scale(%.4f)"><path d="%s" fill="none" stroke="%s" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round"/></g>`,
			x, y, scale, d, color)
		return true
	}
	fmt.Fprintf(b, `<g transform="translate(%.2f,%.2f) scale(%.4f)"><path d="%s" fill="%s"/></g>`,
		x, y, scale, d, color)
	return true
}

func statusColor(s core.Status, t theme) string {
	switch s {
	case core.StatusBeta, core.StatusExperimental:
		return t.Warn
	case core.StatusArchived:
		return t.Muted
	default:
		return t.OK
	}
}

func statusLabel(s core.Status, en bool) string {
	switch s {
	case core.StatusBeta:
		return "BETA"
	case core.StatusExperimental:
		if en {
			return "EXPERIMENTAL"
		}
		return "EXPERIMENTAL"
	case core.StatusArchived:
		if en {
			return "ARCHIVED"
		}
		return "ARQUIVADO"
	default:
		if en {
			return "STABLE"
		}
		return "ESTÁVEL"
	}
}

func methodColor(m string, t theme) string {
	switch strings.ToUpper(strings.TrimSpace(m)) {
	case "GET":
		return t.OK
	case "POST":
		return t.Accent2
	case "PUT", "PATCH":
		return t.Warn
	case "DELETE":
		return t.Err
	default:
		return t.Muted
	}
}

func projectName(p core.Project) string {
	if strings.TrimSpace(p.Name) != "" {
		return strings.TrimSpace(p.Name)
	}
	return "readkit"
}

func projectOwner(p core.Project) string {
	if strings.TrimSpace(p.Owner) != "" {
		return strings.TrimSpace(p.Owner)
	}
	return "workspace"
}

func projectTagline(p core.Project) string {
	if strings.TrimSpace(p.Tagline) != "" {
		return strings.TrimSpace(p.Tagline)
	}
	if strings.TrimSpace(p.Description) != "" {
		return strings.TrimSpace(p.Description)
	}
	if core.IsEnglish(p) {
		return "Deterministic documentation and live SVG cards"
	}
	return "Documentação técnica e cards SVG modulares"
}

func projectVersion(p core.Project) string {
	if strings.TrimSpace(p.Version) != "" {
		return strings.TrimSpace(p.Version)
	}
	return "v1.0.0"
}

func projectLanguages(p core.Project) []core.Language {
	langs := core.VisibleLanguages(p)
	if len(langs) == 0 {
		lang := strings.TrimSpace(p.PrimaryLanguage)
		if lang == "" {
			lang = "Go"
		}
		langs = []core.Language{{Name: lang, Percent: 100}}
	}
	return langs
}

func titleFontSize(name string, base int) int {
	n := len([]rune(name))
	switch {
	case n > 22:
		return maxInt(22, base-22)
	case n > 15:
		return maxInt(26, base-16)
	case n > 10:
		return maxInt(32, base-10)
	default:
		return base
	}
}

func fmtTime(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", v), "0"), ".")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
