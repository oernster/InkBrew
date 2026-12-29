package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
	"inkbrew/testkit"
)

// scienceShown draws the page showing, with its article or without.
func (r rig) scienceShown(page int, article bool, says string) atlas.Drawn {
	return r.p.Science(r.Head(), r.TheScience(), page, article, says)
}

// NFR-LEGIBLE-001: every page of the list, every principle and every belief hold their words.
func TestScienceFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Science)
		for i := range r.TheScience().Lists {
			d := r.scienceShown(i, false, "")
			r.Fits(fmt.Sprintf("page %d of the principles", i+1), d)
			for _, s := range d.Spots {
				if s.Box.Dy() < atlas.Finger || s.Box.Dx() < atlas.Finger {
					t.Errorf("page %d has a spot of %v", i+1, s.Box.Size())
				}
			}
		}
		seen := 0
		for _, of := range testkit.Sources().Subjects.All() {
			if of.Sort != subjects.Science && of.Sort != subjects.Belief {
				continue
			}
			seen++
			r.SeeSubject(of.ID)
			for _, says := range atlaskit.Coming {
				r.Fits(of.ID, r.scienceShown(0, true, says))
			}
			r.Fits(of.ID+" with no article", r.scienceShown(0, false, ""))
		}
		if seen == 0 {
			t.Error("no principle was drawn")
		}
	})
}

// NFR-LEGIBLE-001: the credit under a page of the list, of a principle, of a belief and of an experiment is one line.
func TestScienceCreditsAreOneLine(t *testing.T) {
	over(t, func(r rig) {
		room := r.p.Geometry().Room()
		on := canvas.New(r.Fonts, 1, 1) // to measure with
		one := func(what, credit string) {
			if w := on.StyledWidth(credit, atlas.LeastPx, canvas.Sans); w > room {
				t.Errorf("%s has a credit %d wide in a room of %d: %s", what, w, room, credit)
			}
		}
		r.Show(application.Science)
		for i, l := range r.TheScience().Lists {
			one(fmt.Sprintf("page %d of the principles", i+1), l.Credit)
		}
		for _, of := range testkit.Sources().Subjects.All() {
			if of.Sort == subjects.Science || of.Sort == subjects.Belief {
				r.SeeSubject(of.ID)
				one(of.ID, r.Head().Credit)
			}
		}
		for v := range application.TheDilution + 1 {
			r.SeeExperiment(v)
			one(fmt.Sprintf("experiment %d", v), r.Head().Credit)
		}
	})
}
