package people

import "testing"

func TestAPersonIsFound(t *testing.T) {
	t.Parallel()
	if l := New([]Person{{ID: "runge", Name: "Runge"}}); l.One("runge") == nil || l.One("none") != nil {
		t.Error("the people are not found by their IDs")
	}
}
