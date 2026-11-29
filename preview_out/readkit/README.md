<h1 align="center">readkit <sub>v1.0.0</sub></h1>

<p align="center">Documentação técnica, SVGs vivos e auditoria instantânea</p>

<p align="center">
  <img alt="license" src="https://img.shields.io/badge/license-MIT-7AA2F7?style=flat-square&labelColor=181B29" />
  <img alt="version" src="https://img.shields.io/badge/version-v1.0.0-BB9AF7?style=flat-square&labelColor=181B29" />
  <img alt="status" src="https://img.shields.io/badge/status-stable-9ECE6A?style=flat-square&labelColor=181B29" />
  <img alt="stars" src="https://img.shields.io/badge/stars-0-7882A8?style=flat-square&labelColor=181B29" />
  <img alt="Go" src="https://img.shields.io/badge/Go-78%25-00ADD8?style=flat-square&labelColor=181B29" />
</p>

<p align="center"><img src="./assets/hero.svg" alt="readkit" width="100%" /></p>

## Sobre

Motor determinístico em Go para transformar repositórios locais ou remotos em READMEs modulares, diagramas de arquitetura e cards SVG personalizáveis.

`readme` `svg` `cli` `mcp` `devtools`

## Funcionalidades
- 15 paletas com modo claro, escuro e automático
- 15 assets SVG responsivos sem dependências externas
- Scanner local de código, rotas HTTP, .env e comandos
- Score de qualidade do repositório com sugestões práticas

## Como funciona

A documentação é montada em quatro etapas. Cada uma usa os dados reais do projeto e pode ser executada de forma isolada pela API.

| Etapa | Entrada | O que acontece | Saída |
|:--|:--|:--|:--|
| 1. Importar | URL do GitHub ou texto | Lê metadados, licença, linguagens, README, árvore e arquivos relevantes | `Project` |
| 2. Escanear | Arquivos do projeto | Detecta rotas HTTP, host/porta, comandos, stack, variáveis e findings | Dados estruturados |
| 3. Compor | `Project` | Monta Markdown com seções, diagramas Mermaid, badges e SVGs | README + assets |
| 4. Publicar | Artefatos | Grava `README.md` e `assets/*.svg` no repositório | Documentação no GitHub |

Fontes usadas na varredura: `README.md`, `go.mod`, `Makefile`, `cmd/readkit/main.go`, `internal/api/server.go`, `internal/core/markdown.go`, `internal/web/bento.go`, `internal/scan/scan.go`, `deploy/Dockerfile`.

## Início rápido

**Escanear**

```sh
readkit scan . --write --theme tokyo
```

**Servidor**

```sh
readkit serve --port 8080
```

**Testes**

```sh
go test ./...
```

<p align="center"><img src="./assets/terminal.svg" alt="terminal" width="100%" /></p>

## Stack

<p align="center"><img src="./assets/stack.svg" alt="stack" width="100%" /></p>

`Go` · `Docker` · `MCP` · `TypeScript`

## Arquitetura

Diagrama gerado a partir das rotas e fontes detectadas. `cliente` representa consumidores e agentes, `api` a camada HTTP, `core` as regras de domínio e `docs` os artefatos publicados.

<p align="center"><img src="./assets/architecture.svg" alt="arquitetura" width="100%" /></p>

```mermaid
flowchart LR
  client[Cliente/IA]
  api[API HTTP]
  core[Core]
  g_audit[audit]
  g_generate[generate]
  g_health[health]
  g_import[import]
  g_mcp[mcp]
  src[Fontes]
  gh[GitHub]
  net[Rede]
  docs[README/API/Rede]
  client -->|HTTP/JSON| api
  api --> core
  api --> g_audit
  api --> g_generate
  api --> g_health
  api --> g_import
  api --> g_mcp
  src --> core
  core --> gh
  core --> net
  core --> docs
```

## Estrutura

Arquivos relevantes identificados na varredura. Use esta visão para localizar entrypoints, configuração, rotas e documentação.

<p align="center"><img src="./assets/structure.svg" alt="estrutura" width="100%" /></p>

```text
readkit/
├── cmd/
│   └── readkit/
│       └── main.go
├── deploy/
│   └── Dockerfile
├── internal/
│   ├── api/
│   │   └── server.go
│   ├── core/
│   │   └── markdown.go
│   ├── scan/
│   │   └── scan.go
│   └── web/
│       └── bento.go
├── go.mod
├── Makefile
└── README.md
```

## Linguagens

<p align="center"><img src="./assets/languages.svg" alt="linguagens" width="100%" /></p>

| Linguagem | Participação |
|:--|:--:|
| Go | 78.4% |
| TypeScript | 16.2% |
| Dockerfile | 3.1% |
| Shell | 2.3% |

## Métricas

<p align="center"><img src="./assets/stats.svg" alt="métricas" width="100%" /></p>

| Métrica | Valor | Nota |
|:--|:--|:--|
| Temas | **15** | dark e light |
| Assets | **12 SVG** | zero runtime deps |
| APIs | **5** | rotas principais |
| Build | **100% Go** | stdlib pura |

## Achados

<p align="center"><img src="./assets/findings.svg" alt="achados" width="100%" /></p>

| Severidade | Ponto | Detalhe |
|:--|:--|:--|
| low | Healthcheck ativo | Endpoint /api/health pronto para probes de container |
| low | Zero dependências externas | Compilação estática rápida via stdlib |

