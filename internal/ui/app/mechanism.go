package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// mechanismPainter draws the pages of the grinders and the brewers cut open.
type mechanismPainter interface {
	Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn
}

func (a *pages) mechanism(p Painter, says string) atlas.Drawn {
	return p.Mechanism(a.desk.Head(), a.desk.TheMechanism(), says)
}

// mechanismTap answers a tap on one of them.
func (a *pages) mechanismTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeStage:
		a.desk.SeeStage(s.At)
	case paint.FollowMechanism:
		a.desk.FollowMechanism(s.At)
	}
}
