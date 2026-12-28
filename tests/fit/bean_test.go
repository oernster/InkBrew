package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
)

// says are the words an article's button may have.
var says = atlaskit.Coming

// FR-035, FR-037: the page of the steps and that of the measured roasts hold their words.
func TestTheBeanFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Bean)
		r.Fits("the bean", r.p.Bean(r.Head(), r.TheBeanPage()))
		r.SeeBean(application.MeasuredRoasts)
		of := r.TheRoasts()
		r.Letters("the moments", strings.Join(of.Moments, ""))
		r.check("the roasts", r.p.Roasts(r.Head(), of))
	})
}

// FR-020, FR-035: every step holds all of its sentences and frames nothing that is not there.
func TestEveryStepFits(t *testing.T) {
	over(t, func(r rig) {
		for i, s := range append(r.Subjects.Of(subjects.Step), r.Subjects.Of(subjects.Heat)...) {
			r.SeeSubject(s.ID)
			of := r.TheStep()
			r.Letters(s.ID, s.Title+strings.Join(of.Told, ""))
			r.check(s.Title, r.p.Step(r.Head(), of, says[i%len(says)]))
		}
	})
}

// FR-036: every degree of roast holds its words.
func TestEveryDegreeFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeBean(application.DegreesOfRoast)
		for i := range r.TheDegree().All {
			r.SeeDegreeAt(i)
			of := r.TheDegree()
			r.check(of.Fahrenheit, r.p.Degree(r.Head(), of, says[i%len(says)]))
		}
	})
}
