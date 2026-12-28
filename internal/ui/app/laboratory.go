package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// laboratoryPainter draws the pages of the experiments.
type laboratoryPainter interface {
	Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn
}

func (a *pages) laboratory(p Painter, _ string) atlas.Drawn {
	return p.Laboratory(a.desk.Head(), a.desk.TheLaboratory())
}

// laboratoryTap answers a tap on one of them.
func (a *pages) laboratoryTap(_ Painter, s atlas.Spot, _ image.Point) {
	const less, more = -1, 1
	second := s.At == 1 // of the two cups
	switch s.Act {
	case paint.LabSee:
		a.desk.SeeExperiment(application.LaboratoryView(s.At))
	case paint.LabLess:
		a.desk.TapKnob(application.Knob(s.At), less)
	case paint.LabMore:
		a.desk.TapKnob(application.Knob(s.At), more)
	case paint.LabHold:
		if s.At == 1 {
			a.desk.HoldRatio()
		} else {
			a.desk.FreeRatio()
		}
	case paint.LabValue:
		a.desk.SeeTheValue(second)
		a.Leave()
	case paint.LabReset:
		a.desk.ResetExperiment()
	}
}
