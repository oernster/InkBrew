// Package theme is where the app's colours live: the shared module's pure hues and greys, since a
// muted shade reads as grey on the panel (NFR-COLOUR-001). Each thing coloured is named beside its
// colour. None is told by its colour alone (NFR-COLOUR-004). What the pages of one subject colour has
// a file of its own.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
	Grey  = shared.Line
)

// Grown is a country that grows coffee; Dated a moment on the line of time; Water what coffee is
// made with, which has a pattern too.
var (
	Grown = shared.Green
	Dated = shared.Red
	Water = shared.Cyan
)

// The atoms of caffeine, each with its sign on it.
var (
	Nitrogen = shared.Cyan
	Oxygen   = shared.Orange
)

// Atom is the colour of an atom by its sign.
func Atom(sign string) color.RGBA {
	if sign == "O" {
		return Oxygen
	}
	return Nitrogen
}

// Rule is a thin line between things.
var Rule = shared.Line

// Named is the colour that a drawing gives by its six digits in the data; On is black or white,
// whichever reads best on a colour.
var (
	Named = shared.Named
	On    = shared.On
)
