# Arquitetura inicial

## Objetivo

A base desta IDE deve evoluir para um **core minimo**, orientado a eventos, com tudo o mais como extensao: editor, paineis, comandos, temas, providers de IA, integracao LSP/DAP e contribuicoes de plugins.

Neste primeiro passo, o projeto ainda possui um `main.go` simples, mas a organizacao e as interfaces abaixo definem a direcao para a refatoracao incremental.

## Encaixe no core modular

O desenho alvo do core e:

1. **Host/Core**: sobe o runtime, carrega configuracoes, inicializa registries e o event bus.
2. **Services**: editor, workspace, comandos, keybindings, runtime de plugins, IA, LSP e DAP.
3. **Extensions**: contribuem comandos, paineis, temas, atalhos e providers adicionais.

Principio: o core conhece apenas contratos pequenos; implementacoes concretas vivem atras de interfaces.

## Interfaces Go publicas

A superficie publica para extensoes deve viver em `pkg/api`, enquanto implementacoes concretas ficam em `internal/`.

```go
package api

import "context"

type Host interface {
    Publish(ctx context.Context, topic string, payload any) error
    RegisterCommand(command Command) error
}

type Extension interface {
    Manifest() Manifest
    Start(ctx context.Context, host Host) error
    Stop(ctx context.Context) error
}

type Command interface {
    ID() string
    Execute(ctx context.Context, input CommandInput) error
}
```

Esses contratos mantem o core pequeno e permitem compor servicos sem heranca. O runtime interno pode variar sem quebrar plugins, desde que `pkg/api` continue estavel.

## Como plugins estendem

Plugins Go ou WASM devem registrar contribuicoes por capacidade:

- comandos;
- paineis;
- atalhos;
- temas;
- actions de editor;
- providers de IA;
- observadores de eventos.

Cada plugin declara:

- identificador;
- versao da API alvo;
- permissoes requeridas;
- contribuicoes publicadas;
- hooks de startup/shutdown/reload.

Hot-reload deve acontecer no runtime de plugins, nao no processo principal da UI. Isso reduz travamentos e deixa a recuperacao de erro mais simples.

## Integracao com IA

A IA entra como mais um conjunto de providers e features do host:

- **chat contextual**: usa arquivos abertos, selecao atual, diagnosticos LSP e historico do workspace;
- **autocomplete**: concorre com sugestoes locais e de LSP;
- **refatoracao assistida**: combina tree-sitter, LSP e ferramentas do plugin.

Providers devem seguir uma interface comum, com adapters para OpenAI, Anthropic e Ollama.

## Features implementadas (estado atual)

### Explorador de arquivos
- Lateral esquerdo, aberto por padrao.
- Modelo lazy: filhos carregados sob demanda (`FileTree.Children(uid)`).
- Diretorios aparecem primeiro; arquivos em seguida.
- Arquivo ativo destacado com `●` no label.
- Selecionar arquivo abre no editor.
- Botao "Abrir pasta" chama `dialog.ShowFolderOpen`.

### Sistema de extensoes
- Pasta do usuario: `~/.config/mini-ide/extensions/<tipo>/`.
- Tipos suportados: `themes` (expansivel para `lsp/`, `ai-providers/`).
- Interface de gerenciamento: janela separada acessivel pelo botao "Extensoes".
- Lista temas por categoria com painel de detalhes, Apply, Reload e Open Folder.

### Temas
- 4 temas internos: Sistema, VS Code Dark, VS Code Light, Zed Dark.
- Temas do usuario: JSON em `~/.config/mini-ide/extensions/themes/<nome>/theme.json`.
- Wrapper `forcedVariant` bloqueia variante dark/light ao carregar tema JSON.
- Tema ativo persistido em `settings.json` e aplicado no startup via `bootstrapTheme()`.

### Terminal PTY
- Pacote `internal/terminal/` com `PTY`, `Widget`, funções de ANSI stripping.
- Usa `github.com/creack/pty` para processo shell real.
- Múltiplas abas no bottom panel; botão "+ Terminal" cria nova aba.
- Shell detectado via `$SHELL` → fallback `/bin/bash`.

### Loja de extensões
- Pacote `internal/store/` com interface `Catalog`, `LocalCatalog`, `RemoteCatalog` e `Installer`.
- `LocalCatalog`: 10 temas demo (VS Code Dark/Light, Zed Dark, Dracula, Nord, etc.).
- `RemoteCatalog`: fetch JSON de URL configurável; fallback transparente para local.
- `Installer`: escreve `theme.json` (sem URL) ou baixa + extrai ZIP; proteção zip-slip.
- UI da loja: `internal/ide/store_window.go` — sidebar, busca, lista, detalhe, botão Instalar.


- `~/.config/mini-ide/settings.json` armazena `ThemeID` e campos futuros.
- `internal/settings.Store` com `Load()` / `Save(Data)`.

## Regras de qualidade obrigatorias

1. `go test ./...` deve passar com zero falhas antes de fechar qualquer task.
2. `go build ./...` deve compilar sem erros.
3. `go vet ./...` deve retornar zero avisos.
4. Toda feature tem testes em `<pacote>_test.go` no mesmo diretorio.
5. Toda feature tem entradas atualizadas em `docs/` e `skill/`.
