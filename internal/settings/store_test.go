package settings

import "testing"

func TestStoreSaveAndLoad(t *testing.T) {
	store := NewStore(t.TempDir() + "/settings.json")

	expected := Data{ThemeID: "builtin:vscode-dark", WorkspaceRoot: "/home/user/project"}
	if err := store.Save(expected); err != nil {
		t.Fatalf("save: %v", err)
	}

	actual, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if actual != expected {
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
