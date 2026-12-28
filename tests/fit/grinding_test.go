package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"inkbrew/internal/application"
)

// FR-011, FR-040, FR-041: the page of all the grinders, that of each and that of the measured grinds hold their words,
// whose letters the font has, whatever came of asking for an article.
func TestGrindingFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Grinding)
		drawn := r.p.Grinding(r.Head(), r.TheGrinding())
		r.Boxes("grinding", drawn)
		r.Fits("grinding", drawn)
		seen := map[string]bool{}
		for r.SeeGrinder(0, 0); !seen[r.TheGrinder().ID]; r.Move(1) {
			of := r.TheGrinder()
			seen[of.ID] = true
			for _, p := range of.Words {
				r.Letters(of.ID, p.Label+p.Words)
			}
			for _, says := range atlaskit.Coming {
				drawn := r.p.Grinder(r.Head(), of, says)
				r.Boxes(of.ID, drawn)
				r.Fits(of.ID, drawn)
			}
		}
		const grinders = 8 // with the burrs
		if len(seen) != grinders {
			r.T.Errorf("%d were laid out", len(seen))
		}
		r.SeeGrinds()
		drawn = r.p.Grinds(r.Head(), r.TheGrinds())
		r.Boxes("the measured grinds", drawn)
		r.Fits("the measured grinds", drawn)
	})
}
