package mcp

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"readkit/internal/core"
	"readkit/internal/importer"
	"readkit/internal/scan"
	"readkit/internal/web"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

var tools = []tool{
	{
		Name:        "generate_readme",
		Description: "Gera README GitHub-ready, badges, diagramas Mermaid, terminal e os 15 cards SVG.",
		InputSchema: obj(map[string]any{"project": obj(map[string]any{"type": "object", "description": "Objeto Project"})}),
	},
	{
		Name:        "import_github",
		Description: "Importa metadados, linguagens, rotas, porta e arquivos de um repositório GitHub.",
		InputSchema: obj(map[string]any{"url": map[string]any{"type": "string", "description": "owner/repo ou URL"}}),
	},
	{
		Name:        "import_text",
		Description: "Converte texto, manifesto ou README colado em um Project estruturado.",
		InputSchema: obj(map[string]any{"text": map[string]any{"type": "string", "description": "Conteúdo"}}),
	},
	{
		Name:        "architecture",
		Description: "Gera o diagrama Mermaid de arquitetura do projeto.",
		InputSchema: obj(map[string]any{"project": map[string]any{"type": "object"}}),
	},
	{
		Name:        "export",
		Description: "Exporta o projeto em markdown, json, csv, pdf, audit, tree, folders, files, mindmap ou card.",
		InputSchema: obj(map[string]any{
			"project": obj(map[string]any{"type": "object"}),
			"format":  map[string]any{"type": "string", "description": "Formato de exportação"},
		}),
	},
	{
		Name:        "list_formats",
		Description: "Lista os formatos de exportação disponíveis.",
		InputSchema: obj(map[string]any{}),
	},
	{
		Name:        "validate",
		Description: "Valida um Project e devolve os campos obrigatórios ausentes.",
		InputSchema: obj(map[string]any{"project": map[string]any{"type": "object"}}),
	},
	{
		Name:        "audit",
		Description: "Avalia a prontidão da documentação e devolve score, grade e checks.",
		InputSchema: obj(map[string]any{"project": map[string]any{"type": "object"}}),
	},
	{
		Name:        "preview",
		Description: "Gera README e assets de uma amostra local: readkit, resong ou loopgamer.",
		InputSchema: obj(map[string]any{"name": map[string]any{"type": "string", "description": "readkit, resong ou loopgamer"}}),
	},
	{
		Name:        "assets",
		Description: "Gera os 15 cards SVG para um Project; filtra por nomes quando informado.",
		InputSchema: obj(map[string]any{
			"project": obj(map[string]any{"type": "object"}),
			"names":   arr(map[string]any{"type": "string"}),
		}),
	},
	{
		Name:        "themes",
		Description: "Lista 15 presets, tokens dark/light e opções de fontes, padrões, bordas, densidade e layout.",
		InputSchema: obj(map[string]any{}),
	},
	{
		Name:        "presets",
		Description: "Lista os nomes e cores dos presets de tema.",
		InputSchema: obj(map[string]any{}),
	},
	{
		Name:        "scan",
		Description: "Varre um diretório local e devolve um Project com rotas, portas, comandos e arquivos.",
		InputSchema: obj(map[string]any{"path": map[string]any{"type": "string", "description": "Diretório local"}}),
	},
}

func ToolNames() []string {
	out := make([]string, 0, len(tools))
	for _, t := range tools {
		out = append(out, t.Name)
	}
	return out
}

func obj(fields map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": fields, "required": keys(fields)}
}

func arr(item any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func Handle(body []byte) []byte {
	var req request
	if err := json.Unmarshal(body, &req); err != nil {
		return encode(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "JSON inválido"}})
	}
	if req.JSONRPC != "2.0" {
		return encode(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32600, Message: "jsonrpc deve ser 2.0"}})
	}
	if strings.HasPrefix(req.Method, "notifications/") {
		return nil
	}

	res := response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		res.Result = map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "readkit", "version": core.Version},
			"instructions":    "Use generate_readme, export, scan e themes para documentação determinística.",
		}
	case "ping":
		res.Result = map[string]any{}
	case "tools/list":
		res.Result = map[string]any{"tools": tools}
	case "tools/call":
		result, err := call(req.Params)
		if err != nil {
			res.Result = map[string]any{"content": []any{map[string]any{"type": "text", "text": err.Error()}}, "isError": true}
		} else {
			res.Result = map[string]any{"content": []any{map[string]any{"type": "text", "text": result}}, "isError": false}
		}
	default:
		res.Error = &rpcError{Code: -32601, Message: "método não encontrado: " + req.Method}
	}
	return encode(res)
}

