package themes

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"

	"mini-ide/internal/extensions"
)

const (
	BuiltinSystemID      = "builtin:system"
	BuiltinVSCodeDarkID  = "builtin:vscode-dark"
	BuiltinVSCodeLightID = "builtin:vscode-light"
	BuiltinZedDarkID     = "builtin:zed-dark"
)

type Descriptor struct {
	ID          string
	Name        string
	Description string
	Source      string
	Path        string
	Theme       fyne.Theme
}

type Catalog struct {
	home *extensions.Home
}

func NewCatalog(home *extensions.Home) *Catalog {
	return &Catalog{home: home}
}

func (c *Catalog) ThemeDir() string {
	return c.home.Dir(extensions.TypeThemes)
}

func (c *Catalog) List() ([]Descriptor, error) {
	builtins := builtinThemes()
	custom, err := c.loadCustomThemes()
	return append(builtins, custom...), err
}

func (c *Catalog) Resolve(id string) (Descriptor, error) {
	for _, descriptor := range builtinThemes() {
		if descriptor.ID == id {
			return descriptor, nil
		}
	}

	if strings.HasPrefix(id, "user:") {
		return c.loadCustomThemeByName(strings.TrimPrefix(id, "user:"))
	}

	return Descriptor{}, fmt.Errorf("theme %q not found", id)
}

func (c *Catalog) loadCustomThemes() ([]Descriptor, error) {
	entries, err := os.ReadDir(c.ThemeDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	custom := make([]Descriptor, 0, len(entries))
	var loadErrors []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		descriptor, err := c.loadCustomThemeByName(entry.Name())
		if err != nil {
			loadErrors = append(loadErrors, err)
			continue
		}
		custom = append(custom, descriptor)
	}

	sort.Slice(custom, func(i, j int) bool {
		return custom[i].Name < custom[j].Name
	})

	return custom, errors.Join(loadErrors...)
}

func (c *Catalog) loadCustomThemeByName(name string) (Descriptor, error) {
	themePath := filepath.Join(c.ThemeDir(), name, "theme.json")
	data, err := os.ReadFile(themePath)
	if err != nil {
		return Descriptor{}, err
	}

	loadedTheme, err := fynetheme.FromJSONWithFallback(string(data), fynetheme.DefaultTheme())
	if err != nil {
		return Descriptor{}, fmt.Errorf("theme %q: %w", name, err)
	}

	return Descriptor{
		ID:          "user:" + name,
		Name:        displayName(name),
		Description: "Tema carregado de " + themePath,
		Source:      "Usuário",
		Path:        filepath.Dir(themePath),
		Theme:       loadedTheme,
	}, nil
}

func builtinThemes() []Descriptor {
	return []Descriptor{
		{
			ID:          BuiltinSystemID,
			Name:        "Sistema",
			Description: "Segue o tema claro/escuro do sistema operacional.",
			Source:      "Interno",
			Theme:       fynetheme.DefaultTheme(),
		},
		{
			ID:          BuiltinVSCodeDarkID,
			Name:        "VS Code Dark",
			Description: "Tema escuro inspirado no Visual Studio Code.",
			Source:      "Interno",
			Theme:       mustPresetTheme(fynetheme.VariantDark, vscodeDarkTheme),
		},
		{
			ID:          BuiltinVSCodeLightID,
			Name:        "VS Code Light",
			Description: "Tema claro inspirado no Visual Studio Code.",
			Source:      "Interno",
			Theme:       mustPresetTheme(fynetheme.VariantLight, vscodeLightTheme),
		},
		{
			ID:          BuiltinZedDarkID,
			Name:        "Zed Dark",
			Description: "Tema escuro inspirado no Zed, com contraste mais frio.",
			Source:      "Interno",
			Theme:       mustPresetTheme(fynetheme.VariantDark, zedDarkTheme),
		},
	}
}

func displayName(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})
	for index, part := range parts {
		if part == "" {
			continue
		}
		parts[index] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

func mustPresetTheme(variant fyne.ThemeVariant, data string) fyne.Theme {
	loadedTheme, err := fynetheme.FromJSONWithFallback(data, fynetheme.DefaultTheme())
	if err != nil {
		panic(err)
	}

	return &forcedVariant{Theme: loadedTheme, variant: variant}
}

type forcedVariant struct {
	fyne.Theme
	variant fyne.ThemeVariant
}

func (f *forcedVariant) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return f.Theme.Color(name, f.variant)
}

const vscodeDarkTheme = `{
  "Colors": {
    "background": "#1e1e1e",
    "button": "#252526",
    "disabledButton": "#2d2d30",
    "foreground": "#d4d4d4",
    "inputBackground": "#252526",
    "inputBorder": "#3c3c3c",
    "headerBackground": "#252526",
    "menuBackground": "#252526",
    "overlayBackground": "#252526",
    "hover": "#2a2d2e",
    "primary": "#007acc",
    "focus": "#094771",
    "selection": "#264f78",
    "separator": "#333333",
    "scrollBar": "#4f4f4f",
    "scrollBarBackground": "#1e1e1e",
    "placeholder": "#858585"
  }
}`

const vscodeLightTheme = `{
  "Colors": {
    "background": "#ffffff",
    "button": "#f3f3f3",
    "disabledButton": "#e5e5e5",
    "foreground": "#333333",
    "inputBackground": "#ffffff",
    "inputBorder": "#cecece",
    "headerBackground": "#f3f3f3",
    "menuBackground": "#ffffff",
    "overlayBackground": "#ffffff",
    "hover": "#e8f2ff",
    "primary": "#005fb8",
    "focus": "#9cdcfe",
    "selection": "#add6ff",
    "separator": "#e5e5e5",
    "scrollBar": "#c8c8c8",
    "scrollBarBackground": "#f7f7f7",
    "placeholder": "#6b6b6b"
  }
}`

const zedDarkTheme = `{
  "Colors": {
    "background": "#0f1723",
    "button": "#182230",
    "disabledButton": "#1f2937",
    "foreground": "#dce3ea",
    "inputBackground": "#111827",
    "inputBorder": "#263345",
    "headerBackground": "#111827",
    "menuBackground": "#111827",
    "overlayBackground": "#111827",
    "hover": "#1d2938",
    "primary": "#4ea1ff",
    "focus": "#1d4ed8",
    "selection": "#173b66",
    "separator": "#223043",
    "scrollBar": "#314256",
    "scrollBarBackground": "#0f1723",
    "placeholder": "#7c8ca1"
  }
}`