## Variáveis de ambiente

| Variável | Padrão | Obrigatória | Descrição |
|:--|:--|:--|:--|
| `PORT` | `8080` | não | Porta HTTP da API e MCP |
| `GITHUB_TOKEN` | — | não | Token opcional para ampliar rate limit do GitHub |

## API

Cada rota abaixo foi detectada no código-fonte. Use a tabela como índice e a seção de detalhes para entender o uso de cada uma.

| Método | Rota | Descrição | Grupo |
|:--|:--|:--|:--|
| GET | `/api/health` | Status e rotas ativas | health |
| POST | `/api/generate` | Gera README e 15 assets SVG | generate |
| POST | `/api/import/github` | Importa metadados do GitHub | import |
| POST | `/api/audit` | Auditoria de qualidade do projeto | audit |
| POST | `/mcp` | Servidor JSON-RPC 2.0 MCP | mcp |

### Detalhes das rotas

#### `GET /api/health`

Status e rotas ativas

- **Grupo:** `health`
- **Uso:** Verificação de disponibilidade; não exige autenticação e responde rapidamente.

#### `POST /api/generate`

Gera README e 15 assets SVG

- **Grupo:** `generate`
- **Uso:** Recebe os dados do projeto e devolve Markdown, badges e SVGs prontos para publicar.

#### `POST /api/import/github`

Importa metadados do GitHub

- **Grupo:** `import`
- **Uso:** Recebe uma URL ou texto e devolve um `Project` estruturado.

#### `POST /api/audit`

Auditoria de qualidade do projeto

- **Grupo:** `audit`
- **Uso:** Avalia a prontidão da documentação e devolve um `AuditReport` determinístico.

#### `POST /mcp`

Servidor JSON-RPC 2.0 MCP

- **Grupo:** `mcp`
- **Uso:** Criação ou disparo de uma operação; envie o payload como JSON.

## Rede

Host: `0.0.0.0:8080/http`

Endereço de escuta encontrado no código. Clientes e agentes chegam por aqui; cada aresta do diagrama mostra quem chama quem e com qual operação.

```mermaid
flowchart LR
  cliente -->|POST| _api_generate
  cliente -->|POST| _api_import_github
  cliente -->|POST| _api_audit
```

## Configuração

A configuração do documento é feita pelo objeto `Project` enviado a `/api/generate`. O fluxo de geração é determinístico e não depende de gateway externo.

### Identidade

| Campo | Tipo | Descrição |
|:--|:--|:--|
| `name` | string | Nome do projeto |
| `owner` | string | Organização ou autor |
| `version` | string | Versão exibida nos badges e no título |
| `license` | string | Licença exibida no badge e rodapé |
| `status` | string | `stable`, `beta`, `experimental` ou `archived` |
| `tagline` | string | Resumo curto abaixo do título |
| `description` | string | Descrição principal |
| `repoUrl` | string | Link do repositório |
| `homepage` | string | Site ou documentação |
| `topics` | string[] | Tags do projeto |

### Visual

| Campo | Tipo | Descrição |
|:--|:--|:--|
| `accentPreset` | string | Nome da paleta predefinida |
| `customTheme.mode` | string | `dark`, `light` ou `auto` |
| `customTheme.accent` | string | Cor principal |
| `customTheme.accent2` | string | Cor secundária |
| `customTheme.canvas` | string | Fundo |
| `customTheme.surface` | string | Superfície de cards |
| `customTheme.text` | string | Texto |
| `customTheme.ok` | string | Estado positivo |
| `customTheme.warn` | string | Estado de atenção |
| `customTheme.err` | string | Estado de erro |
| `customTheme.font` | string | Família tipográfica |
| `customTheme.iconStyle` | string | Estilo de ícones |
| `customTheme.radius` | number | Raio de borda |
| `customTheme.glow` | number | Intensidade de brilho |

### Conteúdo e operação

| Campo | Tipo | Descrição |
|:--|:--|:--|
| `stack` | string[] | Tecnologias principais |
| `features` | string[] | Funcionalidades em destaque |
| `secondaryLanguages` | object[] | Linguagens com `name`, `percent`, `color` |
| `commands` | object[] | Comandos com `label` e `command` |
| `envVars` | object[] | Variáveis de ambiente com `name`, `default`, `required`, `description` |
| `apiRoutes` | object[] | Rotas com `method`, `path`, `summary`, `group` |
| `listen` | object | `host`, `port`, `protocol` |
| `traffic` | object[] | Arestas com `from`, `to`, `label` |
| `metrics` | object[] | Métricas com `label`, `value`, `hint` |
| `findings` | object[] | Achados com `severity`, `title`, `detail`, `confidence` |
| `sourceContext.files` | string[] | Arquivos relevantes usados na varredura |

### Tema atual

| Campo | Valor |
|:--|:--|
| `accentPreset` | `tokyo` |
| `mode` | `` |
| `accent` | `#7AA2F7` |
| `accent2` | `#BB9AF7` |
| `canvas` | `#10121C` |
| `surface` | `#181B29` |
| `text` | `#C0CAF5` |
| `font` | `sans` |
| `iconStyle` | `filled` |
| `radius` | `16` |
| `glow` | `60` |

---
<sub>MIT © studio · <a href="https://readkit.dev">readkit.dev</a> · <a href="https://github.com/studio/readkit">repositório</a></sub>
