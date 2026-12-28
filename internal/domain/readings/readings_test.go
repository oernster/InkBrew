package readings

import (
	"testing"

	"remarkablepro-common/domain/dates"
)

// FR-004: the day a source was read is written in words; nothing is said of one that is not held.
func TestTheDayInWords(t *testing.T) {
	t.Parallel()
	l := New([]Reading{{ID: "kew", Day: dates.Date{Year: 2026, Month: 12, Day: 3}}})
	if on, none := l.On("kew"), l.On("other"); on != "3 December 2026" || none != "" {
		t.Errorf("it was read on %q and the other on %q", on, none)
	}
}
