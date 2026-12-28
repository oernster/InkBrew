package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// grindingPainter draws the pages of the grinders.
type grindingPainter interface {
	Grinding(h worded.Head, of application.GrindingPage) atlas.Drawn
	Grinder(h worded.Head, of application.GrinderPage, says string) atlas.Drawn
	Grinds(h worded.Head, of application.GrindsPage) atlas.Drawn
}

func (a *pages) grinding(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Grinding.View {
	case application.OneGrinder:
		return p.Grinder(h, a.desk.TheGrinder(), says)
	case application.MeasuredGrinds:
		return p.Grinds(h, a.desk.TheGrinds())
	}
	return p.Grinding(h, a.desk.TheGrinding())
}

// grindingTap answers a tap on one of them.
func (a *pages) grindingTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeHandGrinder, paint.SeeMotorGrinder:
		a.desk.SeeGrinder(int(s.Act-paint.SeeHandGrinder), s.At)
	case paint.SeeBurrs:
		a.desk.SeeBurrs()
	case paint.SeeBurrsAtWork:
		a.desk.SeeBurrsAtWork()
	case paint.SeeGrinds:
		a.desk.SeeGrinds()
	case paint.FollowGrinder:
		a.desk.FollowGrinder(s.At)
	case paint.CutGrinderOpen:
		a.desk.CutTheGrinderOpen()
	case paint.SeeTheCone:
		a.desk.SeeTheCone()
	case paint.SeeExtraction:
		a.desk.SeeExperiment(application.TheExtraction)
	}
}
