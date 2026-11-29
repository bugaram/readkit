package scan

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"readkit/internal/core"
)

const maxFileReadBytes = 256 * 1024
const maxSourceFiles = 24

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".next":        true,
	"__pycache__":  true,
	".venv":        true,
	"bin":          true,
	"coverage":     true,
}

var manifestFiles = map[string]bool{
	"go.mod":              true,
	"package.json":        true,
	"cargo.toml":          true,
	"pyproject.toml":      true,
	"pubspec.yaml":        true,
	"readme.md":           true,
	"readme":              true,
	"license":             true,
	"license.md":          true,
	"license.txt":         true,
	".env.example":        true,
	".env.template":       true,
	".env.sample":         true,
	"dockerfile":          true,
	"makefile":            true,
	"docker-compose.yml":  true,
	"docker-compose.yaml": true,
	"tsconfig.json":       true,
	"requirements.txt":    true,
}

var extLangs = map[string]string{
	".go":     "Go",
	".ts":     "TypeScript",
	".tsx":    "TypeScript",
	".mts":    "TypeScript",
	".cts":    "TypeScript",
	".js":     "JavaScript",
	".jsx":    "JavaScript",
	".mjs":    "JavaScript",
	".cjs":    "JavaScript",
	".py":     "Python",
	".pyw":    "Python",
	".rs":     "Rust",
	".dart":   "Dart",
	".kt":     "Kotlin",
	".kts":    "Kotlin",
	".swift":  "Swift",
	".java":   "Java",
	".cpp":    "C++",
	".cc":     "C++",
	".cxx":    "C++",
	".hpp":    "C++",
	".hh":     "C++",
	".hxx":    "C++",
	".c":      "C",
	".h":      "C",
	".cs":     "C#",
	".rb":     "Ruby",
	".rake":   "Ruby",
	".php":    "PHP",
	".html":   "HTML",
	".htm":    "HTML",
	".css":    "CSS",
	".scss":   "SCSS",
	".sass":   "SCSS",
	".sh":     "Shell",
	".bash":   "Shell",
	".zsh":    "Shell",
	".sql":    "SQL",
	".yml":    "YAML",
	".yaml":   "YAML",
	".vue":    "Vue",
	".svelte": "Svelte",
	".astro":  "Astro",
	".tf":     "HCL",
	".tfvars": "HCL",
	".lua":    "Lua",
	".zig":    "Zig",
	".ex":     "Elixir",
	".exs":    "Elixir",
	".hs":     "Haskell",
	".scala":  "Scala",
	".cmake":  "CMake",
}

var sourceExts = map[string]bool{
	".go":     true,
	".ts":     true,
	".tsx":    true,
	".mts":    true,
	".js":     true,
	".jsx":    true,
	".mjs":    true,
	".py":     true,
	".rs":     true,
	".dart":   true,
	".kt":     true,
	".swift":  true,
	".java":   true,
	".rb":     true,
	".php":    true,
	".vue":    true,
	".svelte": true,
	".astro":  true,
	".sql":    true,
	".proto":  true,
	".tf":     true,
	".c":      true,
	".cpp":    true,
	".cs":     true,
	".sh":     true,
}

type walkedFile struct {
	rel  string
	abs  string
	size int64
}

type readEntry struct {
	rel     string
	content string
}

type dirMeta struct {
	name        string
	version     string
	license     string
	description string
	homepage    string
	repoURL     string
	owner       string
	readme      string
	readmeTitle string
	readmeTag   string
	manifest    string
}

