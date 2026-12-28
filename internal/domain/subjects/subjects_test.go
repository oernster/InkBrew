package subjects

import "testing"

// Each subject is of one sort, which are kept in their order.
func TestThoseOfASort(t *testing.T) {
	t.Parallel()
	l := New([]Subject{{ID: "rust", Sort: Pest}, {ID: "bourbon", Sort: Variety}, {ID: "borer", Sort: Pest}})
	if of := l.Of(Pest); len(of) != 2 || of[0].ID != "rust" || len(l.Of(Belief)) != 0 {
		t.Errorf("%d are pests", len(of))
	}
}
