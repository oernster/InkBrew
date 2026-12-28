package fit

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/ui/paint"
)

// FR-020, FR-021, FR-055, FR-061: the page the subject opens on, that of what is missing and every subject of
// its own words hold all that they have, frame no picture that is not there and lead where they say.
func TestCaffeineFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Caffeine)
		for _, says := range atlaskit.Coming {
			page := r.p.Caffeine(r.Head(), r.TheCaffeinePage(), says)
			r.Boxes("caffeine", page)
			r.Fits("caffeine", page)
		}
		r.SeeCaffeine(application.WhatIsMissing)
		r.Fits("what is missing", r.p.Gaps(r.Head(), r.TheGaps()))
		for _, v := range r.Subjects.Of(subjects.Caffeine) {
			r.SeeSubject(v.ID)
			of := r.TheToldOfCaffeine()
			var words []string
			for _, told := range of.Told {
				words = append(words, told.Words)
			}
			r.Letters(v.Title, v.Title+strings.Join(words, "")+of.Shows+of.Credit)
			for _, says := range atlaskit.Coming {
				page := r.p.CaffeineTold(r.Head(), of, r.Article() != "", says)
				r.Boxes(v.Title, page)
				r.Fits(v.Title, page)
			}
		}
	})
}

// FR-021, FR-056: both lists of studies hold their words and lead to every study.
func TestTheStudiesFit(t *testing.T) {
	over(t, func(r rig) {
		met := 0
		for _, bean := range []bool{false, true} {
			r.SeeStudies(bean)
			of := r.TheStudies()
			r.EachPage(r.Head().Title, func(page int) atlas.Drawn {
				drawn := r.p.Studies(r.Head(), of, page)
				for _, s := range drawn.Spots {
					if s.Act == paint.SeeStudy {
						met++
					}
				}
				return drawn
			})
		}
		if all := len(r.Caffeine.Studies.All()); met != all {
			t.Errorf("a tap leads to %d of %d studies", met, all)
		}
	})
}

// FR-057, FR-059: the chart of every study for each basis it has holds its words and leads to each of its
// values, sorted either way.
func TestEveryStudyFits(t *testing.T) {
	over(t, func(r rig) {
		for _, s := range r.Caffeine.Studies.All() {
			for basis := range r.Caffeine.Bases(s.ID) {
				r.SeeStudy(s.ID)
				r.SeeBasis(basis)
				for range 2 {
					of := r.TheStudy()
					page := r.p.Study(r.Head(), of)
					what := fmt.Sprintf("%s, basis %d, most first %t", s.ID, basis, of.MostFirst)
					r.Fits(what, page)
					bars := 0
					for _, spot := range page.Spots {
						if spot.Act == paint.SeeValue || spot.Act == paint.SeeBar {
							bars++
						}
					}
					if bars != len(of.Bars) {
						t.Errorf("%s: a tap leads to %d of %d bars", what, bars, len(of.Bars))
					}
					r.SeeMostFirst()
				}
				if !r.TheStudy().Many {
					continue
				}
				for i := range r.TheStudy().Bars { // each has its own name over the arrows
					r.SeeBar(i)
					r.Fits(fmt.Sprintf("%s, bar %d", s.ID, i), r.p.Study(r.Head(), r.TheStudy()))
				}
			}
		}
	})
}

// FR-058: the page of every value holds all that its source gives.
func TestEveryValueFits(t *testing.T) {
	const parts = 6
	parted(t, parts, func(r rig, part int) {
		for i, v := range r.Caffeine.Values.All() {
			if i%parts != part {
				continue
			}
			r.SeeValue(v.ID)
			r.Fits(v.ID, r.p.Value(r.Head(), r.TheValue()))
		}
	})
}

// FR-060: every espresso that was caught part by part holds its figures within its scales.
func TestEveryEspressoFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeCaffeine(application.ThroughEspresso)
		for i := range r.Caffeine.Runs {
			r.SeeRun(i)
			of := r.TheEspresso()
			r.Fits(fmt.Sprintf("run %d", i), r.p.Espresso(r.Head(), of))
			for _, c := range []struct{ to, most float64 }{{of.Caffeine.Up.To, highest(of.Caffeine.Curve)}, {of.Solids.Up.To, highest(of.Solids.Curve)}} {
				if c.most > c.to {
					t.Errorf("run %d reaches %g on a scale to %g", i, c.most, c.to)
				}
			}
		}
	})
}

func highest(of [][2]float64) (most float64) {
	for _, p := range of {
		most = max(most, p[1])
	}
	return most
}
