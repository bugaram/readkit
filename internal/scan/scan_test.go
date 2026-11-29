package scan_test

import (
	"testing"

	"readkit/internal/scan"
)

func TestRoutes(t *testing.T) {
	src := `app.get("/api/health", handler)
router.POST('/users/:id', create)
@delete("/api/users/{id}")
GET /metrics
`
	routes := scan.Routes(src)
	if len(routes) != 4 {
		t.Fatalf("esperadas 4 rotas, got %d: %+v", len(routes), routes)
	}
	want := []struct{ method, path, group string }{
		{"GET", "/api/health", "health"},
		{"POST", "/users/:id", "users"},
		{"DELETE", "/api/users/{id}", "users"},
		{"GET", "/metrics", "metrics"},
	}
	for i, w := range want {
		if routes[i].Method != w.method || routes[i].Path != w.path || routes[i].Group != w.group {
			t.Errorf("rota %d: got %+v, want %+v", i, routes[i], w)
		}
	}
}

func TestListenAndCommands(t *testing.T) {
	src := `PORT=8080
host: "0.0.0.0"
npm install ordena
cargo run --release
`
	listen := scan.Listen(src)
	if listen.Port != "8080" || listen.Host != "0.0.0.0" || listen.Protocol != "http" {
		t.Errorf("listen: %+v", listen)
	}
	cmds := scan.Commands(src)
	if len(cmds) != 2 {
		t.Fatalf("esperados 2 comandos, got %+v", cmds)
	}
	if cmds[0].Command != "npm install ordena" || cmds[0].Label != "Instalar" {
		t.Errorf("comando 0: %+v", cmds[0])
	}
	if cmds[1].Command != "cargo run --release" || cmds[1].Label != "Executar" {
		t.Errorf("comando 1: %+v", cmds[1])
	}
}

func TestFindings(t *testing.T) {
	findings := scan.Findings("// TODO: cache\n// FIXME: retry\n")
	if len(findings) != 2 {
		t.Fatalf("esperados 2 findings, got %+v", findings)
	}
	if findings[0].Title != "cache" || findings[0].Severity != "low" {
		t.Errorf("finding 0: %+v", findings[0])
	}
}

func TestLanguageAndStack(t *testing.T) {
	if got := scan.Language("Cargo.toml\nfn main() {}"); got != "Rust" {
		t.Errorf("language: %q", got)
	}
	if got := scan.Language("go.mod\npackage main"); got != "Go" {
		t.Errorf("language: %q", got)
	}
	stack := scan.Stack([]string{"go.mod", "Dockerfile"}, "")
	if len(stack) < 2 || stack[0] != "rust" && stack[0] != "go" {
		t.Errorf("stack: %+v", stack)
	}
}
