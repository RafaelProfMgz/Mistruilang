package syntax

import (
	"path/filepath"
	"strings"
)

type Language struct {
	ID         string
	Names      []string
	Extensions []string
	Lexer      Lexer
}

var registry []Language

func init() {
	Register(Language{
		ID:         "go",
		Names:      []string{"go", "golang"},
		Extensions: []string{".go"},
		Lexer: NewCLikeLexer(CLikeConfig{
			Keywords: []string{
				"break", "case", "chan", "const", "continue", "default", "defer", "else",
				"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
				"map", "package", "range", "return", "select", "struct", "switch", "type",
				"var",
			},
			LineComment:  "//",
			BlockComment: [2]string{"/*", "*/"},
		}),
	})
	Register(Language{
		ID:         "javascript",
		Names:      []string{"javascript", "js", "typescript", "ts"},
		Extensions: []string{".js", ".jsx", ".ts", ".tsx"},
		Lexer: NewCLikeLexer(CLikeConfig{
			Keywords: []string{
				"async", "await", "break", "case", "catch", "class", "const", "continue",
				"default", "delete", "do", "else", "export", "extends", "finally", "for",
				"from", "function", "if", "import", "in", "instanceof", "let", "new",
				"of", "return", "static", "super", "switch", "this", "throw", "try",
				"type", "typeof", "var", "void", "while", "yield",
			},
			LineComment:  "//",
			BlockComment: [2]string{"/*", "*/"},
		}),
	})
}

func Register(language Language) {
	if language.ID == "" || language.Lexer == nil {
		return
	}
	registry = append(registry, language)
}

func LexerForPath(path string) (Lexer, string) {
	ext := strings.ToLower(filepath.Ext(path))
	for _, language := range registry {
		for _, candidate := range language.Extensions {
			if ext == candidate {
				return language.Lexer, language.ID
			}
		}
	}
	return PlainLexer{}, "plain"
}

func LexerForName(name string) (Lexer, string) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, language := range registry {
		if language.ID == name {
			return language.Lexer, language.ID
		}
		for _, candidate := range language.Names {
			if candidate == name {
				return language.Lexer, language.ID
			}
		}
	}
	return PlainLexer{}, "plain"
}

type PlainLexer struct{}

func (PlainLexer) Lex(source string) []Token {
	if source == "" {
		return nil
	}
	return []Token{{Type: TokenIdentifier, Value: source, Start: 0, End: len(source)}}
}
