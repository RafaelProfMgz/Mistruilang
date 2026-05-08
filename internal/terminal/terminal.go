package terminal

import (
	"os"

	fyneterm "github.com/fyne-io/terminal"
)

// NewTerminal creates a real VT100/PTY terminal widget running the user's
// default shell ($SHELL, fallback /bin/bash) in workdir.
// The returned *fyneterm.Terminal implements fyne.CanvasObject — embed it
// directly in any Fyne layout.
// The shell starts in a background goroutine; errors are silently discarded
// (the widget shows blank on failure).
func NewTerminal(workdir string) *fyneterm.Terminal {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}
	_ = shell // RunLocalShell picks $SHELL automatically

	t := fyneterm.New()
	if workdir != "" {
		t.SetStartDir(workdir)
	}

	go func() {
		_ = t.RunLocalShell()
	}()

	return t
}
