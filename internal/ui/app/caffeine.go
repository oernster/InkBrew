package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// caffeinePainter draws the pages of caffeine and what was measured of it.
type caffeinePainter interface {
	Caffeine(h worded.Head, of application.CaffeinePage, says string) atlas.Drawn
	CaffeineTold(h worded.Head, of application.ToldOfCaffeine, article bool, says string) atlas.Drawn
	Studies(h worded.Head, of application.StudiesPage, page int) atlas.Drawn
	Study(h worded.Head, of application.StudyPage) atlas.Drawn
	Value(h worded.Head, of application.ValuePage) atlas.Drawn
	Espresso(h worded.Head, of application.EspressoPage) atlas.Drawn
	Gaps(h worded.Head, of []application.GapRow) atlas.Drawn
}

func (a *pages) caffeine(p Painter, says string) atlas.Drawn {
	h, article := a.desk.Head(), a.desk.Article() != ""
	switch a.desk.Page().Caffeine.View {
	case application.OneOfCaffeine:
		return p.CaffeineTold(h, a.desk.TheToldOfCaffeine(), article, says)
	case application.AllStudies:
		return p.Studies(h, a.desk.TheStudies(), a.view.page)
	case application.OneStudy:
		return p.Study(h, a.desk.TheStudy())
	case application.OneValue:
		return p.Value(h, a.desk.TheValue())
	case application.ThroughEspresso:
		return p.Espresso(h, a.desk.TheEspresso())
	case application.WhatIsMissing:
		return p.Gaps(h, a.desk.TheGaps())
	}
	return p.Caffeine(h, a.desk.TheCaffeinePage(), says)
}

// caffeineTap answers a tap on one of them. The list of the studies opens at the one last looked at.
func (a *pages) caffeineTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	d := a.desk
	do := map[atlas.Act]func(){
		paint.SeeDoor:         func() { d.SeeDoor(s.At) },
		paint.SeeOfCaffeine:   d.SeeOfCaffeine,
		paint.SeeMissing:      func() { d.SeeCaffeine(application.WhatIsMissing) },
		paint.SeeAmount:       func() { d.SeeExperiment(application.TheAmount) },
		paint.SeeStudies:      func() { d.SeeTheStudies(); a.view.page = -1 },
		paint.SeeTab:          func() { d.SeeStudies(s.At == 1) },
		paint.SeeStudy:        func() { d.SeeStudyAt(s.At) },
		paint.SeeBar:          func() { d.SeeBar(s.At) },
		paint.SeeBarBeside:    func() { d.SeeBarBeside(s.At) },
		paint.SeeValue:        func() { d.SeeValueAt(s.At) },
		paint.SeeMarked:       d.SeeMarked,
		paint.SeeMostFirst:    d.SeeMostFirst,
		paint.SeeBasis:        func() { d.SeeBasis(s.At) },
		paint.SeeItsStudy:     d.SeeItsStudy,
		paint.PutInLaboratory: d.PutInTheLaboratory,
		paint.SeeEspresso:     func() { d.SeeCaffeine(application.ThroughEspresso) },
		paint.TurnDial:        func() { d.SeeEspressoStep(application.Dial(s.At/2), s.At%2*2-1) },
		paint.ResetEspresso:   d.ResetEspresso,
		paint.SeeTheEspressos: d.SeeTheEspressos,
		paint.SeeGapWay:       func() { d.SeeGapWay(s.At) },
	}[s.Act]
	if do != nil {
		do()
	}
}
