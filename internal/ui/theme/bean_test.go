package theme

import (
	"image/color"
	"testing"
)

// NFR-COLOUR-001, FR-035, FR-037: no two layers of a cherry share a hue, nor do two of the roasts.
func TestTheColoursOfTheBean(t *testing.T) {
	t.Parallel()
	for what, of := range map[string][]color.RGBA{
		"a cherry": {Black, Skin, Mucilage, Parchment, Seed}, "beans in water": {Black, Water, Parchment, Seed}, "the colour of a roast": append([]color.RGBA{White}, Roasts...),
		"a roaster": {White, Black, Fire, Half}, "the measured roasts": append([]color.RGBA{White, Black, Rule}, Measured...),
	} {
		if wrong := distinct(of...); wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
}
