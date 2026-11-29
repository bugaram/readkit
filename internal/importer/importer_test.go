package importer_test

import (
	"testing"

	"readkit/internal/importer"
)

func TestFromTextOrdena(t *testing.T) {
	text := `ordena
Rust: ferramenta de ordenação
npm install ordena
cargo run --release
TODO: cache
`
	p := importer.FromText(text)
	if p.Name != "ordena" {
		t.Errorf("nome: %q", p.Name)
	}
	if p.PrimaryLanguage != "Rust" {
		t.Errorf("linguagem: %q", p.PrimaryLanguage)
	}
	if len(p.Commands) != 2 || p.Commands[0].Command != "npm install ordena" || p.Commands[1].Command != "cargo run --release" {
		t.Errorf("comandos: %+v", p.Commands)
	}
	found := false
	for _, m := range p.Metrics {
		if m.Label == "APIs" {
			found = true
		}
	}
	if !found {
		t.Errorf("métrica APIs ausente: %+v", p.Metrics)
	}
	if len(p.Findings) != 1 || p.Findings[0].Title != "cache" {
		t.Errorf("findings: %+v", p.Findings)
	}
}

func TestParseRepo(t *testing.T) {
	cases := map[string]bool{
		"fraudar/resong":                    true,
		"https://github.com/fraudar/resong": true,
		"git@github.com:fraudar/resong.git": true,
		"resong":                            false,
	}
	for input, wantOK := range cases {
		_, _, err := importer.ParseRepo(input)
		if (err == nil) != wantOK {
			t.Errorf("%q: err=%v", input, err)
		}
	}
}
