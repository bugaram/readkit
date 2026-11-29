package core

import "strings"

type ThemeTokens struct {
	Name        string `json:"name"`
	Mode        Mode   `json:"mode"`
	Accent      string `json:"accent"`
	Accent2     string `json:"accent2"`
	Canvas      string `json:"canvas"`
	Surface     string `json:"surface"`
	Surface2    string `json:"surface2"`
	Text        string `json:"text"`
	Muted       string `json:"muted"`
	OK          string `json:"ok"`
	Warn        string `json:"warn"`
	Err         string `json:"err"`
	Font        string `json:"font"`
	IconStyle   string `json:"iconStyle"`
	Pattern     string `json:"pattern"`
	BorderStyle string `json:"borderStyle"`
	Density     string `json:"density"`
	Radius      int    `json:"radius"`
	Glow        int    `json:"glow"`
}

type PresetMeta struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Accent  string `json:"accent"`
	Accent2 string `json:"accent2"`
	Canvas  string `json:"canvas"`
	Surface string `json:"surface"`
}

var PresetNames = []string{
	"sand", "indigo", "sage", "amber", "steel", "clay",
	"graphite", "ember", "matrix", "mono",
	"nord", "dracula", "tokyo", "catppuccin", "sunset",
}

type palettePair struct {
	label string
	dark  ThemeTokens
	light ThemeTokens
}

