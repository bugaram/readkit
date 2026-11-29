package scan

import (
	"bufio"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"readkit/internal/core"
)

var (
	routeCallRe       = regexp.MustCompile("(?i)(?:@|app\\.|router\\.|r\\.|mux\\.|server\\.|route\\.)?\\b(get|post|put|patch|delete|head|options)\\b\\s*\\(?\\s*[\"'`]([^\"'`]{1,140})[\"'`]")
	goRouteRe         = regexp.MustCompile("(?i)\\b(?:HandleFunc|Handle)\\s*\\(\\s*[\"'`](GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\\s+([^\"'`\\s]{1,140})[\"'`]")
	routeLitRe        = regexp.MustCompile(`(?im)^\s*(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\s+(/[A-Za-z0-9_\-/{}.$:]+)`)
	portRe            = regexp.MustCompile(`(?i)(?::|\bport\s*[:=]\s*"?|\bPORT\s*=\s*"?)([0-9]{2,5})\b`)
	hostRe            = regexp.MustCompile(`(?i)\b(0\.0\.0\.0|127\.0\.0\.1|localhost)\b`)
	cmdPkgRe          = regexp.MustCompile(`(?m)^\s*(?:\$\s*)?((?:npm|pnpm|yarn|bun|deno|cargo|pip|poetry|uv|docker|kubectl|composer|flutter)\s+[^\n]{1,160})`)
	cmdGoRe           = regexp.MustCompile(`(?m)^\s*(?:\$\s*)?(go\s+(?:run|build|test|install|get|mod|vet|fmt|generate|clean|env|version)\b[^\n]{0,160})`)
	cmdGitRe          = regexp.MustCompile(`(?m)^\s*(?:\$\s*)?(git\s+(?:clone|pull|checkout|fetch|submodule|init)\b[^\n]{0,160})`)
	cmdMakeRe         = regexp.MustCompile(`(?m)^\s*(?:\$\s*)?(make\s+[a-zA-Z0-9][a-zA-Z0-9_\-]{0,40}(?:\s+[^\n]{0,120})?)`)
	pkgScriptsStartRe = regexp.MustCompile(`"scripts"\s*:\s*\{`)
	makeTargetRe      = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9_\-]{0,40}):(?:\s+[^=]*)?$`)
	makePhonyRe       = regexp.MustCompile(`^\.PHONY\s*:\s*(.+)$`)
	versionRe         = regexp.MustCompile(`v?(\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.\-]+)?)`)
	licenseRe         = regexp.MustCompile(`(?i)\b(MIT|Apache[- ]?2\.0|GPL[- ]?[23]\.0|BSD[- ]?[23]|MPL[- ]?2\.0|ISC|Unlicense)\b`)
	findingRe         = regexp.MustCompile(`(?i)\b(TODO|FIXME|HACK|XXX|BUG)\b[:\s-]*(.{0,120})`)
	envLineRe         = regexp.MustCompile(`^\s*(?:export\s+)?([A-Z][A-Z0-9_]{1,63})=([^\r\n]*)$`)
	envGoRe           = regexp.MustCompile("os\\.(?:Getenv|LookupEnv)\\(\\s*[\"'`]([A-Z][A-Z0-9_]{1,63})[\"'`]\\s*\\)")
	envJSPropRe       = regexp.MustCompile(`(?:process\.env|import\.meta\.env|Bun\.env)\.([A-Z][A-Z0-9_]{1,63})\b`)
	envJSIdxRe        = regexp.MustCompile("(?:process\\.env|import\\.meta\\.env|Deno\\.env\\.get)\\s*[\\[(]\\s*[\"'`]([A-Z][A-Z0-9_]{1,63})[\"'`]\\s*[\\])]")
	envPyRe           = regexp.MustCompile(`os\.(?:getenv|environ\.get)\(\s*["']([A-Z][A-Z0-9_]{1,63})["']|os\.environ\[\s*["']([A-Z][A-Z0-9_]{1,63})["']\s*\]`)
	envRustRe         = regexp.MustCompile(`(?:(?:std::)?env::(?:var|var_os)|(?:option_)?env!)\(\s*"([A-Z][A-Z0-9_]{1,63})"`)
	envDartRe         = regexp.MustCompile(`(?:Platform\.environment\[|String\.fromEnvironment\()\s*["']([A-Z][A-Z0-9_]{1,63})["']`)
	envShellDefaultRe = regexp.MustCompile(`\$\{([A-Z][A-Z0-9_]{1,63}):-([^}\r\n]{0,120})\}`)
	headingRe         = regexp.MustCompile(`^(#{1,4})\s+(.+)$`)
	bulletRe          = regexp.MustCompile(`^\s*(?:[-*+]|\d+\.)\s+(.+)$`)
	mdLinkRe          = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	tfExtRe           = regexp.MustCompile(`(?m)\.tf(?:\s|$)`)
	mcpWordRe         = regexp.MustCompile(`(?i)\bmcp\b`)
)

