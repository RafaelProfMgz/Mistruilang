# Workflow: como criar ou alterar uma feature

Este guia descreve o fluxo obrigatorio para toda nova feature ou correcao no Mini IDE.

## Passo a passo

### 1. Planejamento

- Explicar como a feature se encaixa no core modular.
- Definir a interface Go publica minima necessaria.
- Identificar se ela deve viver em `internal/` (privado) ou `pkg/api/` (extensoes).

### 2. Implementacao

- Criar ou alterar o pacote relevante em `internal/<subpacote>/`.
- Usar goroutines/channels para qualquer operacao que possa bloquear a UI.
- Expor apenas o necessario; o resto fica privado.

### 3. Testes unitarios (obrigatorio antes de finalizar)

- Criar `<arquivo>_test.go` no mesmo pacote.
- Cobrir: caminho feliz, casos de borda, erro esperado.
- Rodar:

```bash
go test ./...
```

Zero falhas sao aceitas.

### 4. Build e vet (obrigatorio antes de finalizar)

```bash
go build ./...
go vet ./...
```

Corrigir qualquer erro ou aviso antes de prosseguir.

### 5. Atualizar documentacao (`docs/`)

- Se nova interface ou abstracao: atualizar `docs/architecture.md`.
- Se nova pasta ou modulo: atualizar `docs/project-layout.md`.
- Outros documentos conforme o contexto.

### 6. Atualizar skills (`skill/`)

- Se o padrao for reutilizavel: criar `skill/<nome>.md`.
- Se o fluxo de uma skill existente mudou: atualizar o arquivo relevante.
- Sempre atualizar `skill/projeto-base.md` (checklist de features implementadas).

## Quando atualizar `docs/` vs `skill/`

| Conteudo                               | Vai para         |
|----------------------------------------|------------------|
| Decisao arquitetural, interface publica | `docs/`          |
| Passo a passo repetivel, padrao de uso | `skill/`         |
| Regras obrigatorias do projeto         | `CLAUDE.MD`      |

## Exemplo de nova feature: provider de IA

1. Criar `internal/ai/provider.go` com interface `Provider`.
2. Criar `internal/ai/openai.go` implementando `Provider` para OpenAI.
3. Criar `internal/ai/provider_test.go` com mock e casos de borda.
4. Rodar `go test ./... && go build ./... && go vet ./...`.
5. Atualizar `docs/architecture.md` com a interface `Provider`.
6. Criar `skill/ai-provider.md` com como implementar um novo provider.
