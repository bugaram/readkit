package core

import (
	"fmt"
	"sort"
	"strings"
)

type ArchitectureDoc struct {
	Mermaid string   `json:"mermaid"`
	Nodes   []string `json:"nodes"`
	Edges   []string `json:"edges"`
	Groups  []string `json:"groups"`
}

func Architecture(p Project) ArchitectureDoc {
	en := IsEnglish(p)
	seen := map[string]bool{}
	var groups []string
	for _, r := range p.APIRoutes {
		g := or(r.Group, "api")
		if !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	if len(groups) == 0 {
		groups = []string{"api"}
	}
	sort.Strings(groups)

	nodes := []string{
		tr(en, "client[Client/AI]", "client[Cliente/IA]"),
		"api[API HTTP]",
		"core[Core]",
	}
	edges := []string{"client -->|HTTP/JSON| api", "api --> core"}

	for _, g := range groups {
		id := "g_" + mID(g)
		nodes = append(nodes, fmt.Sprintf("%s[%s]", id, mSafe(g)))
		edges = append(edges, fmt.Sprintf("api --> %s", id))
	}

	if len(p.SourceContext.Files) > 0 || p.SourceContext.Readme != "" {
		nodes = append(nodes, tr(en, "src[Sources]", "src[Fontes]"))
		edges = append(edges, "src --> core")
	}
	if p.RepoURL != "" {
		nodes = append(nodes, "gh[GitHub]")
		edges = append(edges, "core --> gh")
	}
	if p.Listen.Host != "" || p.Listen.Port != "" {
		nodes = append(nodes, tr(en, "net[Network]", "net[Rede]"))
		edges = append(edges, "core --> net")
	}
	nodes = append(nodes, tr(en, "docs[README/API/Network]", "docs[README/API/Rede]"))
	edges = append(edges, "core --> docs")

	var b strings.Builder
	b.WriteString("flowchart LR\n")
	for _, n := range nodes {
		fmt.Fprintf(&b, "  %s\n", n)
	}
	for _, e := range edges {
		fmt.Fprintf(&b, "  %s\n", e)
	}
	return ArchitectureDoc{
		Mermaid: strings.TrimRight(b.String(), "\n"),
		Nodes:   nodes,
		Edges:   edges,
		Groups:  groups,
	}
}
