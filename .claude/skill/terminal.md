# Skill: Terminal PTY integrado

## O que é

Um terminal real VT100/PTY embutido no painel inferior da IDE, como o do Zed.
Usa `github.com/fyne-io/terminal` — suporte completo a cores ANSI 256, cursor, vim, htop, etc.

## Pacotes envolvidos

| Pacote | Responsabilidade |
|---|---|
| `internal/terminal/terminal.go` | Wrapper: `NewTerminal(workdir)` cria `*fyneterm.Terminal` com `RunLocalShell()` |
| `internal/terminal/ansi.go` | `StripANSI()` para limpar output do Console |
| `internal/ide/app.go` | Gerencia `[]*fyneterm.Terminal`; painel inferior com 3 abas |

## Painel inferior — 3 abas fixas

```
[ terminal 1 ] [ Console ] [ Problemas ]    [+ Terminal]
┌──────────────────────────────────────────────────────┐
│ terminal real aqui (VT100, cores, vim, htop...)      │
└──────────────────────────────────────────────────────┘
```

- **terminal N** — processo PTY real (shell do sistema)
- **Console** — saída de `go run` / executar arquivo
- **Problemas** — diagnósticos LSP (placeholder)
- **+ Terminal** — abre nova aba de shell

## Como o shell é determinado

`github.com/fyne-io/terminal` usa `RunLocalShell()` que detecta `$SHELL` automaticamente.
O método `SetStartDir(workdir)` define o diretório inicial.

## Criar terminal no código

```go
t := fyneterm.New()
t.SetStartDir("/meu/projeto")
go func() { _ = t.RunLocalShell() }()
// t é um fyne.CanvasObject — use diretamente no layout
tab := container.NewTabItem("terminal 1", t)
```

## Extensibilidade

Plugins podem adicionar processos ao terminal via `t.RunWithConnection(in, out)`.


## O que é

Um terminal real (PTY) embutido no painel inferior da IDE, como o do Zed.
Usa o shell padrão do sistema (`$SHELL`, fallback `/bin/bash`).

## Pacotes envolvidos

| Pacote | Responsabilidade |
|---|---|
| `internal/terminal/pty.go` | Wraps `creack/pty`: inicia o processo shell, lê/escreve via PTY |
| `internal/terminal/ansi.go` | Remove ANSI escape codes para exibição em widget de texto |
| `internal/terminal/widget.go` | Widget Fyne: display (Entry desabilitado) + campo de input |
| `internal/ide/app.go` | Gerencia lista de `*terminal.Widget` e `*terminal.PTY` no bottom panel |

## Como criar um novo terminal no app

```go
// Chamado quando o usuário clica "+ Terminal"
func (a *App) addTerminal() error {
    p, err := terminal.New(os.Getenv("SHELL"), workdir)
    w := terminal.NewWidget(p)
    tab := container.NewTabItem("shell N", w.UI)
    a.bottomTabs.Append(tab)
    return nil
}
```

## Layout no app

```
VSplit(
  editorPanel,
  BorderLayout(
    bottomTabs (AppTabs: Console | shell 1 | shell 2),
    right: "+ Terminal" button,
  )
)
```

## Como o shell é determinado

1. `os.Getenv("SHELL")` — shell do usuário logado
2. Se vazio: `/bin/bash`

Pode ser sobrescrito via `settings.json` no futuro (campo `Shell`).

## Limitações atuais

- ANSI stripping: cores e posicionamento de cursor são removidos (display plano).
- Não suporta `vim` interativo, `htop`, etc. dentro do widget.
- Para uso avançado, o usuário deve usar um terminal externo.

## Extensibilidade

Plugins podem adicionar uma aba ao `bottomTabs` via futura API pública em `pkg/api`.