func encode(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

type callParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func params(raw json.RawMessage) callParams {
	var p callParams
	_ = json.Unmarshal(raw, &p)
	if p.Arguments == nil {
		p.Arguments = map[string]any{}
	}
	return p
}

func projectArg(args map[string]any) (core.Project, error) {
	raw, ok := args["project"]
	if !ok {
		return core.Project{}, fmt.Errorf("argumento 'project' é obrigatório")
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return core.Project{}, err
	}
	var p core.Project
	if err := json.Unmarshal(data, &p); err != nil {
		return core.Project{}, err
	}
	p.Normalize()
	return p, nil
}

func textArg(args map[string]any, key string) (string, error) {
	v, ok := args[key]
	if !ok {
		return "", fmt.Errorf("argumento '%s' é obrigatório", key)
	}
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("argumento '%s' deve ser texto", key)
	}
	return s, nil
}

func optionalText(args map[string]any, key, fallback string) string {
	if v, ok := args[key].(string); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func stringList(args map[string]any, key string) []string {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func call(raw json.RawMessage) (string, error) {
	p := params(raw)
	switch p.Name {
	case "generate_readme":
		project, err := projectArg(p.Arguments)
		if err != nil {
			return "", err
		}
		if err := project.Validate(); err != nil {
			return "", err
		}
		return jsonText(map[string]any{
			"readme":       project.Markdown(),
			"badges":       project.BadgesHTML(),
			"architecture": core.Architecture(project),
			"terminal":     project.TerminalSVG(),
			"card":         core.ASCIIInfoCard(project),
			"structure":    project.Structure(),
			"assets":       web.Assets(project),
		})
	case "import_github":
		url, err := textArg(p.Arguments, "url")
		if err != nil {
			return "", err
		}
		project, err := importer.FromGitHub(url)
		if err != nil {
			return "", err
		}
		project.Normalize()
		return jsonText(project)
	case "import_text":
		text, err := textArg(p.Arguments, "text")
		if err != nil {
			return "", err
		}
		project := importer.FromText(text)
		project.Normalize()
		return jsonText(project)
	case "architecture":
		project, err := projectArg(p.Arguments)
		if err != nil {
			return "", err
		}
		if err := project.Validate(); err != nil {
			return "", err
		}
		return jsonText(core.Architecture(project))
	case "export":
		project, err := projectArg(p.Arguments)
		if err != nil {
			return "", err
		}
		format := optionalText(p.Arguments, "format", core.FormatMarkdown)
		data, mime, filename, err := core.Export(project, format)
		if err != nil {
			return "", err
		}
		return jsonText(map[string]any{
			"format":   format,
			"mime":     mime,
			"filename": filename,
			"size":     len(data),
			"base64":   base64.StdEncoding.EncodeToString(data),
		})
	case "list_formats":
		return jsonText(map[string]any{"formats": core.ExportFormats})
	case "validate":
		project, err := projectArg(p.Arguments)
		if err != nil {
			return "", err
		}
		err = project.Validate()
		return jsonText(map[string]any{"valid": err == nil, "error": errorText(err)})
	case "audit":
		project, err := projectArg(p.Arguments)
		if err != nil {
			return "", err
		}
		return jsonText(core.Audit(project))
	case "preview":
		name := optionalText(p.Arguments, "name", "readkit")
		project, ok := core.Samples()[strings.ToLower(name)]
		if !ok {
			return "", fmt.Errorf("amostra desconhecida: %s", name)
		}
		return jsonText(map[string]any{
			"name": project.Name, "readme": project.Markdown(),
			"project": project, "assets": web.Assets(project),
		})
	case "assets":
		project, err := projectArg(p.Arguments)
		if err != nil {
			return "", err
		}
		all := web.Assets(project)
		names := stringList(p.Arguments, "names")
		if len(names) == 0 {
			names = web.AssetNames()
		}
		out := make(map[string]string, len(names))
		for _, name := range names {
			svg, ok := all[name]
			if !ok {
				return "", fmt.Errorf("asset desconhecido: %s", name)
			}
			out[name] = svg
		}
		return jsonText(out)
	case "themes":
		return jsonText(core.ThemeCatalogData())
	case "presets":
		return jsonText(core.Presets())
	case "scan":
		path, err := textArg(p.Arguments, "path")
		if err != nil {
			return "", err
		}
		project, err := scan.Directory(path)
		if err != nil {
			return "", err
		}
		project.Normalize()
		return jsonText(project)
	default:
		return "", fmt.Errorf("ferramenta desconhecida: %s", p.Name)
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func jsonText(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
