# Projeto base

## Objetivo

Construir uma IDE Linux em Go com core minimo, extensibilidade agressiva por plugins e integracao nativa com IA.

## Regras de projeto

- preferir interfaces pequenas e composicao;
- manter configuracao orientada a arquivos;
- nao bloquear o processo principal;
- tratar LSP, DAP, IA e temas como capacidades plugaveis;
- preservar uma API publica estavel para plugins Go ou WASM.

## Fluxo obrigatorio antes de finalizar qualquer task

1. Criar ou atualizar testes unitarios cobrindo o comportamento implementado.
2. Rodar `go test ./...` — zero falhas permitidas.
3. Rodar `go build ./...` — zero erros de compilacao.
4. Rodar `go vet ./...` — corrigir todos os avisos.
5. Atualizar o arquivo relevante em `docs/` (arquitetura, layout, decisoes).
6. Criar ou atualizar o arquivo relevante em `skill/` (padroes, fluxos repetíveis).

**Nao fechar a task sem os 6 passos acima executados com sucesso.**

## Checklist para novas features

1. explicar como a feature se encaixa no core modular;
2. definir ou reaproveitar uma interface Go pequena;
3. indicar como plugins estendem a feature;
4. mapear pontos de integracao com IA;
5. registrar trade-offs de performance, seguranca e manutencao.

## Features implementadas

- [x] Layout de projeto Go escalavel (golang-standards/project-layout)
- [x] README com instrucoes de run/test/build/shortcut
- [x] File explorer lateral aberto por padrao (estilo VS Code/Zed)
- [x] Pasta de extensoes do usuario com XDG path e subdirs tipados
- [x] Gerenciador de extensoes por tipo (janela separada)
- [x] Catalogo de temas: 4 built-in + temas do usuario via JSON
- [x] Persistencia de preferencias em settings.json (ThemeID + WorkspaceRoot)
- [x] Terminal PTY embutido (`internal/terminal/`) com widget Fyne, ANSI strip, múltiplas abas
- [x] Shell do sistema (`$SHELL`) usado por padrão, fallback `/bin/bash`
- [x] Botão "+ Terminal" no painel inferior cria nova aba de shell
- [x] Loja de extensões (`internal/store/`) com `LocalCatalog`, `RemoteCatalog` (fallback) e `Installer`
- [x] Janela da loja: sidebar de tipos, busca, lista, painel de detalhes, botão Instalar
- [x] Temas instalados pela loja ficam em `~/.config/mini-ide/extensions/themes/<id>/theme.json`
- [x] Toolbar minimalista: toggle sidebar | novo | salvar | executar | ... | extensões | settings
- [x] Sidebar colapsável via Ctrl+B e botão na toolbar (container.NewMax + Split.Offset = 0)
- [x] Workspace lembrado entre sessões (WorkspaceRoot em settings.json)
- [x] Atalhos VS Code: Ctrl+N Novo, Ctrl+S Salvar, Ctrl+R Executar, Ctrl+B Sidebar, Ctrl+O Arquivo, Ctrl+⇧+O Pasta, Ctrl+⇧+T Novo Terminal
- [x] Status bar removida; atalhos futuros em tela de configurações
- [x] Activity bar esquerda (VS Code style): Explorer, Extensões, Settings
- [x] Botão "+" de terminal pequeno e discreto (ícone só, sem texto, lado direito do painel)
- [x] Split editor horizontal via botão (ViewRestoreIcon) + Ctrl+⇧+\ (dois editores lado a lado)
- [x] Editor header: arquivo aberto à esq, ações (new/save/run/split) à dir — layout tipo Zed
- [x] Git panel no sidebar: branch atual, lista de alterados, Stage All, Commit, Push, Pull
- [x] Botão Git (⎇ HistoryIcon) na activity bar — mesmo toggle do Explorer (clique abre/fecha)
- [x] File tree com badges M/U/A/D via gitStatusCache (goroutine assíncrona)
- [x] loadGitStatus() chamado no startup e ao mudar workspace
- [x] buildNoGitPanel() oferece "git init" quando pasta não é repositório
- [x] sidebar multi-view: hideSidebar/showSidebarView/updateActivityBar
