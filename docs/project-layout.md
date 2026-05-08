# Project layout

Este projeto agora segue uma versao enxuta da ideia de `golang-standards/project-layout`, focada no que ja existe e no que a IDE vai precisar conforme crescer.

## Estrutura

```text
.
|-- cmd/
|   `-- mini-ide/        # entrypoint do binario desktop
|-- docs/                # documentacao de arquitetura e layout
|-- internal/
|   |-- extensions/      # descoberta e diretório local de extensões
|   |-- ide/             # composicao da aplicacao Fyne e fluxo da UI
|   |-- runner/          # execucao isolada de tarefas locais
|   |-- settings/        # persistencia simples das preferencias do usuario
|   |-- themes/          # catalogo e resolucao de temas internos e externos
|   `-- workspace/       # estado do documento e operacoes de workspace
|-- pkg/
|   `-- api/             # API publica e estavel para extensoes
`-- skill/               # skills e guias reutilizaveis do projeto
```

## Como isso se encaixa no core modular

- `cmd/mini-ide`: sobe apenas o host da aplicacao.
- `internal/extensions`: concentra a localizacao e preparacao do diretório de extensões do usuario.
- `internal/ide`: orquestra componentes internos sem expor detalhes para fora do modulo.
- `internal/settings`: salva preferências leves, como o tema selecionado.
- `internal/themes`: resolve temas internos e packs instalados pelo usuario.
- `internal/workspace` e `internal/runner`: servicos pequenos, reaproveitaveis e testaveis.
- `pkg/api`: superficie publica para plugins e futuras integracoes externas.

## Trade-offs

- **Pro**: separa claramente codigo privado de API publica desde cedo.
- **Pro**: facilita crescer para multiplos binarios, por exemplo `cmd/plugin-host`.
- **Contra**: adiciona mais diretorios antes de haver muitos componentes reais.
- **Contra**: uma API publica em `pkg/` precisa evoluir com disciplina para nao quebrar extensoes.
