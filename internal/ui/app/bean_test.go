package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

func (p drawn) Bean(h worded.Head, of application.BeanPage) atlas.Drawn {
	return p.Said(p.Painter.Bean(h, of), "bean: %s first", of.Ways[0].Name)
}

func (p drawn) Step(h worded.Head, of application.StepPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Step(h, of, says), "step %s: %s", of.ID, h.Title)
}

func (p drawn) Degree(h worded.Head, of application.DegreePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Degree(h, of, says), "degree %s: %s", of.Place, of.Fahrenheit)
}

func (p drawn) Roasts(h worded.Head, of application.RoastsPage) atlas.Drawn {
	return p.Said(p.Painter.Roasts(h, of), "roasts: %d", len(of.Lines))
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestBeanOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Bean)
	r.Sees("bean: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("bean: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-035: each step on the page opens its own.
func TestEachStepOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Bean)
	r.Sees("bean: ")
	for _, c := range []struct {
		act  atlas.Act
		at   int
		sees string
	}{
		{paint.SeeWays, 1, "step washed: "}, {paint.SeeAfter, 0, "step fermentation: "}, {paint.SeeMore, 4, "step civet: "}, {paint.SeeHeat, 2, "step first-crack: "}, {paint.SeeHeatMore, 0, "step "},
	} {
		r.Does(c.act, c.at)
		r.Sees(c.sees)
		r.Does(atlas.Go, atlas.NavFirst)
		r.Sees("bean: ")
	}
}

// FR-035: a step leads to those beside it and to what belongs to it.
func TestAStepLeadsOn(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Bean)
	r.Sees("bean: ")
	r.Does(paint.SeeWays, 1)
	r.Sees("step washed: ")
	r.Does(paint.SeeStepWay, 0)
	r.Sees("step fermentation: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("bean: ")
	r.Does(paint.SeeWays, 1)
	r.Sees("step washed: ")
	r.Does(paint.SeeBeside, 0)
	r.Sees("step natural: ")
}

// FR-036, FR-037: a degree opens from its bean and from the arrows; the measured roasts and what a
// profile is are a tap on.
func TestTheRoasts(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Bean)
	r.Sees("bean: ")
	r.Does(paint.SeeDegrees, 0)
	r.Sees("degree 1 of 11: 75 °F")
	r.Does(paint.SeeDegree, 10)
	r.Sees("degree 11 of 11: 480 °F")
	r.Does(paint.SeeRoasts, 0)
	r.Sees("roasts: 4")
	r.Does(paint.SeeProfile, 0)
	r.Sees("step roast-profile: ")
}
