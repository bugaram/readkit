package core

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	FormatMarkdown = "markdown"
	FormatJSON     = "json"
	FormatCSV      = "csv"
	FormatPDF      = "pdf"
	FormatAudit    = "audit"
	FormatTree     = "tree"
	FormatFolders  = "folders"
	FormatFiles    = "files"
	FormatMindmap  = "mindmap"
	FormatCard     = "card"
)

var ExportFormats = []string{
	FormatMarkdown, FormatJSON, FormatCSV, FormatPDF, FormatAudit,
	FormatTree, FormatFolders, FormatFiles, FormatMindmap, FormatCard,
}

type StructureDoc struct {
	Tree    string `json:"tree"`
	Folders string `json:"folders"`
	Files   string `json:"files"`
	Mindmap string `json:"mindmap"`
	Nodes   []Node `json:"nodes"`
}

type ExportDoc struct {
	OK           bool            `json:"ok"`
	Format       string          `json:"format"`
	Project      Project         `json:"project"`
	Summary      string          `json:"summary"`
	Readme       string          `json:"readme"`
	Badges       string          `json:"badges"`
	Card         string          `json:"card"`
	Audit        AuditReport     `json:"audit"`
	Architecture ArchitectureDoc `json:"architecture"`
	Structure    StructureDoc    `json:"structure"`
}

func (p Project) Structure() StructureDoc {
	return StructureDoc{
		Tree:    StructureTree(p),
		Folders: StructureFolders(p),
		Files:   StructureFiles(p),
		Mindmap: StructureMindmap(p),
		Nodes:   StructureNodes(p),
	}
}

func (p Project) ExportJSON() ([]byte, error) {
	doc := ExportDoc{
		OK:           true,
		Format:       FormatJSON,
		Project:      p,
		Summary:      p.Summary(),
		Readme:       p.Markdown(),
		Badges:       p.BadgesHTML(),
		Card:         ASCIIInfoCard(p),
		Audit:        Audit(p),
		Architecture: Architecture(p),
		Structure:    p.Structure(),
	}
	return json.MarshalIndent(doc, "", "  ")
}

func (p Project) ExportCSV() ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"section", "key", "value", "detail"}); err != nil {
		return nil, err
	}

	rows := [][4]string{
		{"project", "name", p.Name, p.Tagline},
		{"project", "owner", p.Owner, p.RepoURL},
		{"project", "version", p.Version, string(p.Status)},
		{"project", "license", p.License, ""},
		{"project", "language", p.PrimaryLanguage, ""},
	}
	if addr := p.listenAddr(); addr != "" {
		rows = append(rows, [4]string{"project", "listen", addr, p.Listen.Protocol})
	}
	for _, l := range p.languages() {
		rows = append(rows, [4]string{"language", l.Name, fmt.Sprintf("%.1f", l.Percent), l.Color})
	}
	for _, s := range p.Stack {
		rows = append(rows, [4]string{"stack", StackName(s), "", ""})
	}
	for _, t := range p.Topics {
		rows = append(rows, [4]string{"topic", t, "", ""})
	}
	for _, feat := range p.Features {
		rows = append(rows, [4]string{"feature", feat, "", ""})
	}
	for _, c := range p.Commands {
		rows = append(rows, [4]string{"command", c.Label, c.Command, ""})
	}
	for _, e := range p.EnvVars {
		rows = append(rows, [4]string{"env", e.Name, e.Default, e.Description})
	}
	for _, m := range p.Metrics {
		rows = append(rows, [4]string{"metric", m.Label, m.Value, m.Hint})
	}
	for _, f := range p.Findings {
		rows = append(rows, [4]string{"finding", string(f.Severity), f.Title, f.Detail})
	}
	for _, r := range p.APIRoutes {
		rows = append(rows, [4]string{"route", r.Method, r.Path, strings.TrimSpace(r.Summary + " " + r.Group)})
	}
	for _, f := range p.SourceContext.Files {
		rows = append(rows, [4]string{"file", f, "", ""})
	}
	for _, e := range p.Traffic {
		rows = append(rows, [4]string{"traffic", e.From, e.To, e.Label})
	}
	audit := Audit(p)
	rows = append(rows, [4]string{"audit", "score", fmt.Sprintf("%d", audit.Score), audit.Grade})
	for _, c := range audit.Checks {
		rows = append(rows, [4]string{"audit", c.ID, c.Level, c.Title})
	}

	for _, r := range rows {
		if err := w.Write(r[:]); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func Export(p Project, format string) (data []byte, mime string, filename string, err error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = FormatMarkdown
	}
	base := p.Slug()
	emptyTree := tr(IsEnglish(p), "no source files in sourceContext", "sem fontes no sourceContext")
	switch format {
	case FormatMarkdown:
		return []byte(p.Markdown()), "text/markdown; charset=utf-8", base + ".md", nil
	case FormatJSON:
		b, err := p.ExportJSON()
		return b, "application/json; charset=utf-8", base + ".json", err
	case FormatCSV:
		b, err := p.ExportCSV()
		return b, "text/csv; charset=utf-8", base + ".csv", err
	case FormatPDF:
		return p.ExportPDF(), "application/pdf", base + ".pdf", nil
	case FormatAudit:
		b, err := json.MarshalIndent(Audit(p), "", "  ")
		return b, "application/json; charset=utf-8", base + "-audit.json", err
	case FormatTree:
		return textOut(or(StructureTree(p), emptyTree)), "text/plain; charset=utf-8", base + "-tree.txt", nil
	case FormatFolders:
		return textOut(or(StructureFolders(p), emptyTree)), "text/plain; charset=utf-8", base + "-folders.txt", nil
	case FormatFiles:
		return textOut(or(StructureFiles(p), emptyTree)), "text/plain; charset=utf-8", base + "-files.txt", nil
	case FormatMindmap:
		return textOut(StructureMindmap(p)), "text/plain; charset=utf-8", base + "-mindmap.mmd", nil
	case FormatCard:
		return textOut(ASCIIInfoCard(p)), "text/plain; charset=utf-8", base + "-card.txt", nil
	}
	return nil, "", "", fmt.Errorf("unknown format: %s (use %s)", format, strings.Join(ExportFormats, ", "))
}

func textOut(s string) []byte { return []byte(strings.TrimRight(s, "\n") + "\n") }