func Routes(content string) []core.APIRoute {
	seen := map[string]bool{}
	var out []core.APIRoute
	add := func(method, path string) {
		method = strings.ToUpper(strings.TrimSpace(method))
		path = strings.TrimSpace(path)
		if path == "" || !strings.HasPrefix(path, "/") {
			return
		}
		key := method + " " + path
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, core.APIRoute{Method: method, Path: path, Summary: summary(method, path), Group: group(path)})
	}
	for _, m := range routeCallRe.FindAllStringSubmatch(content, -1) {
		add(m[1], m[2])
	}
	for _, m := range goRouteRe.FindAllStringSubmatch(content, -1) {
		add(m[1], m[2])
	}
	for _, m := range routeLitRe.FindAllStringSubmatch(content, -1) {
		add(m[1], m[2])
	}
	return out
}

func summary(method, path string) string {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '-' || r == '_' })
	for i := range parts {
		r := []rune(parts[i])
		if len(r) > 0 {
			parts[i] = strings.ToUpper(string(r[:1])) + string(r[1:])
		}
	}
	resource := strings.Join(parts, " ")
	if resource == "" {
		resource = "raiz"
	}
	verbs := map[string]string{
		"GET": "Lista", "POST": "Cria", "PUT": "Atualiza", "PATCH": "Edita", "DELETE": "Remove",
	}
	verb := verbs[method]
	if verb == "" {
		verb = method
	}
	return verb + " " + strings.ToLower(resource)
}

func group(path string) string {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return "geral"
	}
	if strings.HasPrefix(parts[0], "api") && len(parts) > 1 {
		return parts[1]
	}
	return parts[0]
}

func Listen(content string) core.ListenInfo {
	var info core.ListenInfo
	if m := portRe.FindStringSubmatch(content); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n < 65536 {
			info.Port = m[1]
		}
	}
	if m := hostRe.FindStringSubmatch(content); len(m) > 1 {
		info.Host = m[1]
	}
	if info.Host != "" || info.Port != "" {
		info.Protocol = "http"
	}
	return info
}

func Commands(content string) []core.Command {
	seen := map[string]bool{}
	var out []core.Command
	addCmd := func(lbl, cmd string) {
		cmd = strings.TrimSpace(strings.TrimRight(cmd, "`"))
		if cmd == "" || seen[cmd] {
			return
		}
		seen[cmd] = true
		if lbl == "" {
			lbl = label(cmd)
		}
		out = append(out, core.Command{Label: lbl, Command: cmd})
	}

	for _, re := range []*regexp.Regexp{cmdPkgRe, cmdGoRe, cmdGitRe} {
		for _, m := range re.FindAllStringSubmatch(content, -1) {
			addCmd("", m[1])
		}
	}
	for _, m := range cmdMakeRe.FindAllStringSubmatch(content, -1) {
		fields := strings.Fields(m[1])
		if len(fields) >= 2 && isMakeProse(fields[1]) {
			continue
		}
		addCmd("", m[1])
	}
	for _, c := range extractPackageScripts(content) {
		addCmd(c.Label, c.Command)
	}
	for _, c := range extractMakefileTargets(content) {
		addCmd(c.Label, c.Command)
	}

	if len(out) > core.MaxCommands {
		out = out[:core.MaxCommands]
	}
	return out
}

