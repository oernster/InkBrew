package moments

import "testing"

// FR-066, FR-067: a legend is no date; the moments of a country and of a person are found.
func TestTheMoments(t *testing.T) {
	t.Parallel()
	l := New([]Moment{{ID: "goats", Legend: true, Countries: []string{"ET"}}, {ID: "pot", People: []string{"mayer"}, Countries: []string{"FR"}}})
	if of := l.Dated(); len(of) != 1 || of[0].ID != "pot" {
		t.Errorf("%d have a date", len(of))
	}
	if of := l.Events.All(); len(of) != 1 || of[0].ID != "pot" {
		t.Errorf("%d are events", len(of))
	}
	if len(l.In("ET")) != 1 || len(l.In("KE")) != 0 || len(l.With("mayer")) != 1 || len(l.With("kaldi")) != 0 {
		t.Error("a moment is of another country or person")
	}
}

// The line of time is one, whole from end to end.
func TestTheLineOfTime(t *testing.T) {
	t.Parallel()
	share := 0
	for i, s := range Pace {
		if share += s.Share; i > 0 && s.From != Pace[i-1].To {
			t.Errorf("it goes from %d to %d", Pace[i-1].To, s.From)
		}
	}
	if share != 100 {
		t.Errorf("its parts make %d hundredths", share)
	}
}
