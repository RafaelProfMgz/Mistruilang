package terminal_test

import (
	"testing"

	"mini-ide/internal/terminal"
)

func TestStripANSI(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain text", input: "hello", want: "hello"},
		{name: "CSI reset", input: "\x1b[0mhello", want: "hello"},
		{name: "CSI color", input: "\x1b[32mgreen\x1b[0m", want: "green"},
		{name: "bold", input: "\x1b[1mbold\x1b[0m text", want: "bold text"},
		{name: "OSC title", input: "\x1b]0;title\x07text", want: "text"},
		{name: "cursor up", input: "\x1b[2Atext", want: "text"},
		{name: "mixed", input: "\x1b[1;32mHello\x1b[0m World", want: "Hello World"},
		{name: "empty", input: "", want: ""},
		{name: "no escape", input: "no escapes here", want: "no escapes here"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := terminal.StripANSI(tc.input)
			if got != tc.want {
				t.Errorf("StripANSI(%q) = %q; want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNewTerminal_nonNil(t *testing.T) {
	// NewTerminal must return a non-nil widget without panicking.
	// We pass a valid workdir (/tmp) and immediately close it.
	term := terminal.NewTerminal("/tmp")
	if term == nil {
		t.Fatal("NewTerminal returned nil")
	}
	term.Exit()
}

