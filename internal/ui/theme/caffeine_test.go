package theme

import (
	"image/color"
	"testing"
)

// NFR-COLOUR-001: the charts of the studies, the points of an espresso, a value among others, the large
// molecule and a filled cup are drawn in pure hues, none twice in one drawing.
func TestTheColoursOfCaffeineAndTheDrinks(t *testing.T) {
	t.Parallel()
	for what, of := range map[string][]color.RGBA{
		"a study":         {White, Black, Rule, Barred, BrewedCold, StripeOfCold},
		"a value":         {White, Black, Rule, TheValue, TheMark, Barred, BrewedCold},
		"an espresso":     {White, Black, Rule, PartCaffeine, PartSolids},
		"the molecule":    {AtomDrawn("C"), AtomDrawn("H"), AtomDrawn("N"), AtomDrawn("O")},
		"a drink's cup":   {Coffee, Milk, Stirred, Water},
		"what is missing": {White, Black, Shaded},
	} {
		if wrong := distinct(of...); wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
}