func isMakeProse(word string) bool {
	switch strings.ToLower(word) {
	case "sure", "it", "a", "an", "the", "this", "that", "your", "sense", "changes", "use":
		return true
	}
	return false
}

func extractPackageScripts(content string) []core.Command {
	var out []core.Command
	locs := pkgScriptsStartRe.FindAllStringIndex(content, -1)
	for _, loc := range locs {
		openIdx := loc[1] - 1
		block := extractJSONObject(content[openIdx:])
		if block == "" {
			continue
		}
		dec := json.NewDecoder(strings.NewReader(block))
		tok, err := dec.Token()
		if err != nil || tok != json.Delim('{') {
			continue
		}
		for dec.More() {
			kTok, err := dec.Token()
			if err != nil {
				break
			}
			vTok, err := dec.Token()
			if err != nil {
				break
			}
			name, okK := kTok.(string)
			val, okV := vTok.(string)
			if !okK || !okV || strings.TrimSpace(name) == "" || strings.TrimSpace(val) == "" {
				continue
			}
			if isLifecycleNoise(name) {
				continue
			}
			out = append(out, core.Command{
				Label:   scriptLabel(name),
				Command: "npm run " + name,
			})
		}
	}
	return out
}

func extractJSONObject(s string) string {
	if len(s) == 0 || s[0] != '{' {
		return ""
	}
	depth := 0
	inStr := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if inStr {
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[:i+1]
			}
		}
	}
	return ""
}

func isLifecycleNoise(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "preinstall", "postinstall", "prepare", "prepublish", "prepublishonly":
		return true
	}
	return false
}

func scriptLabel(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	switch {
	case n == "build" || strings.HasPrefix(n, "build:"):
		return "Build"
	case n == "test" || strings.HasPrefix(n, "test:"):
		return "Testes"
	case n == "lint" || n == "format" || n == "fmt" || n == "check" || n == "typecheck":
		return "Lint"
	case n == "dev" || n == "start" || n == "serve" || n == "preview":
		return "Executar"
	default:
		return label("npm run " + n)
	}
}

func extractMakefileTargets(content string) []core.Command {
	lines := strings.Split(content, "\n")
	phony := map[string]bool{}
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if m := makePhonyRe.FindStringSubmatch(strings.TrimSpace(line)); len(m) > 1 {
			for _, f := range strings.Fields(m[1]) {
				phony[f] = true
			}
		}
	}

	var out []core.Command
	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if line == "" || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ".") {
			continue
		}
		m := makeTargetRe.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		target := m[1]
		if isIgnoredTarget(target) {
			continue
		}
		hasRecipe := false
		for j := i + 1; j < len(lines); j++ {
			next := strings.TrimRight(lines[j], "\r")
			if strings.TrimSpace(next) == "" || strings.HasPrefix(strings.TrimSpace(next), "#") {
				continue
			}
			if strings.HasPrefix(next, "\t") {
				hasRecipe = true
			}
			break
		}
		if !hasRecipe && !phony[target] {
			continue
		}
		out = append(out, core.Command{
			Label:   label("make " + target),
			Command: "make " + target,
		})
	}
	return out
}

func isIgnoredTarget(name string) bool {
	switch strings.ToLower(name) {
	case "http", "https", "mailto", "default", "case", "services", "version", "volumes", "networks", "ports", "environment", "depends_on", "image", "container_name", "all":
		return true
	}
	return false
}

