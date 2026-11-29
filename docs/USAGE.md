# Usage

Readkit API — fluxos de uso. 17 rotas, 13 tools MCP, 15 assets SVG e 10 formatos de exportação.

## Local

```sh
cd server
go run ./cmd/readkit
curl -s http://localhost:8080/api/health
```

Abra `http://localhost:8080/gallery` para navegar amostra, paleta, modo e card. O estado fica na URL:

```text
http://localhost:8080/gallery#sample=resong&preset=tokyo&mode=light&asset=bento
```

## Import → Generate → Save (padrão)

```bash
curl -s -X POST http://localhost:8080/api/import/github \
  -H 'Content-Type: application/json' \
  -d '{"url":"owner/repo"}' > project.json

curl -s -X POST http://localhost:8080/api/generate \
  -H 'Content-Type: application/json' \
  -d "{\"project\":$(cat project.json)}" > docs.json

jq -r .readme docs.json > README.md
for name in $(jq -r '.assetNames[]' docs.json); do
  jq -r --arg n "$name" '.assets[$n]' docs.json > "assets/$name.svg"
done
```

## Personalização

```bash
curl -s http://localhost:8080/api/themes | jq '.themes.options'
curl -s http://localhost:8080/api/themes/tokyo | jq '.theme.dark, .theme.light'

curl -s 'http://localhost:8080/api/assets/bento.svg?sample=readkit&preset=catppuccin&mode=dark' > assets/bento.svg
curl -s 'http://localhost:8080/api/assets/bento.svg?sample=readkit&preset=catppuccin&mode=light' > assets/bento-light.svg
```

No `Project`:

```json
{
  "accentPreset": "catppuccin",
  "layout": {"themeMode": "auto", "header": "bento", "align": "left", "divider": "dots", "badgeStyle": "flat-square"},
  "customTheme": {"font": "geometric", "iconStyle": "outline", "pattern": "mesh", "borderStyle": "glow", "density": "compact", "radius": 20, "glow": 12}
}
```

## MCP

`initialize` → `tools/list` → `tools/call` em `POST /mcp`.

Ferramentas: `generate_readme`, `import_github`, `import_text`, `architecture`, `export`, `list_formats`, `validate`, `audit`, `preview`, `assets`, `themes`, `presets`, `scan`.

```bash
curl -s -X POST http://localhost:8080/mcp \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"audit","arguments":{"project":{"name":"app","version":"v1"}}}}'
```

## Exports

`GET /api/formats` lista os formatos; `GET /api/export/{format}` exporta a amostra. Formatos: `markdown`, `json`, `csv`, `pdf`, `audit`, `tree`, `folders`, `files`, `mindmap`, `card`.

```bash
curl -s -OJ http://localhost:8080/api/export/audit
```

## Amostras e artefatos locais

`GET /api/preview/readkit`, `/api/preview/resong` e `/api/preview/loopgamer` não consomem a API do GitHub.

```sh
go run ./cmd/genpreview
```

Gera `assets/*.svg` (15 em dark e light), `preview_out/<sample>/README.md`, `preview_out/<sample>/assets/*.svg`, `preview_out/index.html`, `preview_out/gallery.html` e `preview_out/manifest.json`.
