package theme

import "testing"

// NFR-COLOUR-001, FR-062: the solvents are pure hues, no two the same, with the beans in them; so are the
// two powders and a bean with its caffeine.
func TestDecafIsInPureHues(t *testing.T) {
	t.Parallel()
	for what, wrong := range map[string]string{
		"the solvents": distinct(Black, GreenBeans, DecafWater, DecafCarbon, DecafAcetate, DecafMethylene),
		"the powders":  distinct(Black, White, Regular, Decaffeinated),
		"a bean":       distinct(Black, GreenBeans, CaffeineInBeans),
	} {
		if wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
}
