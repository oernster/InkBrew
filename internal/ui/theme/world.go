package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// Harvests are what a country is filled with on the map by the step of its harvest, the least first.
// All but the last have a pattern too.
var Harvests = []color.RGBA{shared.Yellow, shared.Orange, shared.Red, shared.Purple, shared.Black}

// Unknown is a country whose harvest is not known; it is hatched before anybody sees it.
var Unknown = shared.Grey

// A country among its neighbours with its places: one coffee is grown at now, one only in the past.
var (
	Shown = shared.Yellow
	Now   = shared.Red
	Past  = shared.White
)

// The charts of a country's figures: each kind has a panel of its own. Sold is the line of the exports
// over the bars of the harvest.
var (
	Harvested = shared.Green
	Planted   = shared.Orange
	Yielded   = shared.Yellow
	Exported  = shared.Cyan
	Sold      = shared.Purple
)
