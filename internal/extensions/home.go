package extensions

import (
	"os"
	"path/filepath"
)

const appDirName = "mini-ide"

type Type string

const (
	TypeThemes  Type = "themes"
	TypePlugins Type = "plugins"
)

type Home struct {
	root string
}

func DefaultHome() (*Home, error) {
	configRoot, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	return NewHome(filepath.Join(configRoot, appDirName, "extensions")), nil
}

func NewHome(root string) *Home {
	return &Home{root: filepath.Clean(root)}
}

func (h *Home) Root() string {
	return h.root
}

func (h *Home) Dir(extensionType Type) string {
	return filepath.Join(h.root, string(extensionType))
}

func (h *Home) Ensure() error {
	if err := os.MkdirAll(h.root, 0o755); err != nil {
		return err
	}

	for _, extensionType := range SupportedTypes() {
		if err := os.MkdirAll(h.Dir(extensionType), 0o755); err != nil {
			return err
		}
	}

	return nil
}

func SupportedTypes() []Type {
	return []Type{TypeThemes, TypePlugins}
}

func (t Type) Label() string {
	switch t {
	case TypeThemes:
		return "Temas"
	case TypePlugins:
		return "Plugins"
	default:
		return string(t)
	}
}
