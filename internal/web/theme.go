package web

import (
	"fmt"
	"strings"

	"readkit/internal/core"
)

type theme struct {
	core.ThemeTokens
}

func resolveTheme(p core.Project) theme {
	return theme{core.ResolveTheme(p)}
}

func hex2rgb(h string) (r, g, b int) {
	h = strings.TrimPrefix(strings.TrimSpace(h), "#")
	if len(h) != 6 {
		return
	}
	fmt.Sscanf(h[0:2], "%x", &r)
	fmt.Sscanf(h[2:4], "%x", &g)
	fmt.Sscanf(h[4:6], "%x", &b)
	return
}

func rgba(hex string, a float64) string {
	r, g, b := hex2rgb(hex)
	return fmt.Sprintf("rgba(%d,%d,%d,%.2f)", r, g, b, a)
}
