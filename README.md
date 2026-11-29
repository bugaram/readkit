<p align="center">
  <img src="assets/banner.svg" alt="readkit" width="100%">
</p>

<p align="center">
  <img src="assets/license-badge.svg" alt="license: MIT" width="114">
  <img src="assets/version-badge.svg" alt="version: v1.0.0" width="135">
  <img src="assets/status-badge.svg" alt="status: stable" width="128">
  <img src="assets/routes-badge.svg" alt="17 rotas" width="100">
</p>

# readkit

API Go determinística que transforma repositórios, manifestos e texto em README, badges, diagramas Mermaid, auditoria e 15 cards SVG. Sem dependências externas, sem modelo, sem aleatoriedade: mesma entrada, mesma saída.

<details open>
<summary><strong>Visão geral</strong></summary>

- Importa `owner/repo`, diretórios locais ou texto colado.
- Varre rotas, host/porta, comandos, linguagens, stack e findings.
- Gera README GitHub-ready, 15 SVGs em `dark` e `light`, badges locais e exports em 10 formatos.
- Expõe REST (OpenAPI 3.1) e MCP JSON-RPC 2.0 com 13 tools.

```bash
go run ./cmd/readkit          # API em 127.0.0.1:8080
go run ./cmd/genpreview       # regenera assets/, preview_out/ e galeria
go test ./...                 # testes
```

Requer Go 1.27+. `go.mod` sem dependências externas.

</details>

<details open>
<summary><strong>Previews — 15 cards em dark e light</strong></summary>

| card | dark | light |
|:--|:--|:--|
| `hero` · Banner principal | <img src="assets/hero.svg" alt="hero dark" width="100%"> | <img src="assets/hero-light.svg" alt="hero light" width="100%"> |
| `banner` · Banner alternativo | <img src="assets/banner.svg" alt="banner dark" width="100%"> | <img src="assets/banner-light.svg" alt="banner light" width="100%"> |
| `bento` · Project Atlas | <img src="assets/bento.svg" alt="bento dark" width="100%"> | <img src="assets/bento-light.svg" alt="bento light" width="100%"> |
| `profile` · Perfil do projeto | <img src="assets/profile.svg" alt="profile dark" width="100%"> | <img src="assets/profile-light.svg" alt="profile light" width="100%"> |
| `terminal` · Terminal animado | <img src="assets/terminal.svg" alt="terminal dark" width="100%"> | <img src="assets/terminal-light.svg" alt="terminal light" width="100%"> |
| `languages` · Linguagens | <img src="assets/languages.svg" alt="languages dark" width="100%"> | <img src="assets/languages-light.svg" alt="languages light" width="100%"> |
| `stats` · Métricas | <img src="assets/stats.svg" alt="stats dark" width="100%"> | <img src="assets/stats-light.svg" alt="stats light" width="100%"> |
| `findings` · Achados | <img src="assets/findings.svg" alt="findings dark" width="100%"> | <img src="assets/findings-light.svg" alt="findings light" width="100%"> |
| `runtime` · Runtime e rotas | <img src="assets/runtime.svg" alt="runtime dark" width="100%"> | <img src="assets/runtime-light.svg" alt="runtime light" width="100%"> |
| `pulse` · Pulso do projeto | <img src="assets/pulse.svg" alt="pulse dark" width="100%"> | <img src="assets/pulse-light.svg" alt="pulse light" width="100%"> |
| `stack` · Stack e tópicos | <img src="assets/stack.svg" alt="stack dark" width="100%"> | <img src="assets/stack-light.svg" alt="stack light" width="100%"> |
| `structure` · Mapa de arquivos | <img src="assets/structure.svg" alt="structure dark" width="100%"> | <img src="assets/structure-light.svg" alt="structure light" width="100%"> |
| `architecture` · Arquitetura | <img src="assets/architecture.svg" alt="architecture dark" width="100%"> | <img src="assets/architecture-light.svg" alt="architecture light" width="100%"> |
| `network` · Rede | <img src="assets/network.svg" alt="network dark" width="100%"> | <img src="assets/network-light.svg" alt="network light" width="100%"> |
| `quickstart` · Início rápido | <img src="assets/quickstart.svg" alt="quickstart dark" width="100%"> | <img src="assets/quickstart-light.svg" alt="quickstart light" width="100%"> |

</details>

<details>
<summary><strong>Amostras geradas</strong></summary>

| amostra | README |
|:--|:--|
| `readkit` | [preview_out/readkit/README.md](preview_out/readkit/README.md) |
| `resong` | [preview_out/resong/README.md](preview_out/resong/README.md) |
| `loopgamer` | [preview_out/loopgamer/README.md](preview_out/loopgamer/README.md) |

Galeria estática com todos os assets e presets: [preview_out/index.html](preview_out/index.html).
Manifesto completo: [preview_out/manifest.json](preview_out/manifest.json).

</details>

<details>
<summary><strong>API e MCP</strong></summary>

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/openapi.json
curl -X POST http://localhost:8080/api/generate -H 'Content-Type: application/json' \
  -d '{"project": {"name": "demo", "license": "MIT"}}'
curl 'http://localhost:8080/api/assets/hero.svg?sample=readkit&mode=light' > hero-light.svg
```

| grupo | rotas |
|:--|:--|
| descoberta | `GET /api/health`, `/api/openapi.json`, `/api/formats`, `/api/themes` |
| geração | `POST /api/generate`, `POST /api/export` |
| importação | `POST /api/import/github`, `POST /api/import/text` |
| assets | `GET /api/assets/{name}`, `GET /api/preview/{name}`, `GET /gallery` |
| MCP | `POST /mcp` — 13 tools, JSON-RPC 2.0 |

Variáveis: `PORT`, `HOST`, `GITHUB_TOKEN` (opcional). Veja [docs/USAGE.md](docs/USAGE.md) e [docs/SKILL.md](docs/SKILL.md).

</details>

<details>
<summary><strong>Estrutura</strong></summary>

```text
.
├── assets/           15 cards em dark/light + 4 badges locais
├── cmd/readkit/      servidor HTTP
├── cmd/genpreview/   gerador de artefatos e galeria
├── docs/             arquitetura, uso e skill MCP
├── internal/api/     17 rotas, OpenAPI 3.1, middleware
├── internal/core/    domínio, markdown, badges, exports, temas
├── internal/importer GitHub + texto
├── internal/mcp/     JSON-RPC 2.0
├── internal/scan/    varredura determinística
├── internal/web/     SVGs canônicos e galeria
└── preview_out/      amostras geradas, galeria e manifest
```

Decisões e detalhes em [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

</details>

<details>
<summary><strong>Verificação de licença</strong></summary>

### Apache-2.0 — licence verification research license

SPDX `Apache-2.0`. O scanner reconhece a licença em `LICENSE`, `README`, `package.json` e metadados de repositórios GitHub, e a auditoria reporta o campo `license` como verificado quando o valor é explícito.

```json
{"format":"audit","checks":[{"id":"license","status":"pass","suggestion":"SPDX explícito: Apache-2.0"}]}
```

### MIT — licence verification research license

SPDX `MIT`. É a licença deste repositório ([LICENSE](LICENSE)) e o padrão aplicado quando o projeto importado não declara uma licença. O badge local abaixo é gerado por `cmd/genpreview`.

<p align="left">
  <img src="assets/license-badge.svg" alt="license: MIT" width="114">
</p>

```json
{"format":"audit","checks":[{"id":"license","status":"pass","suggestion":"SPDX explícito: MIT"}]}
```

</details>

<sub>readkit · Go 1.27+ · MIT · 15 cards SVG · REST + MCP</sub>
