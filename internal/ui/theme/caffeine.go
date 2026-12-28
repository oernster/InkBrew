package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The bars of a study. Those brewed hot have dots, those that stood cold for longer have stripes and
// each has its name.
var (
	Barred       = shared.Orange
	BrewedCold   = shared.Cyan
	StripeOfCold = shared.Blue
)

// Shaded is the ground of a small drawing whose parts are black.
var Shaded = shared.Line

// TheValue is the ground of one value; TheMark is that value among the others of its study.
var (
	TheValue = shared.Yellow
	TheMark  = shared.Red
)

// The points of an espresso: discs for its caffeine, squares for its solids.
var (
	PartCaffeine = shared.Red
	PartSolids   = shared.Blue
)

// atoms are the colours of the large molecule, whose atoms all have their sign.
var atoms = map[string]color.RGBA{"C": Black, "H": White, "N": shared.Blue, "O": shared.Red}

// AtomDrawn is the colour of an atom of the large molecule by its sign.
func AtomDrawn(sign string) color.RGBA { return atoms[sign] }
