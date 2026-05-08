package settings

import (
	"reflect"
	"testing"

	"mini-ide/internal/ai"
)

func TestStoreSaveAndLoad(t *testing.T) {
	store := NewStore(t.TempDir() + "/settings.json")

	expected := Data{
		ThemeID:       "builtin:vscode-dark",
		WorkspaceRoot: "/home/user/project",
		AI: ai.Settings{
			Enabled:  true,
			Provider: ai.ProviderOllama,
			Model:    "qwen2.5-coder:7b",
			BaseURL:  "http://localhost:11434",
		},
	}
	if err := store.Save(expected); err != nil {
		t.Fatalf("save: %v", err)
	}

	actual, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected settings: %#v", actual)
	}
}

func TestStoreLoadMissingFile(t *testing.T) {
	store := NewStore(t.TempDir() + "/nonexistent.json")
	data, err := store.Load()
	if err != nil {
		t.Fatalf("expected no error for missing file: %v", err)
	}
	if data.ThemeID != "" || data.WorkspaceRoot != "" {
		t.Fatalf("expected empty data, got: %#v", data)
	}
}
