package plugins

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type FormatCommand struct {
	Name string
	Args []string
}

func FormatterCommand(pluginID, filePath string) (FormatCommand, bool) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch pluginID {
	case "plugin-prettier", "plugin-html-css", "plugin-typescript", "plugin-vue", "plugin-svelte", "plugin-yaml":
		if oneOf(ext, ".js", ".jsx", ".ts", ".tsx", ".json", ".css", ".scss", ".less", ".html", ".md", ".yaml", ".yml", ".vue", ".svelte") {
			return FormatCommand{Name: "prettier", Args: []string{"--write", filePath}}, true
		}
	case "plugin-biome":
		if oneOf(ext, ".js", ".jsx", ".ts", ".tsx", ".json", ".css") {
			return FormatCommand{Name: "biome", Args: []string{"format", "--write", filePath}}, true
		}
	case "plugin-ruff":
		if ext == ".py" {
			return FormatCommand{Name: "ruff", Args: []string{"format", filePath}}, true
		}
	case "plugin-black":
		if ext == ".py" {
			return FormatCommand{Name: "black", Args: []string{filePath}}, true
		}
	case "plugin-go":
		if ext == ".go" {
			return FormatCommand{Name: "gofmt", Args: []string{"-w", filePath}}, true
		}
	case "plugin-rust-analyzer":
		if ext == ".rs" {
			return FormatCommand{Name: "rustfmt", Args: []string{filePath}}, true
		}
	case "plugin-clangd":
		if oneOf(ext, ".c", ".cc", ".cpp", ".cxx", ".h", ".hpp") {
			return FormatCommand{Name: "clang-format", Args: []string{"-i", filePath}}, true
		}
	}
	return FormatCommand{}, false
}

func RunFormatter(ctx context.Context, pluginID, filePath string) (string, error) {
	command, ok := FormatterCommand(pluginID, filePath)
	if !ok {
		return "", fmt.Errorf("plugin nao oferece formatter para %s", filepath.Ext(filePath))
	}
	if _, err := exec.LookPath(command.Name); err != nil {
		return "", fmt.Errorf("%s nao encontrado no PATH", command.Name)
	}

	cmd := exec.CommandContext(ctx, command.Name, command.Args...)
	cmd.Dir = filepath.Dir(filePath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s: %w", command.Name, err)
	}
	return string(out), nil
}

func oneOf(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}
