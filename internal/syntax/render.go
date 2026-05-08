package syntax

import "fyne.io/fyne/v2/widget"

func ApplyTextGrid(grid *widget.TextGrid, source string, tokens []Token, styles map[string]widget.TextGridStyle) {
	grid.SetText(source)
	if source == "" {
		return
	}

	tokenByOffset := make(map[int]Token, len(tokens))
	for _, tok := range tokens {
		tokenByOffset[tok.Start] = tok
	}

	active := Token{}
	hasActive := false
	row := 0
	col := 0
	for offset, r := range source {
		if r == '\n' {
			row++
			col = 0
			continue
		}
		if tok, ok := tokenByOffset[offset]; ok {
			active = tok
			hasActive = true
		}
		if hasActive && offset >= active.End {
			hasActive = false
		}

		if hasActive && row < len(grid.Rows) && col < len(grid.Rows[row].Cells) {
			grid.Rows[row].Cells[col].Style = styles[active.Type]
		}
		col++
	}
	grid.Refresh()
}
