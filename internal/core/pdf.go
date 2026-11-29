package core

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

func (p Project) ExportPDF() []byte {
	const (
		pageW, pageH = 595.0, 842.0
		margin       = 48.0
		bottom       = 64.0
	)
	width := pageW - 2*margin
	t := ResolveTheme(p)
	en := IsEnglish(p)

	pages := []string{}
	var cur strings.Builder
	y := pageH - margin

	setFillRGB := func(hexStr string) {
		r, g, b := hexToPDFRGB(hexStr)
		fmt.Fprintf(&cur, "%.3f %.3f %.3f rg\n", r, g, b)
	}
	setStrokeRGB := func(hexStr string) {
		r, g, b := hexToPDFRGB(hexStr)
		fmt.Fprintf(&cur, "%.3f %.3f %.3f RG\n", r, g, b)
	}
	setGray := func(gray float64) {
		fmt.Fprintf(&cur, "%.3f g\n", gray)
	}

	newPage := func() {
		if cur.Len() > 0 {
			pages = append(pages, cur.String())
			cur.Reset()
		}
		y = pageH - margin
		setFillRGB(t.Accent)
		fmt.Fprintf(&cur, "0 %.2f %.2f 4.5 re f\n", pageH-4.5, pageW)
		setFillRGB(t.Accent2)
		fmt.Fprintf(&cur, "0 %.2f %.2f 1.5 re f\n", pageH-6.0, pageW)
	}
	ensure := func(h float64) {
		if y-h < bottom {
			newPage()
		}
	}

	setFillRGB(t.Accent)
	fmt.Fprintf(&cur, "0 %.2f %.2f 4.5 re f\n", pageH-4.5, pageW)
	setFillRGB(t.Accent2)
	fmt.Fprintf(&cur, "0 %.2f %.2f 1.5 re f\n", pageH-6.0, pageW)

	textGray := func(s string, size float64, font string, gray float64) {
		ensure(size + 5)
		setGray(gray)
		fmt.Fprintf(&cur, "BT /%s %.2f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, margin, y, pdfEsc(s))
		y -= size + 5
	}
	textRGB := func(s string, size float64, font, hexStr string, x float64) {
		ensure(size + 5)
		setFillRGB(hexStr)
		fmt.Fprintf(&cur, "BT /%s %.2f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, pdfEsc(s))
		y -= size + 5
	}
	rule := func() {
		ensure(12)
		setStrokeRGB(t.Accent2)
		fmt.Fprintf(&cur, "0.7 w %.2f %.2f m %.2f %.2f l S\n", margin, y, pageW-margin, y)
		y -= 14
	}
	heading := func(s string) {
		ensure(32)
		y -= 8
		setFillRGB(t.Accent)
		fmt.Fprintf(&cur, "BT /F2 9.5 Tf %.2f %.2f Td (%s) Tj ET\n", margin, y, pdfEsc(strings.ToUpper(s)))
		y -= 5
		setStrokeRGB(t.Accent)
		fmt.Fprintf(&cur, "0.8 w %.2f %.2f m %.2f %.2f l S\n", margin, y, margin+46, y)
		y -= 10
	}

	wrap := func(s string, size, factor float64) []string {
		limit := int(width / (size * factor))
		if limit < 12 {
			limit = 12
		}
		words := strings.Fields(s)
		lines := []string{}
		line := ""
		for _, w := range words {
			candidate := strings.TrimSpace(line + " " + w)
			if len([]rune(candidate)) > limit && line != "" {
				lines = append(lines, line)
				line = w
				continue
			}
			line = candidate
		}
		if line != "" {
			lines = append(lines, line)
		}
		return lines
	}
	para := func(s string, size, factor, gray float64) {
		for _, l := range wrap(s, size, factor) {
			textGray(l, size, "F1", gray)
		}
	}

	coverTop := y + 6
	coverLines := 1
	if p.metaLine() != "" {
		coverLines++
	}
	if p.Summary() != "" {
		coverLines += len(wrap(p.Summary(), 11, 0.5))
	}
	if p.listenAddr() != "" {
		coverLines++
	}
	barHeight := float64(coverLines)*16 + 14
	setFillRGB(t.Accent)
	fmt.Fprintf(&cur, "%.2f %.2f 3.5 %.2f re f\n", margin-10, coverTop-barHeight, barHeight)

	textRGB(p.Title(), 22, "F2", t.Accent, margin)
	if meta := p.metaLine(); meta != "" {
		textGray(meta, 10, "F1", 0.42)
	}
	if sum := p.Summary(); sum != "" {
		y -= 2
		para(sum, 10.5, 0.5, 0.22)
	}
	if addr := p.listenAddr(); addr != "" {
		textGray(tr(en, "server  ", "servidor  ")+addr+"  ("+or(p.Listen.Protocol, "http")+")", 9.5, "F3", 0.38)
	}
	audit := Audit(p)
	pillColor := t.OK
	if audit.Score < 70 {
		pillColor = t.Warn
	}
	if audit.Score < 55 {
		pillColor = t.Err
	}
	pillLabel := fmt.Sprintf("AUDIT %d/100 (%s)", audit.Score, audit.Grade)
	pillW := float64(len(pillLabel))*5.4 + 14
	ensure(20)
	setFillRGB(pillColor)
	fmt.Fprintf(&cur, "%.2f %.2f %.2f 14 re f\n", margin, y-2, pillW)
	fmt.Fprintf(&cur, "1.000 1.000 1.000 rg\nBT /F2 8 Tf %.2f %.2f Td (%s) Tj ET\n", margin+7, y+2, pdfEsc(pillLabel))
	y -= 18
	rule()

	if d := p.Description; d != "" && p.Layout.Has("about") {
		heading(tr(en, "About", "Sobre"))
		para(d, 10, 0.5, 0.15)
	}

	if len(p.Features) > 0 && p.Layout.Has("features") {
		heading(tr(en, "Features", "Funcionalidades"))
		for _, f := range p.Features {
			para("- "+f, 9.5, 0.5, 0.18)
		}
	}

	if ms := p.Metrics; len(ms) > 0 && p.Layout.Has("metrics") {
		heading(tr(en, "Metrics", "Números"))
		for _, m := range ms {
			line := fmt.Sprintf("%-28s %s", m.Label, m.Value)
			if m.Hint != "" {
				line += "   " + m.Hint
			}
			textGray(pdfClip(line, 9.5, 0), 9.5, "F3", 0.2)
		}
	}

	if p.Layout.Has("languages") {
		if langs := p.languages(); len(langs) > 0 {
			heading(tr(en, "Languages", "Linguagens"))
			barX := margin + 155
			barMaxW := width - 220
			for _, l := range langs {
				ensure(16)
				setGray(0.18)
				fmt.Fprintf(&cur, "BT /F3 9 Tf %.2f %.2f Td (%s) Tj ET\n", margin, y, pdfEsc(clip(l.Name, 22)))
				fmt.Fprintf(&cur, "0.920 0.930 0.950 rg\n%.2f %.2f %.2f 7 re f\n", barX, y+1, barMaxW)
				fillW := barMaxW * (l.Percent / 100.0)
				if fillW < 3 && l.Percent > 0 {
					fillW = 3
				}
				langHex := LanguageHex(l.Name, t.Accent)
				if h := normalizeHex(l.Color); h != "" {
					langHex = h
				}
				setFillRGB(langHex)
				fmt.Fprintf(&cur, "%.2f %.2f %.2f 7 re f\n", barX, y+1, fillW)
				setGray(0.32)
				fmt.Fprintf(&cur, "BT /F3 9 Tf %.2f %.2f Td (%5.1f%%) Tj ET\n", pageW-margin-44, y, l.Percent)
				y -= 15
			}
		}
	}

	if len(p.Stack) > 0 && p.Layout.Has("stack") {
		heading("Stack")
		names := make([]string, 0, len(p.Stack))
		for _, s := range p.Stack {
			names = append(names, StackName(s))
		}
		para(strings.Join(names, " · "), 10, 0.5, 0.2)
	}

	if len(p.Commands) > 0 && p.Layout.Has("quickstart") {
		heading(tr(en, "Commands", "Comandos"))
		for _, c := range p.Commands {
			textGray(c.Label, 9, "F2", 0.4)
			textGray("$ "+pdfClip(c.Command, 9, 2), 9, "F3", 0.15)
		}
	}

	if len(p.EnvVars) > 0 && p.Layout.Has("env") {
		heading(tr(en, "Environment", "Variáveis de ambiente"))
		for _, e := range p.EnvVars {
			def := ""
			if e.Default != "" {
				def = " = " + e.Default
			}
			textGray(pdfClip(e.Name+def, 9.2, 0), 9.2, "F3", 0.18)
			if e.Description != "" {
				textGray("  "+pdfClip(e.Description, 8.8, 2), 8.8, "F1", 0.42)
			}
		}
	}

	if len(p.APIRoutes) > 0 && p.Layout.Has("api") {
		heading("API")
		for _, r := range p.APIRoutes {
			textGray(pdfClip(fmt.Sprintf("%-6s %s", r.Method, r.Path), 9.5, 0), 9.5, "F3", 0.15)
			if r.Summary != "" {
				textGray("       "+pdfClip(r.Summary, 8.8, 7), 8.8, "F1", 0.42)
			}
		}
	}

	if tree := StructureTree(p); tree != "" && p.Layout.Has("structure") {
		heading(tr(en, "Structure", "Estrutura"))
		for _, l := range strings.Split(tree, "\n") {
			textGray(pdfClip(pdfASCII(l), 7.8, 0), 7.8, "F3", 0.22)
		}
	}

	if len(p.Findings) > 0 && p.Layout.Has("findings") {
		heading(tr(en, "Findings", "Achados"))
		for _, f := range p.Findings {
			ensure(18)
			sev := strings.ToUpper(string(f.Severity))
			if sev == "" {
				sev = "LOW"
			}
			pillHex := t.OK
			switch f.Severity {
			case SeverityHigh:
				pillHex = t.Err
			case SeverityMedium:
				pillHex = t.Warn
			}
			sevW := float64(len(sev))*5.5 + 10
			if sevW < 42 {
				sevW = 42
			}
			setFillRGB(pillHex)
			fmt.Fprintf(&cur, "%.2f %.2f %.2f 12 re f\n", margin, y-2, sevW)
			fmt.Fprintf(&cur, "1.000 1.000 1.000 rg\nBT /F2 7.5 Tf %.2f %.2f Td (%s) Tj ET\n", margin+5, y+1.5, pdfEsc(sev))
			setGray(0.18)
			fmt.Fprintf(&cur, "BT /F1 9.2 Tf %.2f %.2f Td (%s) Tj ET\n", margin+sevW+8, y+1, pdfEsc(clip(f.Title, 74)))
			y -= 16
		}
	}
	newPage()

	total := len(pages)
	for i := range pages {
		footer := fmt.Sprintf("%s %s  ·  %d/%d", p.Title(), p.Version, i+1, total)
		pages[i] += fmt.Sprintf("0.550 g\nBT /F1 8 Tf %.2f 30 Td (%s) Tj ET\n", margin, pdfEsc(strings.TrimSpace(footer)))
	}

	return assemblePDF(pages, pageW, pageH)
}

func hexToPDFRGB(hexStr string) (float64, float64, float64) {
	h := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(h) != 6 {
		return 0.35, 0.35, 0.40
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0.35, 0.35, 0.40
	}
	r := float64((v>>16)&0xFF) / 255.0
	g := float64((v>>8)&0xFF) / 255.0
	b := float64(v&0xFF) / 255.0
	return r, g, b
}

func pdfClip(s string, size float64, indent int) string {
	const width = 595.0 - 2*48.0
	limit := int(width/(size*0.6)) - indent
	if limit < 8 {
		limit = 8
	}
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	if limit <= 3 {
		return string(r[:limit])
	}
	return string(r[:limit-3]) + "..."
}

func pdfASCII(s string) string {
	r := strings.NewReplacer(
		"├", "|", "└", "`", "│", "|", "─", "-",
		"┌", "+", "┐", "+", "┤", "+", "┴", "+",
	)
	return r.Replace(s)
}

func pdfEsc(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n' || r == '\r' || r == '\t':
			b.WriteByte(' ')
		case r < 32:
			b.WriteByte(' ')
		case r < 256:
			b.WriteByte(byte(r))
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

func assemblePDF(pages []string, pageW, pageH float64) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	offsets := []int{}
	add := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	contentIDs := make([]int, len(pages))
	pageIDs := make([]int, len(pages))
	next := 6
	for i := range pages {
		contentIDs[i] = next
		next++
		pageIDs[i] = next
		next++
	}

	add("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, len(pages))
	for i, id := range pageIDs {
		kids[i] = fmt.Sprintf("%d 0 R", id)
	}
	add(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))
	add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	add("<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")

	for i, content := range pages {
		stream := content
		add(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream))
		add(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >> >> /Contents %d 0 R >>",
			pageW, pageH, contentIDs[i]))
	}

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", len(offsets)+1)
	out.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}
