package app

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// Laboratory says its result and its settings.
func (p drawn) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	set := []string{h.Title, of.Result}
	for _, s := range of.Settings {
		set = append(set, s.Value)
	}
	return p.Said(p.Painter.Laboratory(h, of), "laboratory: view %d; %s; held %t", of.View, strings.Join(set, "; "), of.Ratio.Held)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestLaboratoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: view 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("laboratory: view 0")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-071, FR-073: the ratio opens from its card; a tap changes a mass, holds the ratio or frees it and
// Reset puts back the settings of the first start, which are kept.
func TestTheRatioIsSetByTaps(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: view 0")
	r.Does(paint.LabSee, int(application.TheRatio))
	r.Sees("view 1", "1:15; 20 g; 300 g", "held false")
	r.Does(paint.LabMore, int(application.KnobCoffee))
	r.Sees("21 g; 300 g")
	r.Does(paint.LabLess, int(application.KnobCoffee))
	r.Sees("1:15; 20 g; 300 g")
	r.Does(paint.LabHold, 1)
	r.Sees("held true")
	r.Does(paint.LabMore, int(application.KnobCoffee))
	r.Sees("1:15; 21 g; 315 g")
	r.Does(paint.LabHold, 0)
	r.Sees("held false")
	r.Does(paint.LabReset, 0)
	r.Sees("1:15; 20 g; 300 g")
	r.Does(paint.LabSee, int(application.TheDilution))
	r.Sees("view 4")
}

// FR-076: a cup leads to the studies, whence a value is put into it.
func TestACupLeadsToTheStudies(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: view 0")
	r.Does(paint.LabSee, int(application.TheAmount))
	r.Sees("view 3")
	r.Does(paint.LabValue, 1)
	r.Sees("Measured in the cup")
}