func label(command string) string {
	c := strings.ToLower(command)
	switch {
	case strings.Contains(c, " install "):
		return "Instalar"
	case strings.Contains(c, " build"):
		return "Build"
	case strings.Contains(c, " test"):
		return "Testes"
	case strings.Contains(c, " lint") || strings.Contains(c, " fmt") || strings.Contains(c, " vet"):
		return "Lint"
	case strings.Contains(c, " run"), strings.Contains(c, " start"), strings.Contains(c, " serve"), strings.Contains(c, " dev"):
		return "Executar"
	case strings.HasPrefix(c, "docker"):
		return "Docker"
	case strings.HasPrefix(c, "git "):
		return "Clone"
	default:
		return "Comando"
	}
}

var stackHints = []struct {
	needle string
	stack  string
}{
	{"cargo.toml", "rust"}, {"cargo ", "rust"},
	{"go.mod", "go"}, {"go run", "go"},
	{"package.json", "node"}, {"npm ", "node"}, {"pnpm ", "node"}, {"yarn ", "node"},
	{"bun.lockb", "bun"}, {"bun.lock", "bun"}, {"bunfig.toml", "bun"}, {"bun run", "bun"}, {"bun install", "bun"}, {"bun test", "bun"},
	{"deno.json", "deno"}, {"deno.jsonc", "deno"}, {"deno.lock", "deno"}, {"deno run", "deno"}, {"deno task", "deno"}, {"deno.land", "deno"},
	{"pyproject.toml", "python"}, {"requirements.txt", "python"}, {"pip ", "python"},
	{"pubspec.yaml", "dart"}, {"flutter", "flutter"},
	{"dockerfile", "docker"}, {"docker compose", "docker"}, {"docker-compose", "docker"},
	{"kubernetes", "kubernetes"},
	{"terraform", "terraform"}, {".tfvars", "terraform"},
	{"tsconfig.json", "typescript"},
	{".tsx", "react"}, {"\"react\"", "react"},
	{"next.config", "nextjs"}, {"\"next\"", "nextjs"}, {"next.js", "nextjs"}, {"nextjs", "nextjs"},
	{".svelte", "svelte"}, {"svelte.config", "svelte"}, {"\"svelte\"", "svelte"},
	{".astro", "astro"}, {"astro.config", "astro"}, {"\"astro\"", "astro"},
	{".vue", "vue"}, {"\"vue\"", "vue"},
	{"vite.config", "vite"}, {"tailwind", "tailwindcss"},
	{"postgresql", "postgresql"}, {"postgres", "postgresql"}, {"pgx", "postgresql"}, {"lib/pq", "postgresql"}, {"psycopg", "postgresql"},
	{"redis", "redis"}, {"go-redis", "redis"}, {"ioredis", "redis"},
	{"sqlite", "sqlite"}, {"better-sqlite3", "sqlite"}, {"modernc.org/sqlite", "sqlite"},
	{"mongodb", "mongodb"}, {"mongoose", "mongodb"}, {"mongo-driver", "mongodb"},
	{"graphql", "graphql"}, {".graphql", "graphql"}, {"gqlgen", "graphql"}, {"apollo", "graphql"},
	{"grpc", "grpc"}, {".proto", "grpc"}, {"google.golang.org/grpc", "grpc"}, {"tonic", "grpc"},
	{"modelcontextprotocol", "mcp"}, {"mcp-server", "mcp"}, {"/mcp", "mcp"},
	{"pom.xml", "java"}, {"build.gradle", "java"},
	{"gemfile", "ruby"}, {"composer.json", "php"},
}

func Stack(files []string, content string) []string {
	joined := strings.ToLower(strings.Join(files, " ") + " " + content)
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, h := range stackHints {
		if strings.Contains(joined, h.needle) {
			add(h.stack)
		}
	}
	if !seen["terraform"] && tfExtRe.MatchString(joined) {
		add("terraform")
	}
	if !seen["mcp"] && mcpWordRe.MatchString(joined) {
		add("mcp")
	}
	if seen["flutter"] && !seen["dart"] {
		add("dart")
	}
	return out
}

