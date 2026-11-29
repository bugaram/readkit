# Architecture

Readkit API (`server/`) — arquitetura de referência.

## Pipeline

```mermaid
flowchart LR
  cli[CLI / agente]
  rest[REST 15 rotas]
  gallery[Galeria /gallery]
  mcp[MCP JSON-RPC · 13 tools]
  imp[Importer]
  gh[GitHub API]
  scan[Scanner local]
  core[Core / Project / Theme]
  out[README / badges / Mermaid / 15 SVG / 10 exports]

  cli --> rest
  cli --> gallery
  cli --> mcp
  rest --> imp
  rest --> scan
  gallery --> core
  mcp --> imp
  mcp --> scan
  imp --> gh
  imp --> scan
  scan --> core
  core --> out
```

1. **Importar** — `POST /api/import/github` (HTTP + GitHub API), `POST /api/import/text` (texto colado) ou tool MCP `scan` (diretório local). Produz um `Project`.
2. **Escanear** — `internal/scan` detecta rotas, porta, comandos, stack, findings, linguagens, versão.
3. **Personalizar** — `core.ResolveTheme` e `core.ThemeCatalogData` combinam preset, modo e `customTheme`; `web.WithMode` permite renderizar variantes claras e escuras sem mutar o original.
4. **Compor** — `internal/core` monta Markdown, badges, Mermaid, ASCII card, auditoria e exports a partir do `Project`.
5. **Renderizar** — `internal/web` gera os 15 SVGs com helpers canônicos de tema (`fontStack`, `iconStyle`, `pattern`, `borderStyle`, `radius`, `glow`, `scopedID`, `cardDefs`, `cardFrame`).
6. **Publicar** — o consumidor grava `README.md` + `assets/*.svg` no repositório, ou usa `GET /gallery` para inspecionar combinações.

O serviço não persiste estado: cada requisição recebe um `Project`, normaliza, valida e devolve os artefatos.

## Módulos

- `cmd/readkit` — entrypoint HTTP (timeouts, CORS, recovery, shutdown).
- `cmd/genpreview` — gera 15 SVGs em dois modos, READMEs por amostra, galeria estática e manifest.
- `internal/api` — 17 rotas, middleware, handlers, OpenAPI 3.1 com schemas e parâmetros.
- `internal/core` — domínio: Project, Markdown, Badges, Mermaid, Terminal, Exports, PDF, Structure, Card, Audit, Theme.
- `internal/scan` — varredura determinística.
- `internal/importer` — GitHub + texto.
- `internal/mcp` — JSON-RPC 2.0 com 13 tools: `generate_readme`, `import_github`, `import_text`, `architecture`, `export`, `list_formats`, `validate`, `audit`, `preview`, `assets`, `themes`, `presets`, `scan`.
- `internal/web` — SVGs canônicos, registry de assets (`assetNames`, `Asset`, `Assets`, `WithMode`) e galeria.

## Decisões

- **Stdlib only.** Zero dependências externas no `go.mod`.
- **Determinismo.** A geração é pura função do `Project`; sem modelo, sem aleatoriedade.
- **Ids escopados.** Todos os gradientes, padrões e clip paths usam `scopedID(card, suffix, project)`, evitando colisão quando vários cards são inline na mesma página.
- **Referências locais.** SVGs são gerados localmente; `genpreview` também entrega badges SVG para READMEs offline. O campo `badges` da API mantém compatibilidade com URLs temáticas do shields.
- **Modo auto.** `genpreview` entrega `<name>.svg` e `<name>-light.svg` para cada asset, cobrindo `themeMode: auto`.
- **Segurança.** Corpo limitado (8 MiB), métodos HTTP validados, paths normalizados, host/porta/protocolo validados, token opcional via env.

## Verificação

```sh
gofmt -l ./internal ./cmd
go test ./...
go vet ./...
go build -trimpath -o bin/readkit ./cmd/readkit
go run ./cmd/genpreview
```
