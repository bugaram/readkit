package core

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Node struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Dir      bool   `json:"dir"`
	Children []Node `json:"children,omitempty"`
}

func StructureNodes(p Project) []Node {
	root := []Node{}
	for _, raw := range p.SourceContext.Files {
		f := strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
		f = strings.TrimPrefix(f, "./")
		if f == "" || strings.HasPrefix(f, "../") {
			continue
		}
		isDir := strings.HasSuffix(f, "/")
		f = strings.Trim(f, "/")
		if f == "" {
			continue
		}
		parts := strings.Split(f, "/")
		cursor := &root
		acc := []string{}
		for i, part := range parts {
			acc = append(acc, part)
			last := i == len(parts)-1
			dir := !last || isDir
			idx := -1
			for j := range *cursor {
				if (*cursor)[j].Name == part && (*cursor)[j].Dir == dir {
					idx = j
					break
				}
			}
			if idx < 0 {
				*cursor = append(*cursor, Node{Name: part, Path: strings.Join(acc, "/"), Dir: dir})
				idx = len(*cursor) - 1
			}
			if dir {
				cursor = &(*cursor)[idx].Children
			}
		}
	}
	sortNodes(root)
	return root
}

func sortNodes(nodes []Node) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Dir != nodes[j].Dir {
			return nodes[i].Dir
		}
		return strings.ToLower(nodes[i].Name) < strings.ToLower(nodes[j].Name)
	})
	for i := range nodes {
		sortNodes(nodes[i].Children)
	}
}

func StructureTree(p Project) string {
	nodes := StructureNodes(p)
	if len(nodes) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(p.Title() + "/\n")
	writeTree(&b, nodes, "")
	return strings.TrimRight(b.String(), "\n")
}

func writeTree(b *strings.Builder, nodes []Node, prefix string) {
	for i, n := range nodes {
		last := i == len(nodes)-1
		branch, pad := "├── ", "│   "
		if last {
			branch, pad = "└── ", "    "
		}
		name := n.Name
		if n.Dir {
			name += "/"
		}
		b.WriteString(prefix + branch + name + "\n")
		if len(n.Children) > 0 {
			writeTree(b, n.Children, prefix+pad)
		}
	}
}

func StructureFolders(p Project) string {
	nodes := StructureNodes(p)
	if len(nodes) == 0 {
		return ""
	}
	one := "arquivo"
	many := "arquivos"
	var b strings.Builder
	b.WriteString(p.Title() + "/\n")
	writeFolders(&b, nodes, "", one, many)
	return strings.TrimRight(b.String(), "\n")
}

func writeFolders(b *strings.Builder, nodes []Node, prefix, one, many string) {
	dirs := []Node{}
	for _, n := range nodes {
		if n.Dir {
			dirs = append(dirs, n)
		}
	}
	for i, n := range dirs {
		last := i == len(dirs)-1
		branch, pad := "├── ", "│   "
		if last {
			branch, pad = "└── ", "    "
		}
		fmt.Fprintf(b, "%s%s%s/  (%s)\n", prefix, branch, n.Name, plural(countFiles(n.Children), one, many))
		writeFolders(b, n.Children, prefix+pad, one, many)
	}
}

func countFiles(nodes []Node) int {
	n := 0
	for _, c := range nodes {
		if c.Dir {
			n += countFiles(c.Children)
		} else {
			n++
		}
	}
	return n
}

func StructureFiles(p Project) string {
	nodes := StructureNodes(p)
	if len(nodes) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(p.Title() + "/\n")
	writeFiles(&b, nodes, 1)
	return strings.TrimRight(b.String(), "\n")
}

func writeFiles(b *strings.Builder, nodes []Node, depth int) {
	pad := strings.Repeat("  ", depth)
	for _, n := range nodes {
		if n.Dir {
			b.WriteString(pad + n.Name + "/\n")
			writeFiles(b, n.Children, depth+1)
			continue
		}
		b.WriteString(pad + n.Name + "\n")
	}
}

func StructureMindmap(p Project) string {
	nodes := StructureNodes(p)
	var b strings.Builder
	b.WriteString("mindmap\n")
	fmt.Fprintf(&b, "  root((%s))\n", mSafe(p.Title()))
	writeMindmap(&b, nodes, 2)
	if len(nodes) == 0 {
		fmt.Fprintf(&b, "    %s\n", mSafe(tr(IsEnglish(p), "no sources", "sem fontes")))
	}
	return strings.TrimRight(b.String(), "\n")
}

func writeMindmap(b *strings.Builder, nodes []Node, depth int) {
	pad := strings.Repeat("  ", depth)
	for _, n := range nodes {
		name := n.Name
		if n.Dir {
			name += "/"
		}
		fmt.Fprintf(b, "%s%s\n", pad, mSafe(name))
		if len(n.Children) > 0 {
			writeMindmap(b, n.Children, depth+1)
		}
	}
}

func StructureJSON(p Project) ([]byte, error) {
	payload := struct {
		Name string `json:"name"`
		Root []Node `json:"root"`
	}{p.Title(), StructureNodes(p)}
	return json.MarshalIndent(payload, "", "  ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
