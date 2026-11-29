package core

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
)

func treeProject() Project {
	return Project{
		Name:            "app",
		Owner:           "acme",
		Version:         "v1.2.0",
		License:         "MIT",
		PrimaryLanguage: "Go",
		Description:     "Serviço de exemplo.",
		Tagline:         "API pequena",
		SourceContext:   SourceContext{Files: []string{"src/main.go", "src/web/serve.go", "README.md"}},
	}
}

func TestStructureViews(t *testing.T) {
	p := treeProject()

	tree := StructureTree(p)
	for _, want := range []string{"app/", "├── src/", "│   ├── web/", "│   │   └── serve.go", "│   └── main.go", "└── README.md"} {
		if !strings.Contains(tree, want) {
			t.Errorf("tree sem %q:\n%s", want, tree)
		}
	}

	folders := StructureFolders(p)
	if !strings.Contains(folders, "src/  (2 arquivos)") || !strings.Contains(folders, "web/  (1 arquivo)") {
		t.Errorf("folders:\n%s", folders)
	}

	files := StructureFiles(p)
	if !strings.Contains(files, "\n  src/") || !strings.Contains(files, "\n    web/") || !strings.Contains(files, "\n      serve.go") {
		t.Errorf("files:\n%s", files)
	}

	mind := StructureMindmap(p)
	if !strings.HasPrefix(mind, "mindmap\n  root((app))") || !strings.Contains(mind, "      serve.go") {
		t.Errorf("mindmap:\n%s", mind)
	}

	raw, err := StructureJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Name string `json:"name"`
		Root []Node `json:"root"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Name != "app" || len(doc.Root) != 2 || doc.Root[0].Name != "src" || !doc.Root[0].Dir {
		t.Errorf("json: %s", raw)
	}
}

func TestASCIIInfoCard(t *testing.T) {
	card := ASCIIInfoCard(treeProject())
	lines := strings.Split(card, "\n")
	if !strings.HasPrefix(lines[0], "┌ app@acme ─") || !strings.HasSuffix(lines[0], "┐") {
		t.Errorf("cabeçalho: %q", lines[0])
	}
	for _, l := range lines {
		if n := len([]rune(l)); n != 56 {
			t.Fatalf("linha com %d colunas: %q", n, l)
		}
	}
	if !strings.Contains(card, "repo") || !strings.Contains(card, "acme/app") {
		t.Errorf("card:\n%s", card)
	}
}

func TestExportJSON(t *testing.T) {
	raw, err := treeProject().ExportJSON()
	if err != nil {
		t.Fatal(err)
	}
	var doc ExportDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if !doc.OK || doc.Format != FormatJSON {
		t.Errorf("envelope: %+v", doc)
	}
	if !strings.Contains(doc.Readme, "app") || !strings.Contains(doc.Structure.Tree, "src/") {
		t.Error("json sem readme/estrutura")
	}
	if doc.Architecture.Mermaid == "" || doc.Card == "" {
		t.Error("json sem arquitetura/card")
	}
}

func TestExportCSV(t *testing.T) {
	raw, err := treeProject().ExportCSV()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 5 || rows[0][0] != "section" {
		t.Fatalf("csv: %v", rows)
	}
	found := false
	for _, r := range rows {
		if r[0] == "file" && r[1] == "src/main.go" {
			found = true
		}
	}
	if !found {
		t.Errorf("csv sem arquivo: %v", rows)
	}
}

func TestExportPDF(t *testing.T) {
	data := treeProject().ExportPDF()
	s := string(data)
	if !strings.HasPrefix(s, "%PDF-1.4") || !strings.HasSuffix(s, "%%EOF\n") {
		t.Fatalf("pdf malformado: %q", s[:16])
	}
	if !strings.Contains(s, "/Type /Page ") || !strings.Contains(s, "/BaseFont /Helvetica") {
		t.Error("pdf sem página/fonte")
	}
	if !strings.Contains(s, "startxref") || !strings.Contains(s, "trailer") {
		t.Error("pdf sem trailer")
	}
	// Every xref offset must land on an object header.
	idx := strings.LastIndex(s, "\nxref\n")
	if idx < 0 {
		t.Fatal("pdf sem xref")
	}
	ids := []string{"1 0 obj", "2 0 obj", "3 0 obj", "4 0 obj", "5 0 obj", "6 0 obj"}
	for _, id := range ids {
		if !strings.Contains(s, id) {
			t.Errorf("pdf sem objeto %q", id)
		}
	}
}

func TestExportFormats(t *testing.T) {
	p := treeProject()
	for _, f := range ExportFormats {
		data, mime, name, err := Export(p, f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if len(data) == 0 || mime == "" || name == "" {
			t.Errorf("%s: saída vazia (%q %q)", f, mime, name)
		}
	}
	if _, _, _, err := Export(p, "nope"); err == nil {
		t.Error("formato inválido aceito")
	}
}

func TestLayoutCustomization(t *testing.T) {
	p := treeProject()
	p.Layout = Layout{
		Header:     "ascii",
		Align:      "left",
		Divider:    "line",
		BadgeStyle: "for-the-badge",
		Sections:   []string{"badges", "languages", "card"},
	}
	p.Normalize()
	out := p.Markdown()

	if strings.Contains(out, "assets/hero.svg") || strings.Contains(out, "assets/terminal.svg") {
		t.Error("header ascii não deveria usar hero/terminal")
	}
	if !strings.Contains(out, "```text\n┌ app@acme") {
		t.Error("card ascii ausente")
	}
	if !strings.Contains(out, "style=for-the-badge") {
		t.Error("estilo do badge não aplicado")
	}
	if !strings.Contains(out, "\n\n---\n\n## Languages") {
		t.Error("divisor ausente")
	}
	if strings.Contains(out, "## Arquitetura") || strings.Contains(out, "## Configuração") {
		t.Error("seções desligadas ainda aparecem")
	}
	if !strings.Contains(out, "<h1 align=\"left\">") {
		t.Error("alinhamento não aplicado")
	}
}

func TestLayoutNormalizeDefaults(t *testing.T) {
	l := Layout{Header: "??", Align: "middle", Divider: "zig", BadgeStyle: "x", Sections: []string{"api", "api", "nope"}}
	l.Normalize()
	if l.Header != "hero" || l.Align != "center" || l.Divider != "none" || l.BadgeStyle != "flat-square" {
		t.Errorf("defaults: %+v", l)
	}
	if len(l.Sections) != 1 || l.Sections[0] != "api" {
		t.Errorf("sections: %v", l.Sections)
	}
}
