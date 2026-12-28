package growers

import (
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"
)

func one(year int, value float64, flag string) harvests.Series {
	return harvests.Series{Years: []int{year}, Values: []float64{value}, Flags: flag}
}

// FR-022: each harvest is of one step, whose least belongs to it.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	for tonnes, want := range map[float64]int{0: 0, 999: 0, 1000: 1, 9999: 1, 10_000: 2, 100_000: 3, 999_999: 3, 1_000_000: 4, 3e6: 4} {
		if got := Step(tonnes); got != want {
			t.Errorf("%v t is of step %d", tonnes, got)
		}
	}
}

// FR-026: exports are few under a hundredth of more than 10,000 t; what is not known marks nothing.
func TestFewExports(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		crop, out float64
		want      bool
	}{{20_000, 199, true}, {20_000, 200, false}, {10_000, 0, false}, {10_001, 0, true}} {
		of := Country{Harvest: one(2024, c.crop, "A"), Exports: one(2024, c.out, "A")}
		if got := of.FewExports(2024); got != c.want {
			t.Errorf("%v t of %v t: %v", c.out, c.crop, got)
		}
	}
	unknown := Country{Harvest: one(2024, 20_000, "A")}
	if unknown.FewExports(2024) {
		t.Error("exports that are not known are few")
	}
}

// FR-022, FR-025: a list knows the places and the names of each country, who grew coffee in a year and
// of whom that is not known.
func TestTheList(t *testing.T) {
	t.Parallel()
	l := New([]Country{{ID: "BR", Harvest: harvests.Series{Years: []int{2023, 2024}, Values: []float64{1, 2}, Flags: "AA"}}, {ID: "NI", Harvest: one(2023, 1, "A")}, {ID: "CV", Harvest: one(2024, 0, "A")}},
		[]Place{{ID: "a", Country: "BR", Lon: -46, Lat: -20}}, []Protected{{ID: "b", Country: "BR"}}, []Country{{Harvest: harvests.Series{Years: []int{1961, 2024}, Values: []float64{1, 1}, Flags: "AA"}}})
	if len(l.Of("BR")) != 1 || len(l.Of("NI")) != 0 || len(l.Bearing("BR")) != 1 || l.Of("BR")[0].At() != (geography.Place{Lon: -46, Lat: -20}) {
		t.Error("the places of a country are not its own")
	}
	if l.First() != 1961 || l.Last() != 2024 {
		t.Errorf("from %d to %d", l.First(), l.Last())
	}
	if of := l.Growing(2024); len(of) != 1 || of[0].ID != "BR" {
		t.Errorf("%d grew coffee", len(of))
	}
	if of := l.Missing(2024); len(of) != 1 || of[0].ID != "NI" {
		t.Errorf("%d are not known", len(of))
	}
	if none := New(nil, nil, nil, nil); none.Last() != 0 || none.First() != 0 {
		t.Error("nothing has a year")
	}
}
