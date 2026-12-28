package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The two burrs, each named in the key beside them: the one that stands still and the one that turns.
var (
	BurrStill = shared.Line
	BurrTurns = shared.Orange
)

// Grinds are the lines of the measured grinds, the finest first, each with a dash of its own and its name.
var Grinds = [3]color.RGBA{shared.Blue, shared.Green, shared.Red}