var palettes = map[string]palettePair{
	"sand": {
		label: "Warm Sand",
		dark: ThemeTokens{
			Accent: "#C48B52", Accent2: "#E2B77A", Canvas: "#0E0C0A", Surface: "#181410", Surface2: "#221C16",
			Text: "#F2E9DC", Muted: "#8C7D6C", OK: "#7FB896", Warn: "#E0A458", Err: "#D96B4B",
		},
		light: ThemeTokens{
			Accent: "#9E632B", Accent2: "#C48B52", Canvas: "#FAF6F0", Surface: "#FFFFFF", Surface2: "#F2ECE3",
			Text: "#1E1914", Muted: "#6E6153", OK: "#2E7D52", Warn: "#B26A16", Err: "#BA3F25",
		},
	},
	"indigo": {
		label: "Electric Indigo",
		dark: ThemeTokens{
			Accent: "#6E7FFF", Accent2: "#A5B4FC", Canvas: "#090B16", Surface: "#111426", Surface2: "#191E36",
			Text: "#EEF1FF", Muted: "#838BB2", OK: "#5AD29D", Warn: "#F0B45A", Err: "#F06A7E",
		},
		light: ThemeTokens{
			Accent: "#4A59E8", Accent2: "#7C8CFF", Canvas: "#F5F7FF", Surface: "#FFFFFF", Surface2: "#EBEEFC",
			Text: "#121630", Muted: "#5D648A", OK: "#1F8A5B", Warn: "#B4690E", Err: "#C83751",
		},
	},
	"sage": {
		label: "Forest Sage",
		dark: ThemeTokens{
			Accent: "#6B9E78", Accent2: "#A3D4AF", Canvas: "#090F0B", Surface: "#101A13", Surface2: "#17261C",
			Text: "#EAF4EC", Muted: "#7C9483", OK: "#6ED492", Warn: "#DFAC52", Err: "#DF6E5A",
		},
		light: ThemeTokens{
			Accent: "#3B754B", Accent2: "#6B9E78", Canvas: "#F4F9F5", Surface: "#FFFFFF", Surface2: "#E8F1EB",
			Text: "#122117", Muted: "#566E5E", OK: "#227A44", Warn: "#A86E14", Err: "#BC3D2B",
		},
	},
	"amber": {
		label: "Golden Amber",
		dark: ThemeTokens{
			Accent: "#D99538", Accent2: "#F5CA78", Canvas: "#100D07", Surface: "#1B160D", Surface2: "#261F13",
			Text: "#FBF1DF", Muted: "#948267", OK: "#7DC492", Warn: "#F5B841", Err: "#E2674A",
		},
		light: ThemeTokens{
			Accent: "#B36E12", Accent2: "#D99538", Canvas: "#FCF8F0", Surface: "#FFFFFF", Surface2: "#F4EDE0",
			Text: "#231B0E", Muted: "#73634B", OK: "#2D7D4B", Warn: "#A36408", Err: "#C03E25",
		},
	},
	"steel": {
		label: "Cold Steel",
		dark: ThemeTokens{
			Accent: "#7A98B8", Accent2: "#AEC8E2", Canvas: "#0A0D12", Surface: "#121720", Surface2: "#1A2230",
			Text: "#EBF1F8", Muted: "#7F8FA3", OK: "#69C598", Warn: "#E0AE56", Err: "#E06D6D",
		},
		light: ThemeTokens{
			Accent: "#45688D", Accent2: "#7A98B8", Canvas: "#F4F7FA", Surface: "#FFFFFF", Surface2: "#E8EEF4",
			Text: "#131B24", Muted: "#58687A", OK: "#247D56", Warn: "#AD6F12", Err: "#C23D3D",
		},
	},
	"clay": {
		label: "Terracotta Clay",
		dark: ThemeTokens{
			Accent: "#C27252", Accent2: "#E6A082", Canvas: "#110C0A", Surface: "#1B1310", Surface2: "#261B16",
			Text: "#F8ECE6", Muted: "#947B70", OK: "#7BC095", Warn: "#E3A752", Err: "#E6634C",
		},
		light: ThemeTokens{
			Accent: "#A64E2E", Accent2: "#C27252", Canvas: "#FBF5F2", Surface: "#FFFFFF", Surface2: "#F3E8E2",
			Text: "#241611", Muted: "#735C52", OK: "#2A7C4F", Warn: "#AD6D12", Err: "#BF3420",
		},
	},
	"graphite": {
		label: "Studio Graphite",
		dark: ThemeTokens{
			Accent: "#9098A3", Accent2: "#C3CBD6", Canvas: "#0C0D0F", Surface: "#15171A", Surface2: "#1E2126",
			Text: "#F2F4F7", Muted: "#848B96", OK: "#6AC292", Warn: "#DFAB52", Err: "#DE6A6A",
		},
		light: ThemeTokens{
			Accent: "#4F5763", Accent2: "#7B8491", Canvas: "#F6F7F9", Surface: "#FFFFFF", Surface2: "#EAECEF",
			Text: "#14171C", Muted: "#606773", OK: "#237D50", Warn: "#AD6F12", Err: "#C03B3B",
		},
	},
	"ember": {
		label: "Volcanic Ember",
		dark: ThemeTokens{
			Accent: "#DE653C", Accent2: "#F7966F", Canvas: "#110A08", Surface: "#1C100C", Surface2: "#291812",
			Text: "#FAEDE8", Muted: "#94756B", OK: "#79C495", Warn: "#EEA94A", Err: "#F25849",
		},
		light: ThemeTokens{
			Accent: "#C4421A", Accent2: "#DE653C", Canvas: "#FCF5F2", Surface: "#FFFFFF", Surface2: "#F6E9E4",
			Text: "#24120D", Muted: "#755950", OK: "#267D4B", Warn: "#B3680C", Err: "#C82D20",
		},
	},
	"matrix": {
		label: "Phosphor Matrix",
		dark: ThemeTokens{
			Accent: "#38C172", Accent2: "#7CE6A6", Canvas: "#060D08", Surface: "#0C1810", Surface2: "#132419",
			Text: "#E6F8EC", Muted: "#6D947A", OK: "#4ADE80", Warn: "#E5B84B", Err: "#F06767",
		},
		light: ThemeTokens{
			Accent: "#188546", Accent2: "#38C172", Canvas: "#F2FAF5", Surface: "#FFFFFF", Surface2: "#E4F4EA",
			Text: "#0C2114", Muted: "#486E56", OK: "#167A3E", Warn: "#A86E10", Err: "#C43737",
		},
	},
	"mono": {
		label: "Pure Monochrome",
		dark: ThemeTokens{
			Accent: "#EDEDED", Accent2: "#FFFFFF", Canvas: "#090909", Surface: "#131313", Surface2: "#1D1D1D",
			Text: "#F5F5F5", Muted: "#8C8C8C", OK: "#E5E5E5", Warn: "#BDBDBD", Err: "#8E8E8E",
		},
		light: ThemeTokens{
			Accent: "#171717", Accent2: "#404040", Canvas: "#FAFAFA", Surface: "#FFFFFF", Surface2: "#EFEFEF",
			Text: "#111111", Muted: "#666666", OK: "#1F1F1F", Warn: "#525252", Err: "#737373",
		},
	},
	"nord": {
		label: "Nordic Frost",
		dark: ThemeTokens{
			Accent: "#88C0D0", Accent2: "#81A1C1", Canvas: "#1B202A", Surface: "#232936", Surface2: "#2E3440",
			Text: "#ECEFF4", Muted: "#8C98AD", OK: "#A3BE8C", Warn: "#EBCB8B", Err: "#BF616A",
		},
		light: ThemeTokens{
			Accent: "#4C7A96", Accent2: "#5E81AC", Canvas: "#F3F6FA", Surface: "#FFFFFF", Surface2: "#E5E9F0",
			Text: "#2E3440", Muted: "#5B6578", OK: "#4F7A48", Warn: "#A67621", Err: "#A83B44",
		},
	},
	"dracula": {
		label: "Dracula Neon",
		dark: ThemeTokens{
			Accent: "#BD93F9", Accent2: "#FF79C6", Canvas: "#13141C", Surface: "#1D1F2B", Surface2: "#282A36",
			Text: "#F8F8F2", Muted: "#8E97BA", OK: "#50FA7B", Warn: "#FFB86C", Err: "#FF5555",
		},
		light: ThemeTokens{
			Accent: "#7C4DFF", Accent2: "#D83A97", Canvas: "#F9F7FD", Surface: "#FFFFFF", Surface2: "#EFEBF9",
			Text: "#232533", Muted: "#616682", OK: "#1A8A44", Warn: "#B86014", Err: "#CC2B2B",
		},
	},
	"tokyo": {
		label: "Tokyo Night",
		dark: ThemeTokens{
			Accent: "#7AA2F7", Accent2: "#BB9AF7", Canvas: "#10121C", Surface: "#181B29", Surface2: "#222638",
			Text: "#C0CAF5", Muted: "#7882A8", OK: "#9ECE6A", Warn: "#E0AF68", Err: "#F7768E",
		},
		light: ThemeTokens{
			Accent: "#34548A", Accent2: "#5A4A78", Canvas: "#F2F4F9", Surface: "#FFFFFF", Surface2: "#E3E7F2",
			Text: "#1E2233", Muted: "#5B6280", OK: "#386F38", Warn: "#8F5E15", Err: "#B8344B",
		},
	},
	"catppuccin": {
		label: "Catppuccin Mocha",
		dark: ThemeTokens{
			Accent: "#CBA6F7", Accent2: "#89DCEB", Canvas: "#11111B", Surface: "#181825", Surface2: "#232334",
			Text: "#CDD6F4", Muted: "#878CA8", OK: "#A6E3A1", Warn: "#F9E2AF", Err: "#F38BA8",
		},
		light: ThemeTokens{
			Accent: "#8839EF", Accent2: "#04A5E5", Canvas: "#EFF1F5", Surface: "#FFFFFF", Surface2: "#E6E9EF",
			Text: "#4C4F69", Muted: "#6C6F85", OK: "#40A02B", Warn: "#DF8E1D", Err: "#D20F39",
		},
	},
	"sunset": {
		label: "Cyber Sunset",
		dark: ThemeTokens{
			Accent: "#F472B6", Accent2: "#FB923C", Canvas: "#120A14", Surface: "#1D1020", Surface2: "#2A172E",
			Text: "#FDF2F8", Muted: "#9E829F", OK: "#4ADE80", Warn: "#FBBF24", Err: "#FB7185",
		},
		light: ThemeTokens{
			Accent: "#C0267D", Accent2: "#EA580C", Canvas: "#FDF6FA", Surface: "#FFFFFF", Surface2: "#F8EAF2",
			Text: "#251326", Muted: "#755A75", OK: "#1F8248", Warn: "#B46A09", Err: "#C82849",
		},
	},
}

