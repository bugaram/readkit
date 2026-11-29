<h1 align="center">resong <sub>v0.2.1</sub></h1>

<p align="center">Player de música multiplataforma, leve e standalone</p>

<p align="center">
  <img alt="license" src="https://img.shields.io/badge/license-MIT-E2B77A?style=flat-square&labelColor=201912" />
  <img alt="version" src="https://img.shields.io/badge/version-v0.2.1-A5834F?style=flat-square&labelColor=201912" />
  <img alt="status" src="https://img.shields.io/badge/status-stable-9DB8A2?style=flat-square&labelColor=201912" />
  <img alt="stars" src="https://img.shields.io/badge/stars-0-989AA3?style=flat-square&labelColor=201912" />
  <img alt="Dart" src="https://img.shields.io/badge/Dart-94%25-00B4AB?style=flat-square&labelColor=201912" />
</p>

<p align="center"><img src="./assets/hero.svg" alt="resong" width="100%" /></p>

## Sobre

Um único app Flutter com motor local embutido em Dart para Windows, Linux, Android e iOS. Sem servidor externo, sem banco remoto e sem configuração complicada.

`flutter` `dart` `music` `desktop` `mobile`

## Funcionalidades
- Motor local standalone sem banco remoto
- Busca de faixas e letras sincronizadas
- Builds nativos para Windows, Linux, Android e iOS

## Como funciona

A documentação é montada em quatro etapas. Cada uma usa os dados reais do projeto e pode ser executada de forma isolada pela API.

| Etapa | Entrada | O que acontece | Saída |
|:--|:--|:--|:--|
| 1. Importar | URL do GitHub ou texto | Lê metadados, licença, linguagens, README, árvore e arquivos relevantes | `Project` |
| 2. Escanear | Arquivos do projeto | Detecta rotas HTTP, host/porta, comandos, stack, variáveis e findings | Dados estruturados |
| 3. Compor | `Project` | Monta Markdown com seções, diagramas Mermaid, badges e SVGs | README + assets |
| 4. Publicar | Artefatos | Grava `README.md` e `assets/*.svg` no repositório | Documentação no GitHub |

Fontes usadas na varredura: `README.md`, `pubspec.yaml`, `app/lib/main.dart`, `app/android/app/build.gradle.kts`.

## Início rápido

**Windows**

```sh
releases/resong-windows-x64.exe
```

**Build**

```sh
flutter build windows --release
```

**Android**

```sh
flutter build apk --release
```

<p align="center"><img src="./assets/terminal.svg" alt="terminal" width="100%" /></p>

## Stack

<p align="center"><img src="./assets/stack.svg" alt="stack" width="100%" /></p>

`Dart` · `Flutter` · `C++` · `cmake`

## Arquitetura

Diagrama gerado a partir das rotas e fontes detectadas. `cliente` representa consumidores e agentes, `api` a camada HTTP, `core` as regras de domínio e `docs` os artefatos publicados.

<p align="center"><img src="./assets/architecture.svg" alt="arquitetura" width="100%" /></p>

```mermaid
flowchart LR
  client[Cliente/IA]
  api[API HTTP]
  core[Core]
  g_download[download]
  g_health[health]
  g_lyrics[lyrics]
  g_songs[songs]
  src[Fontes]
  gh[GitHub]
  net[Rede]
  docs[README/API/Rede]
  client -->|HTTP/JSON| api
  api --> core
  api --> g_download
  api --> g_health
  api --> g_lyrics
  api --> g_songs
  src --> core
  core --> gh
  core --> net
  core --> docs
```

## Estrutura

Arquivos relevantes identificados na varredura. Use esta visão para localizar entrypoints, configuração, rotas e documentação.

<p align="center"><img src="./assets/structure.svg" alt="estrutura" width="100%" /></p>

```text
resong/
├── app/
│   ├── android/
│   │   └── app/
│   │       └── build.gradle.kts
│   └── lib/
│       └── main.dart
├── pubspec.yaml
└── README.md
```

## Linguagens

<p align="center"><img src="./assets/languages.svg" alt="linguagens" width="100%" /></p>

| Linguagem | Participação |
|:--|:--:|
| Dart | 93.5% |
| C++ | 2.5% |
| CMake | 1.9% |
| JavaScript | 1.1% |
| Kotlin | 0.5% |

## Métricas

<p align="center"><img src="./assets/stats.svg" alt="métricas" width="100%" /></p>

| Métrica | Valor | Nota |
|:--|:--|:--|
| Stars | **0** | no GitHub |
| Linguagens | **11** | no repositório |
| Plataformas | **4** | Windows, Linux, Android, iOS |

## Achados

<p align="center"><img src="./assets/findings.svg" alt="achados" width="100%" /></p>

| Severidade | Ponto | Detalhe |
|:--|:--|:--|
| low | Application ID | Definir ID único Android antes de publicar |
| low | Signing config | Configurar assinatura da release Android |

## API

Cada rota abaixo foi detectada no código-fonte. Use a tabela como índice e a seção de detalhes para entender o uso de cada uma.

| Método | Rota | Descrição | Grupo |
|:--|:--|:--|:--|
| GET | `/api/songs/search` | Busca faixas nos provedores | songs |
| GET | `/api/lyrics` | Busca letras sincronizadas | lyrics |
| POST | `/api/download` | Salva faixa com metadados | download |
| GET | `/api/health` | Healthcheck do motor local | health |

### Detalhes das rotas

#### `GET /api/songs/search`

Busca faixas nos provedores

- **Grupo:** `songs`
- **Uso:** Leitura de um recurso; use query params para filtrar quando necessário.

#### `GET /api/lyrics`

Busca letras sincronizadas

- **Grupo:** `lyrics`
- **Uso:** Leitura de um recurso; use query params para filtrar quando necessário.

#### `POST /api/download`

Salva faixa com metadados

- **Grupo:** `download`
- **Uso:** Criação ou disparo de uma operação; envie o payload como JSON.

#### `GET /api/health`

Healthcheck do motor local

- **Grupo:** `health`
- **Uso:** Verificação de disponibilidade; não exige autenticação e responde rapidamente.

## Rede

Host: `127.0.0.1:8080/http`

Endereço de escuta encontrado no código. Clientes e agentes chegam por aqui; cada aresta do diagrama mostra quem chama quem e com qual operação.

```mermaid
flowchart LR
  flutter -->|GET| _api_songs_search
  flutter -->|GET| _api_lyrics
  flutter -->|POST| _api_download
```

## Cartão

```text
┌ resong@fraudar ──────────────────────────────────────┐
│ repo       fraudar/resong                            │
│ lang       Dart 94%                                  │
│ stack      Dart · Flutter · C++ · cmake              │
│ api        4 routes                                  │
│ listen     127.0.0.1:8080                            │
│ version    v0.2.1                                    │
│ license    MIT                                       │
│ status     stable                                    │
│ files      4                                         │
├──────────────────────────────────────────────────────┤
│ $ git clone https://github.com/fraudar/resong        │
│ $ releases/resong-windows-x64.exe                    │
└──────────────────────────────────────────────────────┘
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
| `accentPreset` | `sand` |
| `mode` | `` |
| `accent` | `#C48B52` |
| `accent2` | `#E2B77A` |
| `canvas` | `#0E0C0A` |
| `surface` | `#181410` |
| `text` | `#F2E9DC` |
| `font` | `sans` |
| `iconStyle` | `filled` |
| `radius` | `16` |
| `glow` | `60` |

---
<sub>MIT © fraudar · <a href="https://github.com/fraudar/resong">repositório</a></sub>
