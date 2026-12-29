package species

import "testing"

// FR-031: a country has the species that are from there apart from those brought there; one that has
// died out there is neither.
func TestTheSpeciesOfACountry(t *testing.T) {
	t.Parallel()
	l := New([]Species{
		{ID: "a", Areas: []Area{{Country: "KE"}, {Country: "ET"}, {Country: "ET", Introduced: true}}},
		{ID: "b", Areas: []Area{{Country: "ET", Introduced: true}}},
		{ID: "c", Areas: []Area{{Country: "ET", Extinct: true}}},
	})
	native, brought := l.In("ET")
	if len(native) != 1 || native[0].ID != "a" || len(brought) != 1 || brought[0].ID != "b" {
		t.Errorf("%d are from there and %d brought", len(native), len(brought))
	}
}
