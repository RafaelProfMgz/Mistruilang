package workspace

import (
	"os"
	"path/filepath"
	"sort"
)

const RootNodeID = "__workspace_root__"

type FileTree struct {
	root string
}

func NewFileTree(root string) *FileTree {
	return &FileTree{root: filepath.Clean(root)}
}

func (t *FileTree) SetRoot(root string) {
	t.root = filepath.Clean(root)
}

func (t *FileTree) Root() string {
	return t.root
}

func (t *FileTree) Children(uid string) []string {
	if t.root == "" {
		return nil
	}

	if uid == RootNodeID {
		return []string{t.root}
	}

	entries, err := os.ReadDir(uid)
	if err != nil {
		return nil
	}

	children := make([]string, 0, len(entries))
	for _, entry := range entries {
		children = append(children, filepath.Join(uid, entry.Name()))
	}

	sort.Slice(children, func(i, j int) bool {
		leftInfo, leftErr := os.Stat(children[i])
		rightInfo, rightErr := os.Stat(children[j])
		if leftErr == nil && rightErr == nil && leftInfo.IsDir() != rightInfo.IsDir() {
			return leftInfo.IsDir()
		}

		return filepath.Base(children[i]) < filepath.Base(children[j])
	})

	return children
}

func (t *FileTree) IsBranch(uid string) bool {
	if uid == RootNodeID {
		return true
	}

	info, err := os.Stat(uid)
	if err != nil {
		return false
	}

	return info.IsDir()
}

func (t *FileTree) Label(uid string) string {
	switch uid {
	case RootNodeID:
		if t.root == "" {
			return "Workspace"
		}
		return filepath.Base(t.root)
	default:
		name := filepath.Base(uid)
		if name == "" || name == "." || name == string(filepath.Separator) {
			return uid
		}
		return name
	}
}