func Presets() []PresetMeta {
	out := make([]PresetMeta, 0, len(PresetNames))
	for _, id := range PresetNames {
		p := palettes[id]
		out = append(out, PresetMeta{
			ID:      id,
			Label:   p.label,
			Accent:  p.dark.Accent,
			Accent2: p.dark.Accent2,
			Canvas:  p.dark.Canvas,
			Surface: p.dark.Surface,
		})
	}
	return out
}

type ThemeDetail struct {
	PresetMeta
	Dark  ThemeTokens `json:"dark"`
	Light ThemeTokens `json:"light"`
}

type StyleOptions struct {
	Modes       []string `json:"modes"`
	Fonts       []string `json:"fonts"`
	IconStyles  []string `json:"iconStyles"`
	Patterns    []string `json:"patterns"`
	Borders     []string `json:"borders"`
	Densities   []string `json:"densities"`
	Headers     []string `json:"headers"`
	Aligns      []string `json:"aligns"`
	Dividers    []string `json:"dividers"`
	BadgeStyles []string `json:"badgeStyles"`
	Sections    []string `json:"sections"`
}

type ThemeCatalog struct {
	Presets []PresetMeta `json:"presets"`
	Options StyleOptions `json:"options"`
}

func Theme(id string) (ThemeDetail, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	pair, ok := palettes[id]
	if !ok {
		return ThemeDetail{}, false
	}
	dark := pair.dark
	dark.Name = id
	dark.Mode = ModeDark
	light := pair.light
	light.Name = id
	light.Mode = ModeLight
	return ThemeDetail{
		PresetMeta: PresetMeta{
			ID: id, Label: pair.label,
			Accent: dark.Accent, Accent2: dark.Accent2,
			Canvas: dark.Canvas, Surface: dark.Surface,
		},
		Dark:  dark,
		Light: light,
	}, true
}

