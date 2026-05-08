package workspace

import "testing"

func TestWindowTitleUsesBaseTitleWithoutFile(t *testing.T) {
	session := NewSession("Mini IDE", "/tmp/workspace")

	if got := session.WindowTitle(); got != "Mini IDE" {
		t.Fatalf("expected base title, got %q", got)
	}
}

func TestWindowTitleUsesCurrentFileName(t *testing.T) {
	session := NewSession("Mini IDE", "/tmp/workspace")
	session.Open("/tmp/example/main.go")

	if got := session.WindowTitle(); got != "Mini IDE - main.go" {
		t.Fatalf("unexpected title: %q", got)
	}
}

func TestContainsRecognizesWorkspaceFiles(t *testing.T) {
	session := NewSession("Mini IDE", "/tmp/workspace")

	if !session.Contains("/tmp/workspace/pkg/main.go") {
		t.Fatal("expected file to be inside workspace")
	}

	if session.Contains("/tmp/other/main.go") {
		t.Fatal("expected file outside workspace to be rejected")
	}
}
