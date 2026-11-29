---
name: readkit-api
description: Use quando precisar transformar um repositório, manifesto ou código colado em README GitHub-ready com rotas de API, IP/porta, tráfego em Mermaid, badges, auditoria, 15 cards SVG personalizáveis e exportação em 10 formatos. Chama a Readkit API via REST ou MCP.
---

# Readkit API

Documente projetos de forma consistente. A API faz o trabalho determinístico: importação, varredura, markdown, SVG, auditoria e Mermaid.

## Quando usar

- Ao subir ou atualizar um projeto e precisar gerar/organizar o README.
- Quando o README precisa listar rotas reais, endereço de escuta e fluxo de tráfego.
- Quando você quer badges locais, terminal animado e cards SVG com tema próprio.
- Para auditar a prontidão da documentação e exportar em vários formatos.
- Para extrair um `Project` estruturado de um repositório GitHub, de um diretório local ou de texto colado.

## Base URL

Local: `http://localhost:8080`. Em produção, use a URL do serviço. Variáveis: `READKIT_API_URL`. Amostras locais: `readkit`, `resong` e `loopgamer` em `GET /api/preview/{name}`. Galeria visual: `GET /gallery`.

## Fluxo recomendado

1. **Importar.** `POST /api/import/github` com `{"url":"owner/repo"}`, `POST /api/import/text` com `{"text":"..."}` ou tool MCP `scan` com `{"path":"."}`. Guarde o `Project` retornado.
2. **Personalizar.** Escolha `accentPreset` entre 15 opções, `layout.themeMode` entre `dark`, `light` e `auto`, e ajuste `customTheme` (fonte, ícone, padrão, borda, densidade, raio, glow) e `layout` (header, align, divider, badgeStyle, sections). Catálogo em `GET /api/themes`.
3. **Gerar.** `POST /api/generate` com `{"project": <Project>}`. Use `readme` como conteúdo do README; `assets` contém os 15 SVGs para salvar em `assets/`. O README gerado já explica o fluxo em **Como funciona**, mostra **Estrutura**, documenta cada rota em **API / Detalhes das rotas**, descreve configuração do `Project` em **Configuração**, e inclui **Rede** e **Arquitetura** em Mermaid.
4. **Auditar e exportar.** `POST /api/export` com `format: "audit"` devolve score/grade/checks. Os outros 9 formatos são `markdown`, `json`, `csv`, `pdf`, `tree`, `folders`, `files`, `mindmap` e `card`.
5. **Salvar.** Grave `README.md` e `assets/*.svg` no repositório do projeto. Para alternar temas, use `assets/<name>-light.svg` quando `themeMode` for `auto`.

## Rotas rápidas

| Método | Rota | Uso |
|:--|:--|:--|
| `GET` | `/api/health` | healthcheck e total de rotas |
| `GET` | `/api/openapi.json` | contrato OpenAPI 3.1 |
| `GET` | `/api/formats` | 10 formatos |
| `GET` | `/api/themes`, `/api/themes/{id}` | catálogo e tokens |
| `GET` | `/api/assets/{name}?sample=&preset=&mode=` | SVG com override |
| `GET` | `/gallery` | galeria com estado em URL |
| `POST` | `/api/import/github`, `/api/import/text` | importação |
| `POST` | `/api/generate`, `/api/export` | geração e exportação |

## Ferramentas MCP

`POST /mcp` (JSON-RPC 2.0, protocolo `2025-06-18`) expõe 13 ferramentas:

| Ferramenta | Argumentos | Retorno |
|:--|:--|:--|
| `generate_readme` | `project` | `readme`, `badges`, `architecture`, `terminal`, `card`, `structure`, `assets` |
| `import_github` | `url` | `Project` |
| `import_text` | `text` | `Project` |
| `architecture` | `project` | Mermaid + nós + arestas |
| `export` | `project`, `format` | `base64`, `mime`, `filename`, `size` |
| `list_formats` | — | 10 formatos |
| `validate` | `project` | `valid` e `error` |
| `audit` | `project` | score, grade e checks |
| `preview` | `name` | README, `Project` e assets de amostra |
| `assets` | `project`, `names?` | SVGs filtrados ou completos |
| `themes` | — | presets, tokens e opções |
| `presets` | — | nomes e cores dos presets |
| `scan` | `path` | `Project` vindo de diretório local |

Sequência MCP: `initialize` → `tools/list` → `tools/call`.

## Regras

- Preserve os dados reais do projeto: rotas, host, porta, linguagens, comandos. Não invente endpoints.
- Escreva em português quando o projeto for em português; caso contrário, mantenha o idioma do código/README original.
- Badges ficam em `<p align="center">`, um `<img>` por linha, na ordem: license, version, status, stars, linguagem/GitHub.
- O terminal usa a sequência: nome · GitHub, GI, `git clone`, `added`, `cd`, `resolving deps` com spinner girando.
- SVGs usam ids escopados por card e projeto (`scopedID`); nunca reutilize ids fixos entre cards.
- Nunca escreva chaves ou tokens em arquivos. Use variáveis de ambiente quando necessário.

## Exemplo mínimo

```bash
curl -s -X POST "$READKIT_API_URL/api/import/github" \
  -H 'Content-Type: application/json' \
  -d '{"url":"fraudar/resong"}' > project.json

curl -s -X POST "$READKIT_API_URL/api/generate" \
  -H 'Content-Type: application/json' \
  -d "{\"project\":$(cat project.json)}" > docs.json

jq -r .readme docs.json > README.md
for name in $(jq -r '.assetNames[]' docs.json); do
  jq -r --arg n "$name" '.assets[$n]' docs.json > "assets/$name.svg"
done
```
