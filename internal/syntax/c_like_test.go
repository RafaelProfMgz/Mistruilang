package syntax

import "testing"

func TestGoLexerRecognizesCoreTokenTypes(t *testing.T) {
	lexer, language := LexerForPath("main.go")
	if language != "go" {
		t.Fatalf("language = %q, want go", language)
	}

	tokens := lexer.Lex("package main\n// hi\nfunc main() { x := \"ok\"; n := 42 }\n")
	seen := map[string]bool{}
	for _, tok := range tokens {
		seen[tok.Type] = true
		if tok.Value == "" || tok.End <= tok.Start {
			t.Fatalf("invalid token: %#v", tok)
		}
	}

	for _, tokenType := range []string{
		TokenKeyword,
		TokenIdentifier,
		TokenComment,
		TokenString,
		TokenNumber,
		TokenOperator,
		TokenPunctuation,
	} {
		if !seen[tokenType] {
			t.Fatalf("missing token type %q in %#v", tokenType, tokens)
		}
	}
}

func TestLexerForPathFallsBackToPlain(t *testing.T) {
	lexer, language := LexerForPath("README.md")
	if language != "plain" {
		t.Fatalf("language = %q, want plain", language)
	}
	tokens := lexer.Lex("hello")
	if len(tokens) != 1 || tokens[0].Type != TokenIdentifier {
		t.Fatalf("unexpected tokens: %#v", tokens)
	}
}
