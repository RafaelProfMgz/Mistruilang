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
			strings.Contains(strings.ToLower(it.Author), q) ||
			tagsContain(it.Tags, q) {
			out = append(out, it)
		}
	}
	return out, nil
}

func tagsContain(tags []string, query string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

func defaultItems() []Item {
	return []Item{
		{
			ID: "builtin-vscode-dark", Name: "VS Code Dark", Type: TypeTheme,
			Description: "Tema escuro inspirado no Visual Studio Code.",
			Version:     "1.0.0", Author: "Mini IDE",
		},
		{
			ID: "builtin-vscode-light", Name: "VS Code Light", Type: TypeTheme,
			Description: "Tema claro inspirado no Visual Studio Code.",
			Version:     "1.0.0", Author: "Mini IDE",
		},
		{
			ID: "builtin-zed-dark", Name: "Zed Dark", Type: TypeTheme,
			Description: "Tema escuro frio inspirado no Zed.",
			Version:     "1.0.0", Author: "Mini IDE",
		},
		{
			ID: "community-dracula", Name: "Dracula", Type: TypeTheme,
			Description: "O popular tema escuro com tons de roxo, magenta e verde.",
			Version:     "1.2.0", Author: "Comunidade",
			Tags: []string{"dark", "dracula"},
		},
		{
			ID: "community-solarized-dark", Name: "Solarized Dark", Type: TypeTheme,
			Description: "Paleta de baixo contraste, ideal para longas sessões de código.",
			Version:     "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "solarized"},
		},
		{
			ID: "community-github-dark", Name: "GitHub Dark", Type: TypeTheme,
			Description: "Inspirado na interface escura do GitHub.",
			Version:     "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "github"},
		},
		{
			ID: "community-monokai", Name: "Monokai", Type: TypeTheme,
			Description: "O clássico esquema Monokai usado em Sublime Text.",
			Version:     "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "monokai"},
		},
		{
			ID: "community-nord", Name: "Nord", Type: TypeTheme,
			Description: "Paleta ártica, azul-norte, limpa e elegante.",
			Version:     "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "nord"},
		},
		{
			ID: "community-catppuccin", Name: "Catppuccin Mocha", Type: TypeTheme,
			Description: "Tema suave e escuro com tons de lavanda e pêssego.",
			Version:     "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "catppuccin"},
		},
		{
			ID: "community-gruvbox", Name: "Gruvbox Dark", Type: TypeTheme,
			Description: "Tema retrô com tons quentes de marrom, laranja e amarelo.",
			Version:     "1.0.0", Author: "Comunidade",
			Tags: []string{"dark", "gruvbox"},
		},
		{
			ID: "plugin-prettier", Name: "Prettier Formatter", Type: TypePlugin,
			Description: "Formatador opinativo para JavaScript, TypeScript, JSON, HTML, CSS, Markdown, YAML, GraphQL, Vue e Angular.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"formatter", "html", "css", "javascript", "typescript", "json", "markdown", "yaml", "prettier"},
		},
		{
			ID: "plugin-eslint", Name: "ESLint", Type: TypePlugin,
			Description: "Lint, quick fixes e organização de código para JavaScript e TypeScript, inspirado no fluxo ESLint do VS Code.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"linter", "javascript", "typescript", "react", "vue", "eslint"},
		},
		{
			ID: "plugin-biome", Name: "Biome", Type: TypePlugin,
			Description: "Formatter e linter rápido para JavaScript, TypeScript, JSX, TSX, JSON e CSS.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"formatter", "linter", "javascript", "typescript", "json", "css", "biome"},
		},
		{
			ID: "plugin-python", Name: "Python", Type: TypePlugin,
			Description: "Suporte essencial para Python: execução, lint, IntelliSense e integração com formatadores.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"python", "language", "debug", "lint"},
		},
		{
			ID: "plugin-ruff", Name: "Ruff", Type: TypePlugin,
			Description: "Linter e formatador Python rápido, com ações de correção, organização de imports e formato compatível com Black.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"formatter", "linter", "python", "ruff", "black", "isort"},
		},
		{
			ID: "plugin-black", Name: "Black Formatter", Type: TypePlugin,
			Description: "Formatador Python opinativo baseado no Black.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"formatter", "python", "black"},
		},
		{
			ID: "plugin-go", Name: "Go", Type: TypePlugin,
			Description: "Suporte para Go com gofmt, goimports, testes, diagnostics e integração com gopls.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"go", "golang", "formatter", "gofmt", "goimports", "gopls"},
		},
		{
			ID: "plugin-rust-analyzer", Name: "rust-analyzer", Type: TypePlugin,
			Description: "Suporte Rust com rustfmt, diagnostics, navegação de código e integração com rust-analyzer.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"rust", "formatter", "rustfmt", "lsp", "rust-analyzer"},
		},
		{
			ID: "plugin-html-css", Name: "HTML CSS Support", Type: TypePlugin,
			Description: "Suporte extra para HTML e CSS, incluindo IntelliSense de classes e formatação via Prettier ou formatter nativo.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"html", "css", "formatter", "intellisense"},
		},
		{
			ID: "plugin-stylelint", Name: "Stylelint", Type: TypePlugin,
			Description: "Lint e correções para CSS, SCSS, Less e estilos em projetos frontend.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"css", "scss", "less", "linter", "stylelint"},
		},
		{
			ID: "plugin-tailwind", Name: "Tailwind CSS IntelliSense", Type: TypePlugin,
			Description: "Autocomplete, lint e hover para classes Tailwind CSS.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"tailwind", "css", "html", "intellisense"},
		},
		{
			ID: "plugin-typescript", Name: "TypeScript Tools", Type: TypePlugin,
			Description: "Ferramentas para TypeScript e TSX: organize imports, diagnostics e formatação via Prettier ou Biome.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"typescript", "javascript", "tsx", "formatter", "imports"},
		},
		{
			ID: "plugin-deno", Name: "Deno", Type: TypePlugin,
			Description: "Suporte para Deno com formatter, lint, tasks e TypeScript integrado.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"deno", "typescript", "javascript", "formatter", "linter"},
		},
		{
			ID: "plugin-svelte", Name: "Svelte", Type: TypePlugin,
			Description: "Suporte para Svelte com linguagem, diagnostics e formatação via Prettier plugin.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"svelte", "html", "css", "typescript", "formatter"},
		},
		{
			ID: "plugin-vue", Name: "Vue Official", Type: TypePlugin,
			Description: "Suporte para Vue, componentes single-file, TypeScript e formatação via Prettier.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"vue", "html", "css", "typescript", "formatter"},
		},
		{
			ID: "plugin-php-intelephense", Name: "PHP Intelephense", Type: TypePlugin,
			Description: "Suporte PHP popular com IntelliSense, diagnostics e integração com formatadores PHP.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"php", "language", "formatter", "intelephense"},
		},
		{
			ID: "plugin-csharp", Name: "C# Dev Kit", Type: TypePlugin,
			Description: "Suporte para C#/.NET com diagnostics, navegação e formatação via dotnet format.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"csharp", "dotnet", "formatter", "language"},
		},
		{
			ID: "plugin-clangd", Name: "clangd", Type: TypePlugin,
			Description: "Suporte C/C++ com clangd, clang-format, diagnostics e navegação.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"c", "cpp", "clangd", "clang-format", "formatter"},
		},
		{
			ID: "plugin-yaml", Name: "YAML", Type: TypePlugin,
			Description: "Suporte para YAML com validação de schema e formatação.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"yaml", "schema", "formatter"},
		},
		{
			ID: "plugin-sqltools", Name: "SQLTools", Type: TypePlugin,
			Description: "Ferramentas SQL para conexões, snippets e formatação de consultas.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"sql", "database", "formatter"},
		},
		{
			ID: "plugin-editorconfig", Name: "EditorConfig", Type: TypePlugin,
			Description: "Aplica configurações de indentação, charset e final de linha compartilhadas por projeto.",
			Version:     "1.0.0", Author: "Mini IDE",
			Tags: []string{"formatting", "editorconfig", "indentation"},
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