func Directory(root string) (core.Project, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return core.Project{}, err
	}
	rootInfo, err := os.Stat(absRoot)
	if err != nil {
		return core.Project{}, err
	}
	if !rootInfo.IsDir() {
		return core.Project{}, fmt.Errorf("caminho não é um diretório: %s", root)
	}

	var allFiles []string
	var manifests []walkedFile
	var sources []walkedFile
	langBytes := map[string]int64{}
	totalFiles := 0

	err = filepath.WalkDir(absRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if p == absRoot {
				return walkErr
			}
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != absRoot && skipDirs[strings.ToLower(name)] {
				return filepath.SkipDir
			}
			return nil
		}
		relFS, err := filepath.Rel(absRoot, p)
		if err != nil {
			return nil
		}
		rel := filepath.ToSlash(relFS)
		if rel == "." || strings.HasPrefix(rel, "../") {
			return nil
		}
		totalFiles++
		if len(allFiles) < core.MaxFiles {
			allFiles = append(allFiles, rel)
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		size := info.Size()
		if lang := detectFileLanguage(name); lang != "" && size > 0 {
			langBytes[lang] += size
		}

		if size > maxFileReadBytes {
			return nil
		}
		lowerName := strings.ToLower(name)
		if manifestFiles[lowerName] || strings.HasPrefix(lowerName, "dockerfile.") {
			manifests = append(manifests, walkedFile{rel: rel, abs: p, size: size})
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if sourceExts[ext] && size > 0 {
			sources = append(sources, walkedFile{rel: rel, abs: p, size: size})
		}
		return nil
	})
	if err != nil {
		return core.Project{}, err
	}

	sort.Slice(manifests, func(i, j int) bool {
		di := strings.Count(manifests[i].rel, "/")
		dj := strings.Count(manifests[j].rel, "/")
		if di != dj {
			return di < dj
		}
		return manifests[i].rel < manifests[j].rel
	})

	sort.Slice(sources, func(i, j int) bool {
		ti := isTestFile(sources[i].rel)
		tj := isTestFile(sources[j].rel)
		if ti != tj {
			return !ti
		}
		di := strings.Count(sources[i].rel, "/")
		dj := strings.Count(sources[j].rel, "/")
		if di != dj {
			return di < dj
		}
		return sources[i].rel < sources[j].rel
	})
	if len(sources) > maxSourceFiles {
		sources = sources[:maxSourceFiles]
	}

	var entries []readEntry
	var combined strings.Builder
	var meta dirMeta

	for _, wf := range manifests {
		data, err := os.ReadFile(wf.abs)
		if err != nil {
			continue
		}
		text := string(data)
		entries = append(entries, readEntry{rel: wf.rel, content: text})
		combined.WriteString(text)
		combined.WriteString("\n")
		applyManifestMeta(&meta, wf.rel, text)
	}

	for _, wf := range sources {
		data, err := os.ReadFile(wf.abs)
		if err != nil {
			continue
		}
		text := string(data)
		entries = append(entries, readEntry{rel: wf.rel, content: text})
		combined.WriteString(text)
		combined.WriteString("\n")
	}

	if gitRepo := readGitOrigin(filepath.Join(absRoot, ".git", "config")); gitRepo != "" && meta.repoURL == "" {
		meta.repoURL = gitRepo
	}
	if meta.owner == "" && meta.repoURL != "" {
		meta.owner = githubOwner(meta.repoURL)
	}

	baseName := filepath.Base(absRoot)
	if baseName == "." || baseName == string(filepath.Separator) || baseName == "" {
		baseName = "projeto"
	}

	name := firstNonEmpty(meta.name, meta.readmeTitle, baseName)
	combinedStr := combined.String()
	version := firstNonEmpty(normalizeVersion(meta.version), Version(meta.readme), "v0.1.0")
	license := firstNonEmpty(meta.license, License(meta.readme))
	description := firstNonEmpty(meta.description, meta.readmeTag)
	tagline := firstNonEmpty(description, meta.readmeTag, "Projeto escaneado localmente pela Readkit")

	langs := buildLanguages(langBytes)
	primaryLang := ""
	if len(langs) > 0 {
		primaryLang = langs[0].Name
	} else {
		primaryLang = Language(combinedStr)
	}

	routes := Routes(combinedStr)
	commands := Commands(combinedStr)
	listen := Listen(combinedStr)
	stack := Stack(allFiles, combinedStr)
	envVars := EnvVars(combinedStr)
	features := Features(meta.readme)
	findings := collectFindings(entries)

	var traffic []core.TrafficEdge
	for _, r := range routes {
		traffic = append(traffic, core.TrafficEdge{From: "cliente", To: r.Path, Label: r.Method})
	}

	metrics := []core.Metric{
		{Label: "Arquivos", Value: strconv.Itoa(totalFiles), Hint: "no diretório"},
		{Label: "Linguagens", Value: strconv.Itoa(len(langs)), Hint: "detectadas"},
		{Label: "APIs", Value: strconv.Itoa(len(routes)), Hint: "rotas detectadas"},
		{Label: "Findings", Value: strconv.Itoa(len(findings)), Hint: "pontos de atenção"},
	}

	id := slugify(name)
	if id == "" {
		id = "projeto"
	}

	p := core.Project{
		ID:                 id,
		Name:               name,
		Owner:              meta.owner,
		RepoURL:            meta.repoURL,
		Homepage:           meta.homepage,
		Tagline:            tagline,
		Description:        description,
		Language:           "pt",
		PrimaryLanguage:    primaryLang,
		SecondaryLanguages: langs,
		Stack:              stack,
		Features:           features,
		License:            license,
		Version:            version,
		Status:             core.StatusStable,
		AccentPreset:       "indigo",
		Commands:           commands,
		Metrics:            metrics,
		Findings:           findings,
		APIRoutes:          routes,
		Traffic:            traffic,
		Listen:             listen,
		EnvVars:            envVars,
		SourceContext: core.SourceContext{
			Readme:   meta.readme,
			Files:    allFiles,
			Manifest: meta.manifest,
			Notes:    []string{"Escaneado localmente pela Readkit"},
		},
	}
	p.TerminalLines = dirTerminalLines(p)
	p.Normalize()
	return p, nil
}

