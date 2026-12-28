package theme

import "testing"

// NFR-COLOUR-001, FR-034: the layers of a cherry are pure hues, no two the same; so are native and
// introduced on a map.
func TestThePlantIsInPureHues(t *testing.T) {
	t.Parallel()
	for what, wrong := range map[string]string{
		"the cherry": distinct(Black, Skin, Pulp, Mucilage, Parchment, SilverSkin, Seed),
		"the map":    distinct(Black, White, Native, Introduced),
	} {
		if wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
}