func EnvVars(content string) []core.EnvVar {
	var order []string
	byName := map[string]*core.EnvVar{}

	upsert := func(name, defVal string, required bool, desc string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if cur, ok := byName[name]; ok {
			if cur.Default == "" && defVal != "" {
				cur.Default = defVal
				cur.Required = false
			}
			if cur.Description == "" && desc != "" {
				cur.Description = desc
			}
			if required && cur.Default == "" {
				cur.Required = true
			}
			return
		}
		order = append(order, name)
		byName[name] = &core.EnvVar{
			Name:        name,
			Default:     defVal,
			Required:    required,
			Description: desc,
		}
	}

	var prevComment string
	sc := bufio.NewScanner(strings.NewReader(content))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			prevComment = ""
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			c := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			if c == "" || strings.Trim(c, "-=#* ") == "" || envLineRe.MatchString(c) {
				prevComment = ""
			} else {
				prevComment = c
			}
			continue
		}
		if m := envLineRe.FindStringSubmatch(raw); len(m) == 3 {
			rawVal := strings.TrimSpace(m[2])
			if !strings.HasPrefix(rawVal, "=") {
				val, inlineDesc := parseEnvValue(rawVal)
				desc := inlineDesc
				if desc == "" {
					desc = prevComment
				}
				req := val == "" || isEnvPlaceholder(val)
				if isWrappedPlaceholder(val) {
					val = ""
				}
				upsert(m[1], val, req, desc)
			}
		}
		prevComment = ""
	}

	for _, m := range envShellDefaultRe.FindAllStringSubmatch(content, -1) {
		upsert(m[1], strings.TrimSpace(m[2]), false, "")
	}
	for _, re := range []*regexp.Regexp{envGoRe, envJSPropRe, envJSIdxRe, envRustRe, envDartRe} {
		for _, m := range re.FindAllStringSubmatch(content, -1) {
			upsert(m[1], "", false, "")
		}
	}
	for _, m := range envPyRe.FindAllStringSubmatch(content, -1) {
		name := m[1]
		if name == "" {
			name = m[2]
		}
		upsert(name, "", false, "")
	}

	out := make([]core.EnvVar, 0, len(order))
	for _, name := range order {
		out = append(out, *byName[name])
		if len(out) >= core.MaxEnvVars {
			break
		}
	}
	return out
}

func parseEnvValue(raw string) (string, string) {
	if raw == "" {
		return "", ""
	}
	if raw[0] == '"' || raw[0] == '\'' {
		q := raw[0]
		for i := 1; i < len(raw); i++ {
			if raw[i] == q && raw[i-1] != '\\' {
				val := raw[1:i]
				rest := strings.TrimSpace(raw[i+1:])
				if strings.HasPrefix(rest, "#") {
					return val, strings.TrimSpace(strings.TrimPrefix(rest, "#"))
				}
				return val, ""
			}
		}
	}
	if idx := strings.Index(raw, " #"); idx >= 0 {
		return strings.TrimSpace(raw[:idx]), strings.TrimSpace(raw[idx+2:])
	}
	if idx := strings.Index(raw, "\t#"); idx >= 0 {
		return strings.TrimSpace(raw[:idx]), strings.TrimSpace(raw[idx+2:])
	}
	return strings.TrimSpace(raw), ""
}

func isWrappedPlaceholder(v string) bool {
	return len(v) >= 2 && strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">")
}

func isEnvPlaceholder(v string) bool {
	l := strings.ToLower(strings.TrimSpace(v))
	return isWrappedPlaceholder(l) || l == "changeme" || l == "replace_me" || l == "xxx" ||
		strings.HasPrefix(l, "your_") || strings.HasPrefix(l, "your-")
}

