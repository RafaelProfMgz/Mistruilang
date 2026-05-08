# Regras obrigatórias do projeto Mini IDE

## Comportamento obrigatório a cada task

Toda alteração de código, por menor que seja, deve seguir este fluxo antes de ser considerada concluída:

1. **Testes unitários:** criar ou atualizar testes unitários cobrindo o comportamento implementado.
2. **Testes passando:** rodar `go test ./...` e garantir que todos passam (zero falhas).
3. **Build passando:** rodar `go build ./...` e garantir que compila sem erros.
4. **Vet passando:** rodar `go vet ./...` e corrigir qualquer aviso.

**Não finalizar uma task sem os 4 passos acima executados com sucesso.**

## Atualização obrigatória de docs e skills

A cada alteração significativa de código ou arquitetura:

- Atualizar o arquivo relevante em **`docs/`** (arquitetura, layout, decisões).
- Criar ou atualizar o arquivo relevante em **`skill/`** (guias de padrão, fluxos repetíveis).
- Se uma nova abstração ou interface for criada, ela vai para `docs/architecture.md`.
- Se um fluxo repetível for identificado, ele vai para `skill/<nome>.md`.

## Regras de arquitetura

- Preferir interfaces pequenas e composição sobre herança.
- Manter configuração orientada a arquivos (JSON/TOML/YAML).
- Nunca bloquear o processo principal: workers isolados por goroutine/channel.
- LSP, DAP, IA, temas e plugins são capacidades; o core não conhece implementações.
- `pkg/api` é a superfície pública estável para extensões: evoluir com disciplina.
- `internal/` guarda implementações privadas que podem mudar livremente.

## Regras de extensões

- Extensões ficam em `~/.config/mini-ide/extensions/<tipo>/<nome>/`.
- Cada tipo de extensão tem sua própria pasta: `themes/`, (futuros: `lsp/`, `ai-providers/`).
- O catálogo de cada tipo vive em `internal/<tipo>/`.
- Preferências persistidas em `~/.config/mini-ide/settings.json`.

## Stack e plataforma

- **Linguagem:** Go 1.24+
- **UI:** Fyne v2
- **Alvo:** Linux desktop
- **Protocolos futuros:** LSP, DAP
- **Parsing:** Tree-sitter
- **IA:** OpenAI, Anthropic, Ollama (local)
