package terminal

import "regexp"

// ansiEscape matches common ANSI/VT100 escape sequences and control codes.
var ansiEscape = regexp.MustCompile(
	`\x1b` +
		`(?:` +
		`\[[0-9;?]*[a-zA-Z]` + // CSI: ESC [ ... letter
		`|\][^\x07\x1b]*(?:\x07|\x1b\\)` + // OSC: ESC ] ... BEL|ST
		`|[()][0-9A-Za-z]` + // Character-set designations
		`|[^[\]()][0-9;]*` + // Other 2-char sequences
		`)`,
)

// StripANSI removes ANSI escape codes from s, returning plain text.
func StripANSI(s string) string {
	return ansiEscape.ReplaceAllString(s, "")
}