func Features(readme string) []string {
	var out []string
	seen := map[string]bool{}
	inCode := false
	inSection := false
	secLevel := 0

	sc := bufio.NewScanner(strings.NewReader(readme))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if m := headingRe.FindStringSubmatch(trimmed); len(m) == 3 {
			lvl := len(m[1])
			title := strings.ToLower(cleanFeatureText(m[2]))
			if isFeaturesHeading(title) {
				inSection = true
				secLevel = lvl
				continue
			}
			if inSection && lvl <= secLevel {
				inSection = false
			}
			continue
		}
		if !inSection {
			continue
		}
		if m := bulletRe.FindStringSubmatch(line); len(m) == 2 {
			text := cleanFeatureText(m[1])
			if text == "" || len([]rune(text)) < 6 {
				continue
			}
			r := []rune(text)
			if len(r) > 160 {
				text = strings.TrimSpace(string(r[:160]))
			}
			key := strings.ToLower(text)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, text)
			if len(out) >= 12 {
				break
			}
		}
	}
	return out
}

func isFeaturesHeading(title string) bool {
	for _, kw := range []string{"feature", "highlight", "funcionalidade", "recurso", "destaque", "capabilit"} {
		if strings.Contains(title, kw) {
			return true
		}
	}
	return false
}

func cleanFeatureText(s string) string {
	s = strings.TrimSpace(s)
	for _, prefix := range []string{"[ ] ", "[x] ", "[X] "} {
		s = strings.TrimPrefix(s, prefix)
	}
	if strings.HasPrefix(s, "![") || strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return ""
	}
	s = mdLinkRe.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("**", "", "__", "", "`", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func Findings(content string) []core.Finding {
	return FindingsInFile("", content)
}

func FindingsInFile(relPath, content string) []core.Finding {
	severity := map[string]core.Severity{
		"TODO":  core.SeverityLow,
		"FIXME": core.SeverityMedium,
		"HACK":  core.SeverityMedium,
		"XXX":   core.SeverityHigh,
		"BUG":   core.SeverityHigh,
	}
	seen := map[string]bool{}
	var out []core.Finding
	sc := bufio.NewScanner(strings.NewReader(content))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := strings.TrimSpace(sc.Text())
		m := findingRe.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		kind := strings.ToUpper(m[1])
		title := strings.TrimSpace(strings.Trim(m[2], "*/#!- "))
		if title == "" {
			title = kind
		}
		detail := line
		if relPath != "" {
			detail = fmt.Sprintf("%s:%d: %s", relPath, lineNum, line)
		}
		key := kind + ":" + detail
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, core.Finding{
			Severity:   severity[kind],
			Title:      title,
			Detail:     detail,
			Confidence: "high",
		})
		if len(out) >= 24 {
			break
		}
	}
	return out
}

func Version(content string) string {
	m := versionRe.FindString(content)
	if m == "" {
		return ""
	}
	if !strings.HasPrefix(m, "v") {
		m = "v" + m
	}
	return m
}

func License(content string) string {
	m := licenseRe.FindStringSubmatch(content)
	if len(m) > 1 {
		return strings.ToUpper(strings.ReplaceAll(m[1], " ", "-"))
	}
	return ""
}

func Language(content string) string {
	c := strings.ToLower(content)
	switch {
	case strings.Contains(c, "cargo.toml") || strings.Contains(c, "rust"):
		return "Rust"
	case strings.Contains(c, "go.mod") || strings.Contains(c, "golang"):
		return "Go"
	case strings.Contains(c, "package.json") && (strings.Contains(c, "typescript") || strings.Contains(c, "tsconfig")):
		return "TypeScript"
	case strings.Contains(c, "package.json"):
		return "JavaScript"
	case strings.Contains(c, "pyproject.toml") || strings.Contains(c, "requirements.txt"):
		return "Python"
	case strings.Contains(c, "pubspec.yaml"):
		return "Dart"
	case strings.Contains(c, "pom.xml"):
		return "Java"
	case strings.Contains(c, "gemfile"):
		return "Ruby"
	}
	return ""
}
