package extensions

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureCreatesExtensionsDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "extensions")
	home := NewHome(root)

	if err := home.Ensure(); err != nil {
		t.Fatalf("ensure: %v", err)
	}

	info, err := os.Stat(root)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("expected %q to be a directory", root)
	}

	themesDir := filepath.Join(root, string(TypeThemes))
	themesInfo, err := os.Stat(themesDir)
	if err != nil {
		t.Fatalf("stat themes dir: %v", err)
	}
	if !themesInfo.IsDir() {
		t.Fatalf("expected %q to be a directory", themesDir)
	}
}
