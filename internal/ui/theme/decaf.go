package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// What takes the caffeine out of the beans, each with its formula under it.
var (
	DecafWater      = shared.Cyan
	DecafCarbon     = shared.White
	DecafAcetate    = shared.Yellow
	DecafMethylene  = shared.Green
	GreenBeans      = shared.Line // as a drawing has them; its key says so
	CaffeineInBeans = shared.White
)

// The caffeine of a powder as it is and of that without, each with its name.
var (
	Regular       = shared.Orange
	Decaffeinated = shared.Green
)

// Solvents are the colours of what takes the caffeine out, by formula.
var Solvents = map[string]color.RGBA{"H₂O": DecafWater, "CO₂": DecafCarbon, "C₄H₈O₂": DecafAcetate, "CH₂Cl₂": DecafMethylene}
