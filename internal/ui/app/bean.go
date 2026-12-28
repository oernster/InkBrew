package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// beanPainter draws the pages of the bean.
type beanPainter interface {
	Bean(h worded.Head, of application.BeanPage) atlas.Drawn
	Step(h worded.Head, of application.StepPage, says string) atlas.Drawn
	Degree(h worded.Head, of application.DegreePage, says string) atlas.Drawn
	Roasts(h worded.Head, of application.RoastsPage) atlas.Drawn
}

func (a *pages) bean(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Bean.View {
	case application.OneStep:
		return p.Step(h, a.desk.TheStep(), says)
	case application.DegreesOfRoast:
		return p.Degree(h, a.desk.TheDegree(), says)
	case application.MeasuredRoasts:
		return p.Roasts(h, a.desk.TheRoasts())
	}
	return p.Bean(h, a.desk.TheBeanPage())
}

// beanTap answers a tap on one of them.
func (a *pages) beanTap(_ Painter, s atlas.Spot, _ image.Point) {
	d := a.desk
	a.Leave()
	of := d.TheBeanPage()
	switch s.Act {
	case paint.SeeWays:
		d.SeeSubject(of.Ways[s.At].ID)
	case paint.SeeAfter:
		d.SeeSubject(of.After[s.At].ID)
	case paint.SeeMore:
		d.SeeSubject(of.More[s.At].ID)
	case paint.SeeHeat:
		d.SeeSubject(of.Heat[s.At].ID)
	case paint.SeeHeatMore:
		d.SeeSubject(of.HeatMore[s.At].ID)
	case paint.SeeBeside:
		d.SeeSubject(d.TheStep().Beside[s.At].ID)
	case paint.SeeStepWay:
		d.TheStep().See[s.At].See()
	case paint.SeeDegrees:
		d.SeeBean(application.DegreesOfRoast)
	case paint.SeeDegree:
		d.SeeDegreeAt(s.At)
	case paint.SeeRoasts:
		d.SeeBean(application.MeasuredRoasts)
	case paint.SeeProfile:
		d.SeeSubject(application.RoastProfile)
	}
}
