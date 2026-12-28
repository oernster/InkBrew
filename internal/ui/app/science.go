package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// sciencePainter draws the pages of the principles and the beliefs.
type sciencePainter interface {
	Science(h worded.Head, of application.SciencePage, page int, article bool, says string) atlas.Drawn
}

func (a *pages) science(p Painter, says string) atlas.Drawn {
	return p.Science(a.desk.Head(), a.desk.TheScience(), a.view.page, a.desk.Article() != "", says)
}

// scienceTap answers a tap on one of them. The list is come back to on the page that has the principle
// last looked at.
func (a *pages) scienceTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SciencePrinciple:
		a.desk.SeePrincipleAt(s.At)
	case paint.ScienceBeliefs:
		a.desk.SeeBeliefs()
	case paint.ScienceTry:
		a.desk.TryIt()
	case paint.ScienceAlso:
		a.desk.SeeAlso(s.At)
	case paint.ScienceStudy:
		a.desk.SeeTheStudy()
	case paint.ScienceBeside:
		a.desk.SeeBeside()
	}
	a.Leave()
}
