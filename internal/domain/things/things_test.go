package things

import "testing"

// FR-042, FR-046, FR-050: the things of some sorts, the recipes of each and the name for little room.
func TestTheThings(t *testing.T) {
	t.Parallel()
	l := New([]Thing{{ID: "latte", Sort: Milk, Title: "Caffè latte"}, {ID: "irish", Sort: Spirit}, {ID: "v60", Sort: Brewer, Title: "Conical dripper (V60 type)", Short: "Conical dripper"}},
		[]Recipe{{ID: "a", Of: "v60", Grams: 15, Millilitres: 250}, {ID: "b"}, {ID: "c", Of: "v60", Grams: 15}}, []Printed{{ID: "p"}})
	if of := l.Of(Milk, Spirit); len(of) != 2 || of[0].Named() != "Caffè latte" || l.One("v60").Named() != "Conical dripper" {
		t.Errorf("%d are of milk or spirits", len(of))
	}
	if of := l.Making("v60"); len(of) != 2 || !of[0].Weighed() || of[1].Weighed() || l.Printed.One("p") == nil {
		t.Errorf("%d recipes", len(of))
	}
}
