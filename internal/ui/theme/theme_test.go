package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
)

// distinct says what is wrong with the colours of one drawing: each is black, white, a grey or one of
// the seven pure hues and no two are the same.
func distinct(of ...color.RGBA) (wrong string) {
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	var seen []string
	for _, c := range of {
		n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
		if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
			wrong += n + " is no pure hue of its own; "
		}
		seen = append(seen, n)
	}
	return wrong
}

// NFR-COLOUR-001: whatever the app draws is black, white, a grey or one of the seven pure hues; no
// two parts of one drawing that lie side by side share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	for what, of := range map[string][]color.RGBA{
		"the page": {White, Black, Grey}, "the map": {White, Black, Grown}, "a line of time": {White, Black, Dated}, "a cup": {White, Black, Water}, "a molecule": {White, Black, Nitrogen, Oxygen},
	} {
		if wrong := distinct(of...); wrong != "" {
			t.Errorf("%s: %s", what, wrong)
		}
	}
	if distinct(color.RGBA{0x2e, 0x9d, 0x3a, 0xff}) == "" || distinct(Grown, Grown) == "" {
		t.Error("a muted shade or a hue used twice is let by")
	}
}
