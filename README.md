# Mini IDE

Mini IDE e uma IDE desktop para Linux escrita em Go, com foco em **alto desempenho**, **core modular**, **extensibilidade por plugins** e **integracao nativa com IA**.

O projeto ainda esta no inicio, mas ja foi organizado para crescer com um nucleo minimo e contratos pequenos. A ideia e evoluir para uma arquitetura em que editor, comandos, paineis, providers de IA, LSP, DAP e temas sejam capacidades plugaveis.

## Estado atual

Hoje o projeto entrega uma base funcional com:

- interface desktop usando **Fyne**;
- editor de texto com fonte monoespacada;
- abrir arquivo;
- salvar arquivo;
- executar o arquivo atual com `go run`;
- estrutura de diretorios pronta para crescer de forma escalavel.

## Objetivos do projeto

- core minimo com tudo sendo extensao ou servico plugavel;
- suporte multi-linguagem via **LSP**;
- depuracao via **DAP**;
- AST e parsing incremental com **Tree-sitter**;
- API publica estavel para plugins em Go ou WASM;
- integracao com IA para chat contextual, autocomplete e refatoracao;
- configuracao 100% por arquivos;
- atalhos estilo VS Code configuraveis;
- startup rapido e UI responsiva.

## Estrutura do projeto

```text
.
|-- cmd/
|   `-- mini-ide/        # entrypoint do binario desktop
|-- docs/                # documentacao de arquitetura e layout
|-- internal/
|   |-- ide/             # composicao da aplicacao e fluxo da UI
|   |-- runner/          # execucao local de tarefas
|   `-- workspace/       # estado do documento e operacoes de workspace
|-- pkg/
|   `-- api/             # superficie publica inicial para extensoes
`-- skill/               # skills e guias internos do projeto
```

## Como rodar

### Requisitos

- Linux com ambiente grafico;
- Go **1.24.4** ou compativel;
- dependencias nativas necessarias para apps Fyne no seu sistema.

### Baixar dependencias do projeto

```bash
go mod download
```

### Rodar em modo desenvolvimento

```bash
go run ./cmd/mini-ide
```

### Gerar o binario

```bash
mkdir -p bin
go build -o bin/mini-ide ./cmd/mini-ide
```

### Executar o binario gerado

```bash
./bin/mini-ide
```

## Como testar

### Rodar os testes unitarios

```bash
go test ./...
```

Hoje o projeto ainda tem poucos testes automatizados, mas esse e o comando padrao para executar toda a suite conforme a base crescer.

### Rodar checagem estatica

```bash
go vet ./...
```

No estado atual, `go vet` funciona como a principal verificacao estatica do projeto.

## Como buildar

### Build simples

```bash
go build ./cmd/mini-ide
```

### Build com saida organizada em `bin/`

```bash
mkdir -p bin
go build -o bin/mini-ide ./cmd/mini-ide
```

### Build de release local

```bash
mkdir -p dist
CGO_ENABLED=1 go build -ldflags="-s -w" -o dist/mini-ide ./cmd/mini-ide
```

Esse ultimo comando gera um binario menor, mais adequado para distribuicao local no Linux.

## Como gerar um atalho no Linux

O jeito mais comum de criar um atalho de aplicacao no Linux e adicionar um arquivo `.desktop` em:

```bash
~/.local/share/applications/
```

### 1. Gere o binario

```bash
mkdir -p bin
go build -o bin/mini-ide ./cmd/mini-ide
```

### 2. Crie o arquivo de atalho

Substitua `/home/seu-usuario/projetos/mini-ide` pelo caminho real do projeto:

```bash
cat > ~/.local/share/applications/mini-ide.desktop <<'EOF'
[Desktop Entry]
Version=1.0
Type=Application
Name=Mini IDE
Comment=IDE desktop em Go para Linux
Exec=/home/seu-usuario/projetos/mini-ide/bin/mini-ide
Path=/home/seu-usuario/projetos/mini-ide
Terminal=false
Categories=Development;IDE;
StartupNotify=true
Icon=accessories-text-editor
EOF
```

### 3. Dar permissao ao atalho

```bash
chmod +x ~/.local/share/applications/mini-ide.desktop
```

Depois disso, a aplicacao deve aparecer no menu de aplicativos do ambiente grafico. Se voce quiser um icone proprio no futuro, basta trocar o campo `Icon=` para apontar para um arquivo `.png` ou `.svg`.

## Como usar

Ao abrir a aplicacao, voce pode:

- criar um arquivo novo;
- abrir um arquivo existente;
- salvar o conteudo atual;
- abrir a pasta de extensoes pelo botao **Extensões** no topo do explorer;
- executar o arquivo atual pelo botao de run.

No estado atual, a execucao foi pensada para arquivos Go simples usando `go run`.

## Onde colocar extensoes

O projeto agora cria automaticamente uma pasta de extensoes no primeiro startup. O caminho padrao segue a abordagem mais pratica para Linux desktop:

```bash
~/.config/mini-ide/extensions
```

Se o ambiente nao fornecer `XDG_CONFIG_HOME`, a aplicacao faz fallback para:

```bash
./.mini-ide/extensions
```

As extensoes ficam separadas por **tipo**, começando pelos temas:

```text
~/.config/mini-ide/extensions/
`-- themes/
    |-- meu-tema/
    `-- outro-tema/
```

### Selecionar temas pela interface

Abra o botao **Extensões** no explorer lateral e escolha o tipo **Temas**. A tela lista:

- temas internos da IDE;
- temas instalados pelo usuario em `extensions/themes`;
- o tema atualmente ativo.

### Formato de um tema externo

Cada tema deve ficar em sua propria pasta com um arquivo `theme.json` compativel com o Fyne:

```text
~/.config/mini-ide/extensions/themes/meu-tema/theme.json
```

Exemplo:

```json
{
  "Colors": {
    "background": "#1e1e1e",
    "foreground": "#d4d4d4",
    "primary": "#007acc",
    "inputBackground": "#252526"
  }
}
```

**Importante:** a selecao de extensoes ja esta separada por tipo, com foco em **temas**, e a escolha do tema e salva para os proximos startups. O runtime completo de plugins ainda sera conectado a essa estrutura nas proximas etapas.

## Arquitetura

O projeto segue uma organizacao inspirada em `golang-standards/project-layout`:

- `cmd/` contem apenas os pontos de entrada;
- `internal/` guarda implementacoes privadas;
- `pkg/api` concentra a API publica que plugins poderao consumir;
- `docs/` documenta as decisoes arquiteturais.

Isso ajuda a manter o **core modular**, com interfaces pequenas e espaco claro para o futuro runtime de plugins, event bus interno e providers de IA.

## Proximos passos da arquitetura

- extrair servicos de comandos e keybindings;
- introduzir event bus interno;
- criar runtime de plugins com permissoes;
- adicionar integracao LSP/DAP;
- definir providers de IA compativeis com OpenAI, Anthropic e Ollama.