func ThemeCatalogData() ThemeCatalog {
	return ThemeCatalog{
		Presets: Presets(),
		Options: StyleOptions{
			Modes:       []string{"dark", "light", "auto"},
			Fonts:       []string{"sans", "mono", "serif", "display", "geometric"},
			IconStyles:  []string{"filled", "outline", "minimal", "none"},
			Patterns:    []string{"grid", "dots", "mesh", "lines", "none"},
			Borders:     []string{"glass", "solid", "dashed", "glow", "none"},
			Densities:   []string{"compact", "balanced", "spacious"},
			Headers:     []string{"hero", "bento", "profile", "pulse", "ascii", "minimal", "none"},
			Aligns:      []string{"center", "left"},
			Dividers:    []string{"none", "line", "dots", "ascii"},
			BadgeStyles: []string{"flat-square", "flat", "plastic", "for-the-badge", "social"},
			Sections:    append([]string(nil), AllSections...),
		},
	}
}

func ResolveTheme(p Project) ThemeTokens {
	mode := p.CustomTheme.Mode
	if mode == "" {
		mode = p.Layout.ThemeMode
	}
	if mode != ModeLight {
		mode = ModeDark
	}
	return ResolveThemeMode(p, mode)
}

func ResolveThemeMode(p Project, mode Mode) ThemeTokens {
	key := strings.ToLower(strings.TrimSpace(p.AccentPreset))
	pair, ok := palettes[key]
	if !ok {
		key = "sand"
		pair = palettes[key]
	}

	var t ThemeTokens
	if mode == ModeLight {
		t = pair.light
		t.Mode = ModeLight
	} else {
		t = pair.dark
		t.Mode = ModeDark
	}
	t.Name = key
	t.Font = "sans"
	t.IconStyle = "filled"
	t.Pattern = "grid"
	t.BorderStyle = "glass"
	t.Density = "balanced"
	t.Radius = 16
	t.Glow = 60

	c := p.CustomTheme
	if v := normalizeHex(c.Accent); v != "" {
		t.Accent = v
	}
	if v := normalizeHex(c.Accent2); v != "" {
		t.Accent2 = v
	}
	if v := normalizeHex(c.Canvas); v != "" {
		t.Canvas = v
	}
	if v := normalizeHex(c.Surface); v != "" {
		t.Surface = v
	}
	if v := normalizeHex(c.Surface2); v != "" {
		t.Surface2 = v
	}
	if v := normalizeHex(c.Text); v != "" {
		t.Text = v
	}
	if v := normalizeHex(c.Muted); v != "" {
		t.Muted = v
	}
	if v := normalizeHex(c.OK); v != "" {
		t.OK = v
	}
	if v := normalizeHex(c.Warn); v != "" {
		t.Warn = v
	}
	if v := normalizeHex(c.Err); v != "" {
		t.Err = v
	}
	if strings.TrimSpace(c.Font) != "" {
		t.Font = strings.TrimSpace(c.Font)
	}
	if strings.TrimSpace(c.IconStyle) != "" {
		t.IconStyle = strings.ToLower(strings.TrimSpace(c.IconStyle))
	}
	if strings.TrimSpace(c.Pattern) != "" {
		t.Pattern = strings.ToLower(strings.TrimSpace(c.Pattern))
	}
	if strings.TrimSpace(c.BorderStyle) != "" {
		t.BorderStyle = strings.ToLower(strings.TrimSpace(c.BorderStyle))
	}
	if strings.TrimSpace(c.Density) != "" {
		t.Density = strings.ToLower(strings.TrimSpace(c.Density))
	}
	if c.Radius > 0 {
		if c.Radius > 28 {
			t.Radius = 28
		} else {
			t.Radius = c.Radius
		}
	}
	if c.Glow > 0 {
		if c.Glow > 100 {
			t.Glow = 100
		} else {
			t.Glow = c.Glow
		}
	}
	return t
}

