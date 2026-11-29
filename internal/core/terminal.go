package core

import (
	"fmt"
	"strings"
)

type TerminalStep struct {
	Text  string
	Color string
	Start float64
	Span  float64
}

func (p Project) TerminalSteps() []TerminalStep {
	t := ResolveTheme(p)
	en := IsEnglish(p)
	name := p.Title()

	if len(p.TerminalLines) > 0 {
		limit := len(p.TerminalLines)
		if limit > 5 {
			limit = 5
		}
		steps := make([]TerminalStep, 0, limit)
		start := 0.03
		for i := 0; i < limit; i++ {
			line := p.TerminalLines[i]
			txt := strings.TrimSpace(line.Text)
			if txt == "" {
				continue
			}
			color := t.Muted
			switch strings.ToLower(strings.TrimSpace(line.Type)) {
			case "cmd", "command", "input":
				if !strings.HasPrefix(txt, "$ ") {
					txt = "$ " + txt
				}
				color = t.Text
			case "ok", "success":
				color = t.OK
			case "warn", "warning":
				color = t.Warn
			case "err", "error":
				color = t.Err
			case "accent", "title", "info":
				color = t.Accent2
			}
			steps = append(steps, TerminalStep{
				Text:  clip(txt, 74),
				Color: color,
				Start: start,
				Span:  0.09,
			})
			start += 0.11
		}
		if len(steps) > 0 {
			return steps
		}
	}

	steps := []TerminalStep{}
	header := name
	if p.Version != "" {
		header += " " + p.Version
	} else if p.PrimaryLanguage != "" {
		header += " · " + p.PrimaryLanguage
	}
	steps = append(steps, TerminalStep{Text: clip(header, 74), Color: t.Accent2, Start: 0.03, Span: 0.08})

	if p.RepoURL != "" {
		steps = append(steps, TerminalStep{Text: clip("$ git clone "+p.RepoURL, 74), Color: t.Text, Start: 0.13, Span: 0.13})
	} else if p.Owner != "" && p.Name != "" {
		steps = append(steps, TerminalStep{Text: clip("$ git clone https://github.com/"+p.Owner+"/"+p.Name, 74), Color: t.Text, Start: 0.13, Span: 0.13})
	}

	start := 0.28
	addedCmds := 0
	for _, c := range p.Commands {
		if strings.TrimSpace(c.Command) == "" {
			continue
		}
		steps = append(steps, TerminalStep{
			Text:  clip("$ "+c.Command, 74),
			Color: t.Text,
			Start: start,
			Span:  0.11,
		})
		start += 0.13
		addedCmds++
		if len(steps) >= 4 {
			break
		}
	}
	if addedCmds == 0 {
		steps = append(steps, TerminalStep{
			Text:  clip("$ "+p.Slug()+" --help", 74),
			Color: t.Text,
			Start: start,
			Span:  0.10,
		})
		start += 0.12
	}

	statusLine := tr(en, "ready", "pronto")
	if addr := p.listenAddr(); addr != "" {
		statusLine = fmt.Sprintf("%s %s (%s)", tr(en, "listening on", "escutando em"), addr, or(p.Listen.Protocol, "http"))
	} else if p.Version != "" {
		statusLine = fmt.Sprintf("%s %s · %s", name, p.Version, tr(en, "ready", "pronto"))
	}
	steps = append(steps, TerminalStep{
		Text:  clip(statusLine, 74),
		Color: t.OK,
		Start: start,
		Span:  0.09,
	})
	return steps
}

func fmtTime(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", v), "0"), ".")
}

