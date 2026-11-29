package core

import "testing"

func TestNormalizeProject(t *testing.T) {
	p := Project{
		Name:  "  my-app  ",
		Stack: []string{"go", "Go", " go ", ""},
		APIRoutes: []APIRoute{
			{Method: "get", Path: "api/health/", Summary: " Health "},
		},
		Listen: ListenInfo{Host: " 0.0.0.0 ", Port: "8080", Protocol: "HTTP"},
	}
	p.Normalize()
	if p.Name != "my-app" {
		t.Fatalf("name: %q", p.Name)
	}
	if len(p.Stack) != 1 || p.Stack[0] != "go" {
		t.Fatalf("stack: %#v", p.Stack)
	}
	if p.APIRoutes[0].Method != "GET" || p.APIRoutes[0].Path != "/api/health" {
		t.Fatalf("route: %#v", p.APIRoutes[0])
	}
	if p.Listen.Protocol != "http" {
		t.Fatalf("protocol: %q", p.Listen.Protocol)
	}
}

func TestValidateProject(t *testing.T) {
	valid := Project{Name: "app", APIRoutes: []APIRoute{{Method: "GET", Path: "/health"}}}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}

	cases := []Project{
		{},
		{Name: "app", APIRoutes: []APIRoute{{Method: "FOO", Path: "/x"}}},
		{Name: "app", APIRoutes: []APIRoute{{Method: "GET", Path: "x"}}},
		{Name: "app", Listen: ListenInfo{Port: "abc"}},
		{Name: "app", Listen: ListenInfo{Protocol: "ftp"}},
	}
	for i, p := range cases {
		if err := p.Validate(); err == nil {
			t.Fatalf("case %d: expected error", i)
		}
	}
}
