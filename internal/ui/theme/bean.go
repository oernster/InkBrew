package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// Roasts are a bean from green to the darkest on the drawing of its colour; Fire is what is under a
// roaster and Half a bean on its way.
var (
	Roasts = []color.RGBA{shared.Green, shared.Yellow, shared.Orange, shared.Black}
	Fire   = shared.Orange
	Half   = shared.Grey
)

// Measured are the lines of the four measured roasts, each with a mark of its own.
var Measured = []color.RGBA{shared.Blue, shared.Red, shared.Green, shared.Purple}
