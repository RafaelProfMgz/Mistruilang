package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogList(t *testing.T) {
	root := t.TempDir()
	pluginDir := filepath.Join(root, "plugin-prettier")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.json"), []byte(`{"id":"plugin-prettier","name":"Prettier Formatter"}`), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	descriptors, err := NewCatalog(root).List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(descriptors) != 1 {
		t.Fatalf("len = %d, want 1", len(descriptors))
	}
	if descriptors[0].Name != "Prettier Formatter" {
		t.Fatalf("name = %q", descriptors[0].Name)
	}
	if descriptors[0].Path == "" {
		t.Fatal("expected path")
	}
}
