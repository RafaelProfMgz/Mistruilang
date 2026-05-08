package syntax

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type Theme map[string]color.Color

func DefaultDarkTheme() Theme {
	return Theme{
		TokenKeyword:     color.RGBA{R: 197, G: 134, B: 192, A: 255},
		TokenIdentifier:  color.RGBA{R: 212, G: 212, B: 212, A: 255},
		TokenString:      color.RGBA{R: 206, G: 145, B: 120, A: 255},
		TokenNumber:      color.RGBA{R: 181, G: 206, B: 168, A: 255},
		TokenComment:     color.RGBA{R: 106, G: 153, B: 85, A: 255},
		TokenOperator:    color.RGBA{R: 212, G: 212, B: 212, A: 255},
		TokenPunctuation: color.RGBA{R: 212, G: 212, B: 212, A: 255},
	}
}

func DefaultLightTheme() Theme {
	return Theme{
		TokenKeyword:     color.RGBA{R: 0, G: 0, B: 255, A: 255},
		TokenIdentifier:  color.RGBA{R: 0, G: 0, B: 0, A: 255},
		TokenString:      color.RGBA{R: 163, G: 21, B: 21, A: 255},
		TokenNumber:      color.RGBA{R: 9, G: 134, B: 88, A: 255},
		TokenComment:     color.RGBA{R: 0, G: 128, B: 0, A: 255},
		TokenOperator:    color.RGBA{R: 0, G: 0, B: 0, A: 255},
		TokenPunctuation: color.RGBA{R: 0, G: 0, B: 0, A: 255},
	}
}

func Styles(theme Theme) map[string]widget.TextGridStyle {
	styles := make(map[string]widget.TextGridStyle, len(theme))
	for tokenType, tokenColor := range theme {
		textStyle := fyne.TextStyle{Monospace: true}
		if tokenType == TokenKeyword {
			textStyle.Bold = true
		}
		if tokenType == TokenComment {
			textStyle.Italic = true
		}
		styles[tokenType] = &widget.CustomTextGridStyle{
			TextStyle: textStyle,
			FGColor:   tokenColor,
		}
	}
	return styles
}
