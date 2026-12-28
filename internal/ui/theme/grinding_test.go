package theme

import "testing"

// NFR-COLOUR-001, FR-041: the burrs and the lines of the grinds are pure hues, no two alike.
func TestTheColoursOfGrinding(t *testing.T) {
	t.Parallel()
	if wrong := distinct(White, Black, BurrStill, BurrTurns); wrong != "" {
		t.Error("the grinders: " + wrong)
	}
	if wrong := distinct(White, Black, Rule, Grinds[0], Grinds[1], Grinds[2]); wrong != "" {
		t.Error("the measured grinds: " + wrong)
	}
}
