package groups

import "testing"

// FR-040, FR-042, FR-050, FR-063: a thing is found in its group of one subject alone.
func TestTheGroupOfAThing(t *testing.T) {
	t.Parallel()
	l := New([]Group{{ID: "a", On: Hot, Members: []string{"moka"}}, {ID: "b", On: Brewing, Members: []string{"moka"}}})
	if g := l.With(Brewing, "moka"); g == nil || g.ID != "b" {
		t.Errorf("it is in %+v", g)
	}
	if l.With(Cold, "moka") != nil || len(l.Of(Hot)) != 1 {
		t.Error("a group is of another subject")
	}
}
