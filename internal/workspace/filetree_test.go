package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileTreeChildrenSortsDirectoriesBeforeFiles(t *testing.T) {
	root := t.TempDir()
	dirPath := filepath.Join(root, "b-dir")
	filePath := filepath.Join(root, "a-file.go")

	if err := os.Mkdir(dirPath, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filePath, []byte("package main"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	tree := NewFileTree(root)
	children := tree.Children(root)

	if len(children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(children))
	}

	if children[0] != dirPath {
		t.Fatalf("expected directory first, got %q", children[0])
	}
	if children[1] != filePath {
		t.Fatalf("expected file second, got %q", children[1])
	}
}

func TestFileTreeRootNodeReturnsWorkspaceRoot(t *testing.T) {
	root := t.TempDir()
	tree := NewFileTree(root)

	children := tree.Children(RootNodeID)
	if len(children) != 1 || children[0] != root {
		t.Fatalf("unexpected root children: %#v", children)
	}
}
