package syntax

// Token is a semantic span in source code. Start and End are byte offsets into
// the original source string.
type Token struct {
	Type  string
	Value string
	Start int
	End   int
}

const (
	TokenKeyword     = "keyword"
	TokenIdentifier  = "identifier"
	TokenString      = "string"
	TokenNumber      = "number"
	TokenComment     = "comment"
	TokenOperator    = "operator"
	TokenPunctuation = "punctuation"
)

// Lexer converts source code into semantic tokens.
type Lexer interface {
	Lex(source string) []Token
}