func detectFileLanguage(name string) string {
	lower := strings.ToLower(name)
	if lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile") {
		return "Dockerfile"
	}
	if lower == "cmakelists.txt" {
		return "CMake"
	}
	return extLangs[strings.ToLower(filepath.Ext(name))]
}

func isTestFile(rel string) bool {
	lower := strings.ToLower(rel)
	return strings.Contains(lower, "_test.") ||
		strings.Contains(lower, ".test.") ||
		strings.Contains(lower, ".spec.") ||
		strings.HasPrefix(lower, "test/") ||
		strings.HasPrefix(lower, "tests/") ||
		strings.Contains(lower, "/test/") ||
		strings.Contains(lower, "/tests/")
}

func buildLanguages(langBytes map[string]int64) []core.Language {
	var total int64
	for _, b := range langBytes {
		total += b
	}
	if total == 0 {
		return nil
	}
	langs := make([]core.Language, 0, len(langBytes))
	for name, b := range langBytes {
		pct := float64(b) / float64(total) * 100
		langs = append(langs, core.Language{
			Name:    name,
			Percent: pct,
			Color:   core.LanguageHex(name, ""),
		})
	}
	sort.Slice(langs, func(i, j int) bool {
		if langs[i].Percent != langs[j].Percent {
			return langs[i].Percent > langs[j].Percent
		}
		return langs[i].Name < langs[j].Name
	})
	if len(langs) > core.MaxLanguages {
		langs = langs[:core.MaxLanguages]
	}
	return langs
}

func collectFindings(entries []readEntry) []core.Finding {
	seen := map[string]bool{}
	var out []core.Finding
	for _, e := range entries {
		for _, f := range FindingsInFile(e.rel, e.content) {
			key := f.Detail
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, f)
			if len(out) >= 24 {
				return out
			}
		}
	}
	return out
}

func applyManifestMeta(meta *dirMeta, rel, text string) {
	base := strings.ToLower(path.Base(rel))
	switch {
	case base == "readme.md" || base == "readme":
		if meta.readme == "" {
			meta.readme = text
			meta.readmeTitle, meta.readmeTag = parseReadmeMeta(text)
		}
	case base == "license" || base == "license.md" || base == "license.txt":
		if meta.license == "" {
			meta.license = License(text)
		}
	case base == "package.json":
		if meta.manifest == "" {
			meta.manifest = text
		}
		parsePackageJSONMeta(meta, text)
	case base == "go.mod":
		if meta.manifest == "" {
			meta.manifest = text
		}
		parseGoModMeta(meta, text)
	case base == "cargo.toml":
		if meta.manifest == "" {
			meta.manifest = text
		}
		parseTOMLPackageMeta(meta, text, "[package]")
	case base == "pyproject.toml":
		if meta.manifest == "" {
			meta.manifest = text
		}
		parseTOMLPackageMeta(meta, text, "[project]", "[tool.poetry]")
	case base == "pubspec.yaml":
		if meta.manifest == "" {
			meta.manifest = text
		}
		parsePubspecMeta(meta, text)
	}
}

