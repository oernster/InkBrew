package customs

import "testing"

// FR-070: a custom of two countries is reached from both.
func TestTheCustomsOfACountry(t *testing.T) {
	t.Parallel()
	l := New([]Custom{{ID: "ethiopia", Countries: []string{"ET", "ER"}}, {ID: "sweden", Countries: []string{"SE"}}})
	if len(l.In("ER")) != 1 || len(l.In("ET")) != 1 || len(l.In("KE")) != 0 {
		t.Error("a custom is of another country")
	}
}
