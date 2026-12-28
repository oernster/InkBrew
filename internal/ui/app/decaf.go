package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// decafPainter draws the pages of how caffeine is taken out.
type decafPainter interface {
	Decaf(h worded.Head, of application.DecafPage) atlas.Drawn
	DecafTold(h worded.Head, of application.PlantTold, says string) atlas.Drawn
}

func (a *pages) decaf(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Caffeine.View == application.OneWayOut {
		return p.DecafTold(a.desk.Head(), a.desk.OneWayOutPage(), says)
	}
	return p.Decaf(a.desk.Head(), a.desk.TheDecaf())
}

// decafTap answers a tap on one of them.
func (a *pages) decafTap(_ Painter, s atlas.Spot, _ image.Point) {
	d := a.desk
	a.Turn(0)
	switch s.Act {
	case paint.DecafWay:
		d.SeeRef(d.TheDecaf().Processes[s.At].To)
	case paint.DecafFirst:
		d.SeeRef(d.TheDecaf().First.To)
	case paint.DecafStudies:
		d.SeeCaffeine(application.AllStudies)
	case paint.DecafMissing:
		d.SeeCaffeine(application.WhatIsMissing)
	default:
		a.toldTap(d.OneWayOutPage(), s.Act-paint.DecafTold, s.At)
	}
}
