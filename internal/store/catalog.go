package store

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Type is the category of an extension.
type Type string

const (
	TypeTheme  Type = "theme"
	TypePlugin Type = "plugin"
)

// Item is an installable extension available in the store.
type Item struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Type        Type     `json:"type"`
	Description string   `json:"description"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	DownloadURL string   `json:"download_url"`
	Tags        []string `json:"tags,omitempty"`
}

// Catalog is the interface for listing and searching store items.
type Catalog interface {
	List(ctx context.Context, t Type) ([]Item, error)
	Search(ctx context.Context, query string) ([]Item, error)
}

// ── Local catalog ─────────────────────────────────────────────────────────────

// LocalCatalog provides a static list of built-in and community extensions.
type LocalCatalog struct{ items []Item }

// NewLocalCatalog returns a LocalCatalog with built-in + demo community items.
func NewLocalCatalog() *LocalCatalog {
	return &LocalCatalog{items: defaultItems()}
}

func (c *LocalCatalog) List(_ context.Context, t Type) ([]Item, error) {
	var out []Item
	for _, it := range c.items {
		if it.Type == t {
			out = append(out, it)
		}
	}
	return out, nil
}

func (c *LocalCatalog) Search(_ context.Context, query string) ([]Item, error) {
	q := strings.ToLower(query)
	var out []Item
	for _, it := range c.items {
		if strings.Contains(strings.ToLower(it.Name), q) ||
			strings.Contains(strings.ToLower(it.Description), q) ||
			strings.Contains(strings.ToLower(it.Author), q) {
			out = append(out, it)
		}
	}
	return out, nil
}

func defaultItems() []Item {
	return []Item{
		{
			ID: "builtin-vscode-dark", Name: "VS Code Dark", Type: TypeTheme,
			Description: "Tema escuro inspirado no Visual Studio Code.",
			Version: "1.0.0", Author: "Mini IDE",
		},
		{
			ID: "builtin-vscode-light", Name: "VS Code Light", Type: TypeTheme,
			Description: "Tema claro inspirado no Visual Studio Code.",
			Version: "1.0.0", Author: "Mini IDE",
		},
		{
			ID: "builtin-zed-dark", Name: "Zed Dark", Type: TypeTheme,
			Description: "Tema escuro frio inspirado no Zed.",
			Version: "1.0.0", Author: "Mini IDE",
		},
		{
			ID: "community-dracula", Name: "Dracula", Type: TypeTheme,
			Description: "O popular tema escuro com tons de roxo, magenta e verde.",
			Version: "1.2.0", Author: "Comunidade",
			Tags: []string{"dark", "dracula"},
		},
		{
			ID: "community-solarized-dark", Name: "Solarized Dark", Type: TypeTheme,
			Description: "Paleta de baixo contraste, ideal para longas sessões de código.",
			Version: "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "solarized"},
		},
		{
			ID: "community-github-dark", Name: "GitHub Dark", Type: TypeTheme,
			Description: "Inspirado na interface escura do GitHub.",
			Version: "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "github"},
		},
		{
			ID: "community-monokai", Name: "Monokai", Type: TypeTheme,
			Description: "O clássico esquema Monokai usado em Sublime Text.",
			Version: "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "monokai"},
		},
		{
			ID: "community-nord", Name: "Nord", Type: TypeTheme,
			Description: "Paleta ártica, azul-norte, limpa e elegante.",
			Version: "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "nord"},
		},
		{
			ID: "community-catppuccin", Name: "Catppuccin Mocha", Type: TypeTheme,
			Description: "Tema suave e escuro com tons de lavanda e pêssego.",
			Version: "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "catppuccin"},
		},
		{
			ID: "community-gruvbox", Name: "Gruvbox Dark", Type: TypeTheme,
			Description: "Tema retrô com tons quentes de marrom, laranja e amarelo.",
			Version: "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "gruvbox"},
		},
	}
}

// ── Remote catalog ────────────────────────────────────────────────────────────

// RemoteCatalog fetches items from a JSON API and falls back to a local catalog
// when the remote is unavailable.
type RemoteCatalog struct {
	baseURL  string
	client   *http.Client
	fallback Catalog
}

// NewRemoteCatalog creates a RemoteCatalog. On any network error it delegates
// to fallback transparently.
func NewRemoteCatalog(baseURL string, fallback Catalog) *RemoteCatalog {
	return &RemoteCatalog{
		baseURL:  baseURL,
		client:   &http.Client{Timeout: 10 * time.Second},
		fallback: fallback,
	}
}

func (r *RemoteCatalog) List(ctx context.Context, t Type) ([]Item, error) {
	u := fmt.Sprintf("%s/extensions?type=%s", r.baseURL, t)
	items, err := r.fetchJSON(ctx, u)
	if err != nil {
		return r.fallback.List(ctx, t)
	}
	return items, nil
}

func (r *RemoteCatalog) Search(ctx context.Context, query string) ([]Item, error) {
	u := fmt.Sprintf("%s/extensions/search?q=%s", r.baseURL, url.QueryEscape(query))
	items, err := r.fetchJSON(ctx, u)
	if err != nil {
		return r.fallback.Search(ctx, query)
	}
	return items, nil
}

func (r *RemoteCatalog) fetchJSON(ctx context.Context, rawURL string) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog: HTTP %d", resp.StatusCode)
	}
	var items []Item
	return items, json.NewDecoder(resp.Body).Decode(&items)
}