func parsePackageJSONMeta(meta *dirMeta, text string) {
	var pkg struct {
		Name        string          `json:"name"`
		Version     string          `json:"version"`
		Description string          `json:"description"`
		Homepage    string          `json:"homepage"`
		License     json.RawMessage `json:"license"`
		Repository  json.RawMessage `json:"repository"`
	}
	if err := json.Unmarshal([]byte(text), &pkg); err != nil {
		return
	}
	if meta.name == "" && pkg.Name != "" {
		meta.name = strings.TrimSpace(pkg.Name)
	}
	if meta.version == "" && pkg.Version != "" {
		meta.version = strings.TrimSpace(pkg.Version)
	}
	if meta.description == "" && pkg.Description != "" {
		meta.description = strings.TrimSpace(pkg.Description)
	}
	if meta.homepage == "" && pkg.Homepage != "" {
		meta.homepage = strings.TrimSpace(pkg.Homepage)
	}
	if meta.license == "" && len(pkg.License) > 0 {
		var licStr string
		if json.Unmarshal(pkg.License, &licStr) == nil && licStr != "" {
			meta.license = strings.TrimSpace(licStr)
		} else {
			var licObj struct {
				Type string `json:"type"`
			}
			if json.Unmarshal(pkg.License, &licObj) == nil && licObj.Type != "" {
				meta.license = strings.TrimSpace(licObj.Type)
			}
		}
	}
	if meta.repoURL == "" && len(pkg.Repository) > 0 {
		var repoStr string
		if json.Unmarshal(pkg.Repository, &repoStr) == nil && repoStr != "" {
			meta.repoURL = normalizeRepoURL(repoStr)
		} else {
			var repoObj struct {
				URL string `json:"url"`
			}
			if json.Unmarshal(pkg.Repository, &repoObj) == nil && repoObj.URL != "" {
				meta.repoURL = normalizeRepoURL(repoObj.URL)
			}
		}
	}
}

func parseGoModMeta(meta *dirMeta, text string) {
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "module ") {
			continue
		}
		mod := strings.TrimSpace(strings.TrimPrefix(line, "module "))
		if mod == "" {
			return
		}
		parts := strings.Split(mod, "/")
		last := parts[len(parts)-1]
		if len(parts) > 1 && len(last) >= 2 && last[0] == 'v' && last[1] >= '0' && last[1] <= '9' {
			last = parts[len(parts)-2]
		}
		if meta.name == "" && last != "" {
			meta.name = last
		}
		if strings.HasPrefix(mod, "github.com/") && len(parts) >= 3 {
			if meta.repoURL == "" {
				meta.repoURL = "https://github.com/" + parts[1] + "/" + parts[2]
			}
			if meta.owner == "" {
				meta.owner = parts[1]
			}
		}
		return
	}
}

func parseTOMLPackageMeta(meta *dirMeta, text string, sections ...string) {
	inSec := false
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inSec = false
			for _, s := range sections {
				if strings.EqualFold(line, s) {
					inSec = true
					break
				}
			}
			continue
		}
		if !inSec {
			continue
		}
		kv := strings.SplitN(line, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(kv[0]))
		val := strings.Trim(strings.TrimSpace(kv[1]), "\"'")
		switch key {
		case "name":
			if meta.name == "" {
				meta.name = val
			}
		case "version":
			if meta.version == "" {
				meta.version = val
			}
		case "description":
			if meta.description == "" {
				meta.description = val
			}
		case "license":
			if meta.license == "" && !strings.HasPrefix(val, "{") {
				meta.license = val
			}
		case "homepage":
			if meta.homepage == "" {
				meta.homepage = val
			}
		case "repository":
			if meta.repoURL == "" {
				meta.repoURL = normalizeRepoURL(val)
			}
		}
	}
}

func parsePubspecMeta(meta *dirMeta, text string) {
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		raw := strings.TrimRight(sc.Text(), "\r")
		if raw == "" || strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t") || strings.HasPrefix(raw, "#") {
			continue
		}
		kv := strings.SplitN(raw, ":", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(kv[0]))
		val := strings.Trim(strings.TrimSpace(kv[1]), "\"'")
		switch key {
		case "name":
			if meta.name == "" {
				meta.name = val
			}
		case "version":
			if meta.version == "" {
				meta.version = val
			}
		case "description":
			if meta.description == "" {
				meta.description = val
			}
		case "homepage":
			if meta.homepage == "" {
				meta.homepage = val
			}
		case "repository":
			if meta.repoURL == "" {
				meta.repoURL = normalizeRepoURL(val)
			}
		}
	}
}

