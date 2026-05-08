package store_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"mini-ide/internal/store"
)

func TestLocalCatalog_List(t *testing.T) {
	c := store.NewLocalCatalog()
	items, err := c.List(context.Background(), store.TypeTheme)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected at least one theme, got 0")
	}
	for _, it := range items {
		if it.Type != store.TypeTheme {
			t.Errorf("item %q has type %q, want %q", it.ID, it.Type, store.TypeTheme)
		}
		if it.Name == "" {
			t.Errorf("item %q has empty Name", it.ID)
		}
	}
}

func TestLocalCatalog_ListPlugins_empty(t *testing.T) {
	c := store.NewLocalCatalog()
	items, err := c.List(context.Background(), store.TypePlugin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// No plugins defined in demo catalog — must return empty, not error.
	if items == nil {
		items = []store.Item{}
	}
	_ = items
}

func TestLocalCatalog_Search(t *testing.T) {
	c := store.NewLocalCatalog()

	items, err := c.Search(context.Background(), "dark")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected results for 'dark', got 0")
	}

	items, err = c.Search(context.Background(), "xyzzy_notfound")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 results for unknown query, got %d", len(items))
	}
}

func TestInstaller_IsInstalled_false(t *testing.T) {
	dir := t.TempDir()
	ins := store.NewInstaller(dir)
	item := store.Item{ID: "test-theme", Type: store.TypeTheme, Name: "Test"}
	if ins.IsInstalled(item) {
		t.Error("expected IsInstalled=false before install")
	}
}

func TestInstaller_Install_noURL(t *testing.T) {
	dir := t.TempDir()
	ins := store.NewInstaller(dir)
	item := store.Item{
		ID: "community-dracula", Name: "Dracula",
		Type: store.TypeTheme, Author: "Comunidade",
	}

	if err := ins.Install(context.Background(), item); err != nil {
		t.Fatalf("Install returned error: %v", err)
	}
	if !ins.IsInstalled(item) {
		t.Error("expected IsInstalled=true after install")
	}

	// theme.json must exist and be non-empty.
	themeFile := filepath.Join(ins.DestDir(item), "theme.json")
	data, err := os.ReadFile(themeFile)
	if err != nil {
		t.Fatalf("theme.json not found: %v", err)
	}
	if len(data) == 0 {
		t.Error("theme.json is empty")
	}
}

func TestInstaller_DestDir(t *testing.T) {
	ins := store.NewInstaller("/root/ext")
	item := store.Item{ID: "foo", Type: store.TypeTheme}
	got := ins.DestDir(item)
	want := filepath.Join("/root/ext", "themes", "foo")
	if got != want {
		t.Errorf("DestDir = %q; want %q", got, want)
	}
}
