package theme

import (
	"image/color"
	"testing"
)

// NFR-COLOUR-001, FR-022: no two steps of the harvest share a hue, nor do the parts of a chart.
func TestTheColoursOfTheWorld(t *testing.T) {
	t.Parallel()
	for what, of := range map[string][]color.RGBA{
		"the map": append([]color.RGBA{White, Unknown}, Harvests...), "a country": {White, Black, Shown, Now}, "its figures": {White, Black, Rule, Harvested, Planted, Yielded, Exported},
		"what does not fit": {White, Black, Rule, Harvested, Sold},
	} {
		if wrong := distinct(of...); wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
}
