package store

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Installer downloads and installs extension items into the extensions directory.
type Installer struct {
	extensionsRoot string
	client         *http.Client
}

// NewInstaller creates an Installer that places extensions under extensionsRoot.
func NewInstaller(extensionsRoot string) *Installer {
	return &Installer{
		extensionsRoot: extensionsRoot,
		client:         &http.Client{Timeout: 30 * time.Second},
	}
}

// DestDir returns the expected on-disk directory for item.
func (i *Installer) DestDir(item Item) string {
	return filepath.Join(i.extensionsRoot, string(item.Type)+"s", item.ID)
}

// IsInstalled reports whether item already exists on disk.
func (i *Installer) IsInstalled(item Item) bool {
	_, err := os.Stat(i.DestDir(item))
	return err == nil
}

// Install downloads and extracts item. For items with no DownloadURL it writes
// a starter manifest so the catalog can mark it as installed immediately.
func (i *Installer) Install(ctx context.Context, item Item) error {
	dest := i.DestDir(item)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fmt.Errorf("install: mkdir: %w", err)
	}

	if item.DownloadURL == "" {
		if item.Type == TypePlugin {
			return i.writeStarterPlugin(dest, item)
		}
		return i.writeStarterTheme(dest, item)
	}

	return i.downloadAndExtract(ctx, dest, item.DownloadURL)
}

// writeStarterTheme creates a minimal theme.json for community themes that
// don't have a download URL yet (demo/placeholder behaviour).
func (i *Installer) writeStarterTheme(dest string, item Item) error {
	palette := themeColorsByID(item.ID)
	themeData := map[string]any{
		"Name":   item.Name,
		"Colors": palette,
	}
	data, err := json.MarshalIndent(themeData, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "theme.json"), data, 0o644)
}

func (i *Installer) writeStarterPlugin(dest string, item Item) error {
	pluginData := map[string]any{
		"id":          item.ID,
		"name":        item.Name,
		"version":     item.Version,
		"author":      item.Author,
		"description": item.Description,
		"tags":        item.Tags,
		"status":      "installed-placeholder",
	}
	data, err := json.MarshalIndent(pluginData, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "plugin.json"), data, 0o644)
}

func (i *Installer) downloadAndExtract(ctx context.Context, dest, rawURL string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("install: build request: %w", err)
	}
	resp, err := i.client.Do(req)
	if err != nil {
		return fmt.Errorf("install: download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("install: server returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("install: read body: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return fmt.Errorf("install: not a zip archive: %w", err)
	}

	for _, f := range zr.File {
		if err := extractZipEntry(dest, f); err != nil {
			return err
		}
	}
	return nil
}

func extractZipEntry(dest string, f *zip.File) error {
	rel := filepath.FromSlash(f.Name)
	target := filepath.Join(dest, rel)

	// Guard against zip-slip path traversal.
	if !strings.HasPrefix(
		filepath.Clean(target)+string(os.PathSeparator),
		filepath.Clean(dest)+string(os.PathSeparator),
	) {
		return fmt.Errorf("install: path traversal detected: %s", f.Name)
	}

	if f.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o755)
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, rc)
	return err
}

// themeColorsByID returns a reasonable dark palette for community themes.
func themeColorsByID(id string) map[string]string {
	palettes := map[string]map[string]string{
		"community-dracula": {
			"background": "#282a36", "foreground": "#f8f8f2",
			"primary": "#bd93f9", "button": "#44475a",
			"inputBackground": "#44475a", "hover": "#6272a4",
			"selection": "#44475a", "placeholder": "#6272a4",
			"scrollBar": "#6272a4", "separator": "#44475a",
		},
		"community-solarized-dark": {
			"background": "#002b36", "foreground": "#839496",
			"primary": "#268bd2", "button": "#073642",
			"inputBackground": "#073642", "hover": "#586e75",
			"selection": "#073642", "placeholder": "#657b83",
			"scrollBar": "#586e75", "separator": "#073642",
		},
		"community-github-dark": {
			"background": "#0d1117", "foreground": "#c9d1d9",
			"primary": "#58a6ff", "button": "#21262d",
			"inputBackground": "#161b22", "hover": "#30363d",
			"selection": "#1f6feb", "placeholder": "#484f58",
			"scrollBar": "#30363d", "separator": "#21262d",
		},
		"community-monokai": {
			"background": "#272822", "foreground": "#f8f8f2",
			"primary": "#a6e22e", "button": "#3e3d32",
			"inputBackground": "#3e3d32", "hover": "#49483e",
			"selection": "#49483e", "placeholder": "#75715e",
			"scrollBar": "#75715e", "separator": "#3e3d32",
		},
		"community-nord": {
			"background": "#2e3440", "foreground": "#d8dee9",
			"primary": "#88c0d0", "button": "#3b4252",
			"inputBackground": "#3b4252", "hover": "#434c5e",
			"selection": "#4c566a", "placeholder": "#4c566a",
			"scrollBar": "#4c566a", "separator": "#3b4252",
		},
		"community-catppuccin": {
			"background": "#1e1e2e", "foreground": "#cdd6f4",
			"primary": "#cba6f7", "button": "#313244",
			"inputBackground": "#313244", "hover": "#45475a",
			"selection": "#45475a", "placeholder": "#6c7086",
			"scrollBar": "#6c7086", "separator": "#313244",
		},
		"community-gruvbox": {
			"background": "#282828", "foreground": "#ebdbb2",
			"primary": "#fabd2f", "button": "#3c3836",
			"inputBackground": "#3c3836", "hover": "#504945",
			"selection": "#504945", "placeholder": "#928374",
			"scrollBar": "#928374", "separator": "#3c3836",
		},
	}

	if p, ok := palettes[id]; ok {
		return p
	}

	// Generic dark fallback.
	return map[string]string{
		"background": "#1e1e1e", "foreground": "#d4d4d4",
		"primary": "#007acc", "button": "#252526",
		"inputBackground": "#252526", "hover": "#2a2d2e",
		"selection": "#264f78", "placeholder": "#858585",
		"scrollBar": "#4f4f4f", "separator": "#333333",
	}
}
