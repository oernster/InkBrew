package mechanisms

import (
	"testing"

	"remarkablepro-common/domain/cutaway"
)

// FR-045: the key of a stage has what that stage shows and no more, in the order of the mechanism's.
func TestTheKeyOfAStage(t *testing.T) {
	t.Parallel()
	drawn := map[string][]cutaway.Stage{"moka": {{Surfaces: []cutaway.Surface{{Role: "steam"}, {Role: "water"}, {Role: "metal"}}}}}
	l := New([]Mechanism{{ID: "moka", Key: []string{"water", "coffee", "metal"}}}, drawn, []Role{{ID: "water"}, {ID: "coffee"}, {ID: "metal"}}, nil, nil)
	if key := l.KeyTo(l.One("moka"), 0); len(key) != 2 || key[0].ID != "water" || key[1].ID != "metal" {
		t.Errorf("the key has %d", len(key))
	}
	if len(l.Drawn("moka")) != 1 || l.Drawn("none") != nil {
		t.Error("a drawing is of another")
	}
}
