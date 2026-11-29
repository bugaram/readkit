<h1 align="center">loopgamer <sub>v1.0.0</sub></h1>

<p align="center">Emulador de consoles retro para Android com cores libretro</p>

<p align="center">
  <img alt="license" src="https://img.shields.io/badge/license-MIT-DE653C?style=flat-square&labelColor=1C100C" />
  <img alt="version" src="https://img.shields.io/badge/version-v1.0.0-F7966F?style=flat-square&labelColor=1C100C" />
  <img alt="status" src="https://img.shields.io/badge/status-stable-79C495?style=flat-square&labelColor=1C100C" />
  <img alt="stars" src="https://img.shields.io/badge/stars-0-94756B?style=flat-square&labelColor=1C100C" />
  <img alt="Dart" src="https://img.shields.io/badge/Dart-71%25-00B4AB?style=flat-square&labelColor=1C100C" />
</p>

<p align="center"><img src="./assets/hero.svg" alt="loopgamer" width="100%" /></p>

## Sobre

Frontend Flutter e backend nativo Kotlin/C++/JNI rodando núcleos libretro como PPSSPP, PCSX-ReARMed, mGBA, Snes9x e Dolphin.

`flutter` `android` `emulator` `libretro` `vulkan`

## Funcionalidades
- 7+ núcleos libretro com aceleração Vulkan
- Integração com catálogo remoto RomM
- Save states atômicos via backend JNI nativo

## Como funciona

A documentação é montada em quatro etapas. Cada uma usa os dados reais do projeto e pode ser executada de forma isolada pela API.

| Etapa | Entrada | O que acontece | Saída |
|:--|:--|:--|:--|
| 1. Importar | URL do GitHub ou texto | Lê metadados, licença, linguagens, README, árvore e arquivos relevantes | `Project` |
| 2. Escanear | Arquivos do projeto | Detecta rotas HTTP, host/porta, comandos, stack, variáveis e findings | Dados estruturados |
| 3. Compor | `Project` | Monta Markdown com seções, diagramas Mermaid, badges e SVGs | README + assets |
| 4. Publicar | Artefatos | Grava `README.md` e `assets/*.svg` no repositório | Documentação no GitHub |

Fontes usadas na varredura: `README.md`, `pubspec.yaml`, `build-apk.sh`, `docs/BACKEND.md`, `docs/FRONTEND.md`.

## Início rápido

**Build**

```sh
./build-apk.sh
```

**Lint**

```sh
flutter analyze
```

**Testes**

```sh
flutter test
```

<p align="center"><img src="./assets/terminal.svg" alt="terminal" width="100%" /></p>

## Stack

<p align="center"><img src="./assets/stack.svg" alt="stack" width="100%" /></p>

`Dart` · `Flutter` · `Kotlin` · `C++`

## Arquitetura

Diagrama gerado a partir das rotas e fontes detectadas. `cliente` representa consumidores e agentes, `api` a camada HTTP, `core` as regras de domínio e `docs` os artefatos publicados.

<p align="center"><img src="./assets/architecture.svg" alt="arquitetura" width="100%" /></p>

```mermaid
flowchart LR
  client[Cliente/IA]
  api[API HTTP]
  core[Core]
  g_games[games]
  g_romm[romm]
  g_saves[saves]
  src[Fontes]
  gh[GitHub]
  net[Rede]
  docs[README/API/Rede]
  client -->|HTTP/JSON| api
  api --> core
  api --> g_games
  api --> g_romm
  api --> g_saves
  src --> core
  core --> gh
  core --> net
  core --> docs
```

## Estrutura

Arquivos relevantes identificados na varredura. Use esta visão para localizar entrypoints, configuração, rotas e documentação.

<p align="center"><img src="./assets/structure.svg" alt="estrutura" width="100%" /></p>

```text
loopgamer/
├── docs/
│   ├── BACKEND.md
│   └── FRONTEND.md
├── build-apk.sh
├── pubspec.yaml
└── README.md
```

## Linguagens

<p align="center"><img src="./assets/languages.svg" alt="linguagens" width="100%" /></p>

| Linguagem | Participação |
|:--|:--:|
| Dart | 71.2% |
| Kotlin | 13.4% |
| C++ | 9.8% |
| C | 3.1% |

## Métricas

<p align="center"><img src="./assets/stats.svg" alt="métricas" width="100%" /></p>

| Métrica | Valor | Nota |
|:--|:--|:--|
| Stars | **0** | no GitHub |
| Testes | **32** | unitários e de widgets |
| Cores | **7+** | núcleos libretro |

## API

Cada rota abaixo foi detectada no código-fonte. Use a tabela como índice e a seção de detalhes para entender o uso de cada uma.

| Método | Rota | Descrição | Grupo |
|:--|:--|:--|:--|
| GET | `/api/games` | Lista jogos da biblioteca | games |
| GET | `/api/romm/catalog` | Catálogo remoto RomM | romm |
| POST | `/api/saves` | Salva estado atomicamente | saves |

### Detalhes das rotas

#### `GET /api/games`

Lista jogos da biblioteca

- **Grupo:** `games`
- **Uso:** Leitura de um recurso; use query params para filtrar quando necessário.

#### `GET /api/romm/catalog`

Catálogo remoto RomM

- **Grupo:** `romm`
- **Uso:** Leitura de um recurso; use query params para filtrar quando necessário.

#### `POST /api/saves`

Salva estado atomicamente

- **Grupo:** `saves`
- **Uso:** Criação ou disparo de uma operação; envie o payload como JSON.

## Rede

Host: `127.0.0.1:8081/http`

Endereço de escuta encontrado no código. Clientes e agentes chegam por aqui; cada aresta do diagrama mostra quem chama quem e com qual operação.

```mermaid
flowchart LR
  flutter -->|GET| _api_games
  flutter -->|GET| _api_romm_catalog
  flutter -->|POST| _api_saves
```

## Cartão

```text
┌ loopgamer@fraudar ───────────────────────────────────┐
│ repo       fraudar/loopgamer                         │
│ lang       Dart 71%                                  │
│ stack      Dart · Flutter · Kotlin · C++             │
│ api        3 routes                                  │
│ listen     127.0.0.1:8081                            │
│ version    v1.0.0                                    │
│ license    MIT                                       │
│ status     stable                                    │
│ files      5                                         │
├──────────────────────────────────────────────────────┤
│ $ git clone https://github.com/fraudar/loopgamer     │
│ $ ./build-apk.sh                                     │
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
| `accentPreset` | `ember` |
| `mode` | `` |
| `accent` | `#DE653C` |
| `accent2` | `#F7966F` |
| `canvas` | `#110A08` |
| `surface` | `#1C100C` |
| `text` | `#FAEDE8` |
| `font` | `sans` |
| `iconStyle` | `filled` |
| `radius` | `16` |
| `glow` | `60` |

---
<sub>MIT © fraudar · <a href="https://github.com/fraudar/loopgamer">repositório</a></sub>
