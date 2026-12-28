package theme

import (
	"image/color"
	"testing"
)

// NFR-COLOUR-001: the drawings of the laboratory and of the principles have pure hues and greys alone,
// no two alike beside each other.
func TestTheColoursOfTheLaboratory(t *testing.T) {
	t.Parallel()
	for what, of := range map[string][]color.RGBA{
		"what is dissolved": {White, Black, Water, Excess}, "the ratio": {White, Black, Water, Answer}, "a thermometer": {White, Black, Warm}, "the glasses": {White, Black, Water, Grey},
	} {
		if wrong := distinct(of...); wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
}