func normalizeHex(v string) string {
	s := strings.TrimSpace(v)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, "#") {
		s = "#" + s
	}
	if len(s) != 7 {
		return ""
	}
	for _, r := range s[1:] {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return ""
		}
	}
	return strings.ToUpper(s)
}

var langColorTable = map[string]string{
	"go": "00ADD8", "golang": "00ADD8",
	"rust": "CE422B", "rs": "CE422B",
	"typescript": "3178C6", "ts": "3178C6",
	"javascript": "F7DF1E", "js": "F7DF1E",
	"python": "3572A5", "py": "3572A5",
	"dart":   "00B4AB",
	"kotlin": "A97BFF", "kt": "A97BFF",
	"swift": "F05138",
	"c++":   "F34B7D", "cpp": "F34B7D",
	"c":  "555555",
	"c#": "178600", "csharp": "178600",
	"ruby": "CC342D", "rb": "CC342D",
	"java":  "B07219",
	"php":   "777BB4",
	"html":  "E34C26",
	"css":   "563D7C",
	"scss":  "CD6799",
	"shell": "89E051", "bash": "89E051", "sh": "89E051",
	"cmake":       "DA3434",
	"lua":         "3B82F6",
	"objective-c": "438EFF",
	"zig":         "F7A41D",
	"elixir":      "6E4A7E",
	"haskell":     "5E5086",
	"scala":       "DC322F",
	"sql":         "E38C00",
	"yaml":        "CB171E",
	"json":        "6B7280",
	"markdown":    "083FA1",
	"docker":      "2496ED", "dockerfile": "2496ED",
	"hcl": "844FBA", "terraform": "844FBA",
	"vue":    "41B883",
	"svelte": "FF3E00",
	"astro":  "FF5D01",
}

var stackLabels = map[string]string{
	"ts": "TypeScript", "typescript": "TypeScript", "js": "JavaScript",
	"javascript": "JavaScript", "node": "Node.js", "nodejs": "Node.js",
	"bun": "Bun", "deno": "Deno",
	"go": "Go", "golang": "Go", "rust": "Rust", "python": "Python",
	"py": "Python", "dart": "Dart", "flutter": "Flutter",
	"java": "Java", "kotlin": "Kotlin", "swift": "Swift",
	"ruby": "Ruby", "php": "PHP", "c": "C",
	"cpp": "C++", "c++": "C++", "csharp": "C#", "c#": "C#",
	"shell": "Shell", "bash": "Bash",
	"docker": "Docker", "kubernetes": "Kubernetes", "k8s": "Kubernetes",
	"terraform": "Terraform", "hcl": "Terraform",
	"react": "React", "next": "Next.js", "nextjs": "Next.js",
	"vue": "Vue", "svelte": "Svelte", "astro": "Astro", "vite": "Vite",
	"tailwind": "Tailwind CSS", "tailwindcss": "Tailwind CSS",
	"postgres": "PostgreSQL", "postgresql": "PostgreSQL",
	"redis": "Redis", "sqlite": "SQLite", "mongodb": "MongoDB",
	"graphql": "GraphQL", "grpc": "gRPC", "mcp": "MCP",
}

func StackName(v string) string {
	k := strings.ToLower(strings.TrimSpace(v))
	if n, ok := stackLabels[k]; ok {
		return n
	}
	return strings.TrimSpace(v)
}

func LanguageColor(name, preset string) string {
	if c, ok := langColorTable[strings.ToLower(strings.TrimSpace(name))]; ok {
		return c
	}
	return accentFor(preset)
}

func LanguageHex(name, fallback string) string {
	if c, ok := langColorTable[strings.ToLower(strings.TrimSpace(name))]; ok {
		return "#" + c
	}
	if h := normalizeHex(fallback); h != "" {
		return h
	}
	return "#8B95A5"
}

func accentFor(preset string) string {
	key := strings.ToLower(strings.TrimSpace(preset))
	if pair, ok := palettes[key]; ok {
		return strings.TrimPrefix(pair.dark.Accent2, "#")
	}
	return "E2B77A"
}
