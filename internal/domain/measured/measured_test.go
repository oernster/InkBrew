package measured

import "testing"

// FR-036: the heat of a degree of roast is told in degrees Celsius too.
func TestTheHeatOfARoast(t *testing.T) {
	t.Parallel()
	for f, c := range map[int]int{75: 24, 212: 100, 440: 227} {
		if got := (Degree{Fahrenheit: f}).Celsius(); got != c {
			t.Errorf("%d °F is %d °C, not %d", f, got, c)
		}
	}
	l := New([]Degree{{ID: "city"}}, []Roast{{ID: "a"}}, []Grind{{ID: "fine"}}, []Drawn{{ID: "fine"}})
	if l.Degrees.One("city") == nil || l.Roasts.One("a") == nil || l.Grinds.One("fine") == nil || l.Cone.One("fine") == nil {
		t.Error("something measured is not found")
	}
}
