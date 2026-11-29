package web

import "readkit/internal/core"

var assetNames = []string{
	"hero", "banner", "bento", "profile", "terminal", "languages",
	"stats", "runtime", "findings", "pulse", "stack", "structure",
	"architecture", "network", "quickstart",
}

func AssetNames() []string {
	return append([]string(nil), assetNames...)
}

func Asset(p core.Project, name string) string {
	switch name {
	case "hero":
		return HeroSVG(p)
	case "banner":
		return BannerSVG(p)
	case "bento":
		return BentoSVG(p)
	case "profile":
		return ProfileSVG(p)
	case "terminal":
		return p.TerminalSVG()
	case "languages":
		return LanguagesSVG(p)
	case "stats":
		return StatsSVG(p)
	case "runtime":
		return RuntimeSVG(p)
	case "findings":
		return FindingsSVG(p)
	case "pulse":
		return PulseSVG(p)
	case "stack":
		return StackSVG(p)
	case "structure":
		return StructureSVG(p)
	case "architecture":
		return ArchitectureSVG(p)
	case "network":
		return NetworkSVG(p)
	case "quickstart":
		return QuickstartSVG(p)
	default:
		return ""
	}
}

func Assets(p core.Project) map[string]string {
	out := make(map[string]string, len(assetNames))
	for _, name := range assetNames {
		out[name] = Asset(p, name)
	}
	return out
}

// WithMode returns a copy of the project pinned to one theme mode. It keeps the
// original untouched so callers can render dark and light variants side by side.
func WithMode(p core.Project, mode core.Mode) core.Project {
	q := p
	q.Layout.ThemeMode = mode
	q.CustomTheme.Mode = mode
	return q
}
