package core

import (
	"fmt"
	"strings"
)

func badge(label, value, color, labelBg, style string) string {
	if style == "" {
		style = "flat-square"
	}
	return fmt.Sprintf(`<img alt="%s" src="https://img.shields.io/badge/%s-%s-%s?style=%s&labelColor=%s" />`,
		XMLSafe(label), esc(label), esc(value), hex(color), style, hex(labelBg))
}

func badgeTheme(p Project) ThemeTokens {
	t := ResolveTheme(p)
	if t.Name != "sand" || p.CustomTheme != (CustomTheme{}) {
		return t
	}
	return ThemeTokens{
		Name:     "sand",
		Mode:     t.Mode,
		Accent:   "E2B77A",
		Accent2:  "A5834F",
		Canvas:   "201912",
		Surface:  "201912",
		Surface2: "201912",
		Text:     "F5F5F5",
		Muted:    "989AA3",
		OK:       "9DB8A2",
		Warn:     "E2B77A",
		Err:      "E2B77A",
	}
}

func (p Project) Badges() []string {
	t := badgeTheme(p)
	labelBg := t.Surface
	if strings.TrimSpace(p.CustomTheme.Surface) == "" && strings.TrimSpace(p.CustomTheme.Canvas) != "" {
		labelBg = t.Canvas
	}
	style := p.Layout.BadgeFlavor()

	statusColor := t.OK
	switch p.Status {
	case StatusBeta:
		statusColor = t.Warn
	case StatusExperimental:
		statusColor = t.Accent2
	case StatusArchived:
		statusColor = t.Muted
	}

	langs := p.languages()
	lang := t.Accent
	langValue := "100%"
	if len(langs) > 0 {
		langValue = fmt.Sprintf("%.0f%%", langs[0].Percent)
		lang = LanguageColor(langs[0].Name, t.Name)
		if h := normalizeHex(langs[0].Color); h != "" {
			lang = hex(h)
		}
	}
	lastLabel := "GitHub"
	lastColor := t.Accent
	if p.PrimaryLanguage != "" {
		lastLabel = p.PrimaryLanguage
		lastColor = lang
	}
	return []string{
		badge("license", or(p.License, "MIT"), t.Accent, labelBg, style),
		badge("version", or(p.Version, "v0.0.0"), t.Accent2, labelBg, style),
		badge("status", or(string(p.Status), string(StatusStable)), statusColor, labelBg, style),
		badge("stars", compact(p.Stars), t.Muted, labelBg, style),
		badge(lastLabel, langValue, lastColor, labelBg, style),
	}
}

func (p Project) BadgesHTML() string {
	align := p.Layout.Align
	if align == "" {
		align = "center"
	}
	return fmt.Sprintf("<p align=%q>\n  %s\n</p>", align, strings.Join(p.Badges(), "\n  "))
}