func (p Project) TerminalSVG() string {
	t := ResolveTheme(p)
	en := IsEnglish(p)
	steps := p.TerminalSteps()

	label := p.Title()
	if p.RepoURL != "" {
		label = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(p.RepoURL, "https://"), "http://"), "/")
	} else if p.Owner != "" && p.Name != "" {
		label = p.Owner + "/" + p.Name
	}

	rx := t.Radius
	if rx <= 0 {
		rx = 14
	}
	if rx > 20 {
		rx = 20
	}

	lineHeight := 34
	spinnerY := 72 + len(steps)*lineHeight
	height := spinnerY + 42

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 780 %d" width="100%%" role="img" aria-label="terminal">`, height)
	b.WriteString(`<style>text{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:14.5px}</style>`)
	fmt.Fprintf(&b, `<rect width="780" height="%d" rx="%d" fill="%s"/>`, height, rx, t.Canvas)
	fmt.Fprintf(&b, `<path d="M0 %da%d %d 0 0 1 %d-%dh%da%d %d 0 0 1 %d %dv20H0Z" fill="%s"/>`, rx, rx, rx, rx, rx, 780-2*rx, rx, rx, rx, rx, t.Surface)
	fmt.Fprintf(&b, `<circle cx="24" cy="17" r="5" fill="%s"/>`, t.Err)
	fmt.Fprintf(&b, `<circle cx="42" cy="17" r="5" fill="%s"/>`, t.Warn)
	fmt.Fprintf(&b, `<circle cx="60" cy="17" r="5" fill="%s"/>`, t.OK)
	fmt.Fprintf(&b, `<text x="756" y="21" text-anchor="end" fill="%s" font-size="11">%s</text>`, t.Muted, XMLSafe(clip(label, 52)))

	typed := func(id string, x, y, width int, color, start, end, text string) {
		fmt.Fprintf(&b, `<clipPath id="%s" clipPathUnits="userSpaceOnUse"><rect x="%d" y="%d" width="0" height="24"><animate attributeName="width" values="0;0;%d;%d" keyTimes="0;%s;%s;1" dur="10s" repeatCount="indefinite"/></rect></clipPath>`,
			id, x, y-18, width, width, start, end)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" clip-path="url(#%s)">%s</text>`, x, y, color, id, XMLSafe(text))
	}

	lastEnd := 0.45
	for i, s := range steps {
		y := 72 + i*lineHeight
		w := len([]rune(s.Text))*9 + 8
		end := s.Start + s.Span
		if end > 0.90 {
			end = 0.90
		}
		if end > lastEnd {
			lastEnd = end
		}
		typed(fmt.Sprintf("rk-line-%d", i), 28, y, w, s.Color, fmtTime(s.Start), fmtTime(end), s.Text)
	}

	spinStart := lastEnd + 0.02
	if spinStart > 0.85 {
		spinStart = 0.85
	}
	spinFade := spinStart + 0.03
	statusStart := spinFade + 0.01
	statusEnd := statusStart + 0.10
	if statusEnd > 0.96 {
		statusEnd = 0.96
	}

	statusText := tr(en, "done · "+p.Title(), "pronto · "+p.Title())
	typed(fmt.Sprintf("rk-line-%d", len(steps)), 60, spinnerY, len([]rune(statusText))*9+8, t.Muted, fmtTime(statusStart), fmtTime(statusEnd), statusText)

	fmt.Fprintf(&b, `<g opacity="0"><animate attributeName="opacity" values="0;0;1;1;0" keyTimes="0;%s;%s;0.96;1" dur="10s" repeatCount="indefinite"/>`, fmtTime(spinStart), fmtTime(spinFade))
	fmt.Fprintf(&b, `<g transform="translate(41,%d)"><path d="M7 0A7 7 0 1 1 4-6" fill="none" stroke="%s" stroke-width="2.4" stroke-linecap="round"><animateTransform attributeName="transform" type="rotate" from="0" to="360" dur="0.9s" repeatCount="indefinite"/></path></g></g>`, spinnerY-8, t.Accent)
	fmt.Fprintf(&b, `<rect x="0.5" y="0.5" width="779" height="%d" rx="%d" fill="none" stroke="%s" stroke-opacity="0.7"/>`, height-1, rx, t.Surface2)
	b.WriteString(`</svg>`)
	return b.String()
}
