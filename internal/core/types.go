package core

type Severity string
type Status string
type Mode string

const (
	SeverityHigh   Severity = "high"
	SeverityMedium Severity = "medium"
	SeverityLow    Severity = "low"

	StatusStable       Status = "stable"
	StatusBeta         Status = "beta"
	StatusExperimental Status = "experimental"
	StatusArchived     Status = "archived"

	ModeDark  Mode = "dark"
	ModeLight Mode = "light"
	ModeAuto  Mode = "auto"
)

type CustomTheme struct {
	Mode        Mode   `json:"mode,omitempty"`
	Accent      string `json:"accent,omitempty"`
	Accent2     string `json:"accent2,omitempty"`
	Canvas      string `json:"canvas,omitempty"`
	Surface     string `json:"surface,omitempty"`
	Surface2    string `json:"surface2,omitempty"`
	Text        string `json:"text,omitempty"`
	Muted       string `json:"muted,omitempty"`
	OK          string `json:"ok,omitempty"`
	Warn        string `json:"warn,omitempty"`
	Err         string `json:"err,omitempty"`
	Font        string `json:"font,omitempty"`
	IconStyle   string `json:"iconStyle,omitempty"`
	Pattern     string `json:"pattern,omitempty"`
	BorderStyle string `json:"borderStyle,omitempty"`
	Density     string `json:"density,omitempty"`
	Radius      int    `json:"radius,omitempty"`
	Glow        int    `json:"glow,omitempty"`
}

type APIRoute struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
	Group   string `json:"group"`
}

type TrafficEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type ListenInfo struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Protocol string `json:"protocol"`
}

type EnvVar struct {
	Name        string `json:"name"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
}

type SourceContext struct {
	Readme   string   `json:"readme"`
	Files    []string `json:"files"`
	Manifest string   `json:"manifest"`
	Notes    []string `json:"notes"`
}

type Command struct {
	Label   string `json:"label"`
	Command string `json:"command"`
}

type Metric struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Hint  string `json:"hint"`
}

type Finding struct {
	Severity   Severity `json:"severity"`
	Title      string   `json:"title"`
	Detail     string   `json:"detail"`
	Confidence string   `json:"confidence"`
}

type TerminalLine struct {
	Text string `json:"text"`
	Type string `json:"type"`
}

type Language struct {
	Name    string  `json:"name"`
	Percent float64 `json:"percent"`
	Color   string  `json:"color,omitempty"`
}

type AuditItem struct {
	ID         string `json:"id"`
	Level      string `json:"level"`
	Title      string `json:"title"`
	Suggestion string `json:"suggestion,omitempty"`
}

type AuditReport struct {
	Score      int         `json:"score"`
	Grade      string      `json:"grade"`
	Checks     []AuditItem `json:"checks"`
	Highlights []string    `json:"highlights,omitempty"`
}

type Project struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	Owner              string         `json:"owner"`
	RepoURL            string         `json:"repoUrl"`
	Homepage           string         `json:"homepage"`
	Tagline            string         `json:"tagline"`
	Description        string         `json:"description"`
	Language           string         `json:"language,omitempty"`
	PrimaryLanguage    string         `json:"primaryLanguage"`
	SecondaryLanguages []Language     `json:"secondaryLanguages"`
	Stack              []string       `json:"stack"`
	Topics             []string       `json:"topics"`
	Features           []string       `json:"features,omitempty"`
	License            string         `json:"license"`
	Version            string         `json:"version"`
	Status             Status         `json:"status"`
	Stars              int            `json:"stars"`
	Forks              int            `json:"forks"`
	UpdatedAt          string         `json:"updatedAt"`
	AccentPreset       string         `json:"accentPreset"`
	CustomTheme        CustomTheme    `json:"customTheme"`
	Layout             Layout         `json:"layout"`
	Commands           []Command      `json:"commands"`
	Metrics            []Metric       `json:"metrics"`
	Findings           []Finding      `json:"findings"`
	TerminalLines      []TerminalLine `json:"terminalLines"`
	APIRoutes          []APIRoute     `json:"apiRoutes"`
	Traffic            []TrafficEdge  `json:"traffic"`
	Listen             ListenInfo     `json:"listen"`
	EnvVars            []EnvVar       `json:"envVars,omitempty"`
	SourceContext      SourceContext  `json:"sourceContext"`
}
