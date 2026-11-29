package api

import (
	"net/http"

	"readkit/internal/core"
)

func (s *Server) openapi(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "Readkit API",
			"version":     core.Version,
			"description": "Geração determinística de README, rotas, rede, arquitetura, badges e 15 cards SVG para agentes e projetos.",
		},
		"servers": []any{map[string]any{"url": "/"}},
		"paths": map[string]any{
			"/": op("get", "Info da API", map[string]any{"200": desc("ok")}, nil),
			"/api/health": op("get", "Healthcheck com versão e total de rotas", map[string]any{
				"200": desc("ok"),
			}, nil),
			"/api/openapi.json": op("get", "Este contrato", map[string]any{"200": desc("openapi")}, nil),
			"/api/preview/{name}": op("get", "README e assets de amostra: readkit, resong ou loopgamer", map[string]any{
				"200": desc("readme, project e assets"), "404": desc("amostra não encontrada"),
			}, []map[string]any{
				param("path", "name", true, map[string]any{"type": "string"}),
				param("query", "preset", false, map[string]any{"type": "string"}),
				param("query", "mode", false, map[string]any{"type": "string", "enum": []string{"dark", "light", "auto"}}),
			}),
			"/api/preview/{name}/hero.svg": op("get", "Hero SVG da amostra", map[string]any{
				"200": desc("image/svg+xml"), "404": desc("amostra não encontrada"),
			}, []map[string]any{
				param("path", "name", true, map[string]any{"type": "string"}),
				param("query", "preset", false, map[string]any{"type": "string"}),
				param("query", "mode", false, map[string]any{"type": "string", "enum": []string{"dark", "light", "auto"}}),
			}),
			"/api/import/github": opWith("post", "Importa repositório do GitHub", refSchema("ImportURLRequest"), map[string]any{
				"200": desc("Project"), "400": desc("erro"), "502": desc("erro"),
			}, nil),
			"/api/import/text": opWith("post", "Converte texto em Project", refSchema("ImportTextRequest"), map[string]any{
				"200": desc("Project"), "400": desc("erro"),
			}, nil),
			"/api/generate": opWith("post", "Gera README, badges, 15 SVG e Mermaid", refSchema("GenerateRequest"), map[string]any{
				"200": refSchema("GenerateResponse"), "400": desc("erro"),
			}, nil),
			"/api/export": opWith("post", "Exporta o projeto em markdown, json, csv, pdf, audit, tree, folders, files, mindmap ou card", refSchema("ExportRequest"), map[string]any{
				"200": desc("arquivo no formato pedido"), "400": desc("formato ou projeto inválido"),
			}, nil),
			"/api/export/{format}": op("get", "Exporta a amostra de demonstração no formato pedido", map[string]any{
				"200": desc("arquivo no formato pedido"), "400": desc("formato inválido"),
			}, []map[string]any{param("path", "format", true, map[string]any{"type": "string"})}),
			"/api/formats": op("get", "Lista os 10 formatos de exportação", map[string]any{
				"200": desc("formatos"),
			}, nil),
			"/api/themes": op("get", "Catálogo de 15 temas e opções de personalização", map[string]any{
				"200": refSchema("ThemeCatalog"),
			}, nil),
			"/api/themes/{id}": op("get", "Tokens dark e light de um tema predefinido", map[string]any{
				"200": refSchema("ThemeDetail"), "404": desc("tema não encontrado"),
			}, []map[string]any{param("path", "id", true, map[string]any{"type": "string"})}),
			"/api/assets/{name}": op("get", "SVG: hero, banner, bento, profile, terminal, languages, stats, runtime, findings, pulse, stack, structure, architecture, network, quickstart", map[string]any{
				"200": desc("image/svg+xml"), "404": desc("asset ou amostra não encontrada"),
			}, []map[string]any{
				param("path", "name", true, map[string]any{"type": "string"}),
				param("query", "sample", false, map[string]any{"type": "string"}),
				param("query", "preset", false, map[string]any{"type": "string"}),
				param("query", "mode", false, map[string]any{"type": "string", "enum": []string{"dark", "light", "auto"}}),
			}),
			"/gallery": op("get", "Galeria HTML com estado em URL e SVG inline", map[string]any{
				"200": desc("text/html; charset=utf-8"),
			}, nil),
			"/mcp": map[string]any{
				"get":  map[string]any{"summary": "Info do servidor MCP", "responses": map[string]any{"200": desc("info")}},
				"post": map[string]any{"summary": "JSON-RPC MCP", "responses": map[string]any{"200": desc("result"), "202": desc("notification")}},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"Project": objSchema(map[string]any{
					"id":            map[string]any{"type": "string"},
					"name":          map[string]any{"type": "string"},
					"owner":         map[string]any{"type": "string"},
					"repoUrl":       map[string]any{"type": "string"},
					"homepage":      map[string]any{"type": "string"},
					"tagline":       map[string]any{"type": "string"},
					"description":   map[string]any{"type": "string"},
					"language":      map[string]any{"type": "string", "enum": []string{"pt", "en"}},
					"version":       map[string]any{"type": "string"},
					"status":        map[string]any{"type": "string"},
					"accentPreset":  map[string]any{"type": "string"},
					"customTheme":   refSchema("CustomTheme"),
					"layout":        refSchema("Layout"),
					"apiRoutes":     arrSchema(refSchema("APIRoute")),
					"sourceContext": refSchema("SourceContext"),
				}),
				"CustomTheme": objSchema(map[string]any{
					"mode":        map[string]any{"type": "string", "enum": []string{"dark", "light", "auto"}},
					"accent":      map[string]any{"type": "string"},
					"accent2":     map[string]any{"type": "string"},
					"canvas":      map[string]any{"type": "string"},
					"surface":     map[string]any{"type": "string"},
					"surface2":    map[string]any{"type": "string"},
					"text":        map[string]any{"type": "string"},
					"muted":       map[string]any{"type": "string"},
					"font":        map[string]any{"type": "string"},
					"iconStyle":   map[string]any{"type": "string"},
					"pattern":     map[string]any{"type": "string"},
					"borderStyle": map[string]any{"type": "string"},
					"density":     map[string]any{"type": "string"},
					"radius":      map[string]any{"type": "integer"},
					"glow":        map[string]any{"type": "integer"},
				}),
				"Layout": objSchema(map[string]any{
					"header":      map[string]any{"type": "string"},
					"align":       map[string]any{"type": "string", "enum": []string{"center", "left"}},
					"divider":     map[string]any{"type": "string", "enum": []string{"none", "line", "dots", "ascii"}},
					"badgeStyle":  map[string]any{"type": "string"},
					"themeMode":   map[string]any{"type": "string", "enum": []string{"dark", "light", "auto"}},
					"collapsible": map[string]any{"type": "boolean"},
					"sections":    arrSchema(map[string]any{"type": "string"}),
				}),
				"APIRoute": objSchema(map[string]any{
					"method":  map[string]any{"type": "string"},
					"path":    map[string]any{"type": "string"},
					"summary": map[string]any{"type": "string"},
					"group":   map[string]any{"type": "string"},
				}),
				"SourceContext": objSchema(map[string]any{
					"readme":   map[string]any{"type": "string"},
					"files":    arrSchema(map[string]any{"type": "string"}),
					"manifest": map[string]any{"type": "string"},
					"notes":    arrSchema(map[string]any{"type": "string"}),
				}),
				"ImportURLRequest": objSchema(map[string]any{
					"url": map[string]any{"type": "string", "description": "owner/repo ou URL completa"},
				}),
				"ImportTextRequest": objSchema(map[string]any{
					"text": map[string]any{"type": "string"},
				}),
				"GenerateRequest": objSchema(map[string]any{
					"project": refSchema("Project"),
				}),
				"ExportRequest": objSchema(map[string]any{
					"project": refSchema("Project"),
					"format":  map[string]any{"type": "string"},
				}),
				"GenerateResponse": objSchema(map[string]any{
					"ok":           map[string]any{"type": "boolean"},
					"readme":       map[string]any{"type": "string"},
					"badges":       map[string]any{"type": "string"},
					"architecture": map[string]any{"type": "object"},
					"terminal":     map[string]any{"type": "string"},
					"card":         map[string]any{"type": "string"},
					"structure":    map[string]any{"type": "object"},
					"formats":      arrSchema(map[string]any{"type": "string"}),
					"presets":      arrSchema(map[string]any{"type": "object"}),
					"themes":       refSchema("ThemeCatalog"),
					"assetNames":   arrSchema(map[string]any{"type": "string"}),
					"assets":       map[string]any{"type": "object"},
					"allAssets":    map[string]any{"type": "object"},
				}),
				"ThemeDetail": objSchema(map[string]any{
					"id":    map[string]any{"type": "string"},
					"label": map[string]any{"type": "string"},
					"dark":  refSchema("CustomTheme"),
					"light": refSchema("CustomTheme"),
				}),
				"ThemeCatalog": objSchema(map[string]any{
					"presets": arrSchema(refSchema("ThemeDetail")),
					"options": map[string]any{"type": "object"},
				}),
			},
		},
	})
}

func op(method, summary string, responses map[string]any, parameters []map[string]any) map[string]any {
	return opWith(method, summary, nil, responses, parameters)
}

func opWith(method, summary string, schema any, responses map[string]any, parameters []map[string]any) map[string]any {
	operation := map[string]any{
		"summary":   summary,
		"responses": responses,
	}
	if len(parameters) > 0 {
		operation["parameters"] = parameters
	}
	if schema != nil {
		operation["requestBody"] = map[string]any{
			"required": method == "post",
			"content": map[string]any{
				"application/json": map[string]any{"schema": schema},
			},
		}
	}
	return map[string]any{method: operation}
}

func param(in, name string, required bool, schema map[string]any) map[string]any {
	return map[string]any{
		"in": in, "name": name, "required": required, "schema": schema,
	}
}

func desc(d string) map[string]any {
	return map[string]any{"description": d}
}

func objSchema(fields map[string]any) map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           fields,
		"additionalProperties": true,
	}
}

func arrSchema(item any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func refSchema(name string) map[string]any {
	return map[string]any{"$ref": "#/components/schemas/" + name}
}
