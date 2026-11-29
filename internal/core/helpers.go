package core

import "strings"

func XMLSafe(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&apos;")
	return r.Replace(s)
}

func VisibleLanguages(p Project) []Language {
	return p.languages()
}

func IsEnglish(p Project) bool {
	lang := strings.ToLower(strings.TrimSpace(p.Language))
	switch lang {
	case "pt", "pt-br", "pt-pt", "portugues", "português":
		return false
	default:
		return true
	}
}
