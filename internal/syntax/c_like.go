package syntax

import (
	"unicode"
	"unicode/utf8"
)

type CLikeConfig struct {
	Keywords     []string
	LineComment  string
	BlockComment [2]string
}

type CLikeLexer struct {
	keywords     map[string]struct{}
	lineComment  string
	blockComment [2]string
}

func NewCLikeLexer(config CLikeConfig) *CLikeLexer {
	keywords := make(map[string]struct{}, len(config.Keywords))
	for _, keyword := range config.Keywords {
		keywords[keyword] = struct{}{}
	}
	return &CLikeLexer{
		keywords:     keywords,
		lineComment:  config.LineComment,
		blockComment: config.BlockComment,
	}
}

func (l *CLikeLexer) Lex(source string) []Token {
	tokens := make([]Token, 0, len(source)/4)
	for i := 0; i < len(source); {
		r, width := runeAt(source, i)
		if unicode.IsSpace(r) {
			i += width
			continue
		}

		if l.lineComment != "" && hasPrefixAt(source, i, l.lineComment) {
			start := i
			i += len(l.lineComment)
			for i < len(source) && source[i] != '\n' {
				_, w := runeAt(source, i)
				i += w
			}
			tokens = append(tokens, token(TokenComment, source, start, i))
			continue
		}

		if l.blockComment[0] != "" && hasPrefixAt(source, i, l.blockComment[0]) {
			start := i
			i += len(l.blockComment[0])
			for i < len(source) && !hasPrefixAt(source, i, l.blockComment[1]) {
				_, w := runeAt(source, i)
				i += w
			}
			if i < len(source) {
				i += len(l.blockComment[1])
			}
			tokens = append(tokens, token(TokenComment, source, start, i))
			continue
		}

		if r == '"' || r == '\'' || r == '`' {
			start := i
			quote := r
			i += width
			for i < len(source) {
				next, w := runeAt(source, i)
				i += w
				if quote != '`' && next == '\\' && i < len(source) {
					_, escapedWidth := runeAt(source, i)
					i += escapedWidth
					continue
				}
				if next == quote {
					break
				}
			}
			tokens = append(tokens, token(TokenString, source, start, i))
			continue
		}

		if unicode.IsDigit(r) {
			start := i
			i += width
			for i < len(source) {
				next, w := runeAt(source, i)
				if !(unicode.IsDigit(next) || unicode.IsLetter(next) || next == '_' || next == '.') {
					break
				}
				i += w
			}
			tokens = append(tokens, token(TokenNumber, source, start, i))
			continue
		}

		if isIdentifierStart(r) {
			start := i
			i += width
			for i < len(source) {
				next, w := runeAt(source, i)
				if !isIdentifierPart(next) {
					break
				}
				i += w
			}
			tokenType := TokenIdentifier
			if _, ok := l.keywords[source[start:i]]; ok {
				tokenType = TokenKeyword
			}
			tokens = append(tokens, token(tokenType, source, start, i))
			continue
		}

		if isOperatorRune(r) {
			start := i
			i += width
			for i < len(source) {
				next, w := runeAt(source, i)
				if !isOperatorRune(next) {
					break
				}
				i += w
			}
			tokens = append(tokens, token(TokenOperator, source, start, i))
			continue
		}

		tokens = append(tokens, token(TokenPunctuation, source, i, i+width))
		i += width
	}
	return tokens
}

func token(tokenType, source string, start, end int) Token {
	return Token{Type: tokenType, Value: source[start:end], Start: start, End: end}
}

func runeAt(source string, index int) (rune, int) {
	r, width := utf8.DecodeRuneInString(source[index:])
	if r == utf8.RuneError && width == 0 {
		return rune(source[index]), 1
	}
	return r, width
}

func hasPrefixAt(source string, index int, prefix string) bool {
	return index+len(prefix) <= len(source) && source[index:index+len(prefix)] == prefix
}

func isIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentifierPart(r rune) bool {
	return isIdentifierStart(r) || unicode.IsDigit(r)
}

func isOperatorRune(r rune) bool {
	switch r {
	case '+', '-', '*', '/', '%', '=', '!', '<', '>', '&', '|', '^', '~', ':':
		return true
	default:
		return false
	}
}