func parseReadmeMeta(readme string) (string, string) {
	var title, tagline string
	inCode := false
	for _, raw := range strings.Split(readme, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode || line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if title == "" {
				t := strings.TrimSpace(strings.TrimLeft(line, "#"))
				t = mdLinkRe.ReplaceAllString(t, "$1")
				t = strings.NewReplacer("**", "", "__", "", "`", "").Replace(t)
				if t != "" && len([]rune(t)) <= 80 {
					title = t
				}
			}
			continue
		}
		if tagline != "" {
			continue
		}
		if strings.HasPrefix(line, "<") || strings.HasPrefix(line, "[") ||
			strings.HasPrefix(line, "!") || strings.HasPrefix(line, "|") ||
			strings.HasPrefix(line, ">") || strings.HasPrefix(line, "-") {
			continue
		}
		cleaned := strings.Trim(line, "*_~` ")
		if len([]rune(cleaned)) >= 20 && len([]rune(cleaned)) <= 180 && !strings.Contains(cleaned, "http") {
			tagline = cleaned
		}
	}
	return title, tagline
}

func readGitOrigin(cfgPath string) string {
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return ""
	}
	inOrigin := false
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inOrigin = strings.EqualFold(line, `[remote "origin"]`)
			continue
		}
		if inOrigin && strings.HasPrefix(strings.ToLower(line), "url") {
			kv := strings.SplitN(line, "=", 2)
			if len(kv) == 2 {
				return normalizeRepoURL(kv[1])
			}
		}
	}
	return ""
}

func normalizeRepoURL(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "git+")
	s = strings.TrimSuffix(s, ".git")
	s = strings.TrimSuffix(s, "/")
	if strings.HasPrefix(s, "git@github.com:") {
		s = "https://github.com/" + strings.TrimPrefix(s, "git@github.com:")
	} else if strings.HasPrefix(s, "ssh://git@github.com/") {
		s = "https://github.com/" + strings.TrimPrefix(s, "ssh://git@github.com/")
	}
	return s
}

func githubOwner(repoURL string) string {
	for _, prefix := range []string{"https://github.com/", "http://github.com/"} {
		if strings.HasPrefix(repoURL, prefix) {
			parts := strings.Split(strings.TrimPrefix(repoURL, prefix), "/")
			if len(parts) >= 2 && parts[0] != "" {
				return parts[0]
			}
		}
	}
	return ""
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	v = strings.SplitN(v, "+", 2)[0]
	if !strings.HasPrefix(v, "v") && v[0] >= '0' && v[0] <= '9' {
		v = "v" + v
	}
	return v
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func slugify(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' || r == '_' || r == '/' {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func dirTerminalLines(p core.Project) []core.TerminalLine {
	if p.RepoURL != "" {
		return []core.TerminalLine{
			{Text: fmt.Sprintf("%s · %s", p.Name, firstNonEmpty(p.Owner, "local")), Type: "muted"},
			{Text: "GI", Type: "accent"},
			{Text: "$ git clone " + p.RepoURL, Type: "command"},
			{Text: fmt.Sprintf("added %s %s", p.Name, p.Version), Type: "muted"},
			{Text: "$ cd " + p.ID, Type: "info"},
			{Text: "resolving deps", Type: "spinner"},
		}
	}
	cmd := p.Name + " --help"
	if len(p.Commands) > 0 && p.Commands[0].Command != "" {
		cmd = p.Commands[0].Command
	}
	lines := []core.TerminalLine{
		{Text: fmt.Sprintf("%s · %s", p.Name, firstNonEmpty(p.PrimaryLanguage, "local")), Type: "muted"},
		{Text: "$ cd " + p.ID, Type: "info"},
		{Text: "$ " + cmd, Type: "command"},
	}
	if len(p.Commands) > 1 && p.Commands[1].Command != "" {
		lines = append(lines, core.TerminalLine{Text: "$ " + p.Commands[1].Command, Type: "command"})
	}
	lines = append(lines, core.TerminalLine{Text: fmt.Sprintf("ready %s %s", p.Name, p.Version), Type: "muted"})
	return lines
}
