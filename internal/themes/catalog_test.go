package themes

import (
	"os"
	"path/filepath"
	"testing"

	"mini-ide/internal/extensions"
)

func TestCatalogListsBuiltinThemes(t *testing.T) {
	home := extensions.NewHome(filepath.Join(t.TempDir(), "extensions"))
	if err := home.Ensure(); err != nil {
		t.Fatalf("ensure: %v", err)
	}

	catalog := NewCatalog(home)
	descriptors, err := catalog.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(descriptors) < 4 {
		t.Fatalf("expected builtin themes, got %d", len(descriptors))
	}
}

func TestCatalogLoadsUserTheme(t *testing.T) {
	home := extensions.NewHome(filepath.Join(t.TempDir(), "extensions"))
	if err := home.Ensure(); err != nil {
		t.Fatalf("ensure: %v", err)
	}

	themeDir := filepath.Join(home.Dir(extensions.TypeThemes), "my-theme")
	if err := os.MkdirAll(themeDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(themeDir, "theme.json"), []byte(`{"Colors":{"background":"#101010"}}`), 0o644); err != nil {
		t.Fatalf("write theme: %v", err)
	}

	catalog := NewCatalog(home)
	descriptor, err := catalog.Resolve("user:my-theme")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if descriptor.Name != "My Theme" {
		t.Fatalf("unexpected theme name: %q", descriptor.Name)
	}
}
