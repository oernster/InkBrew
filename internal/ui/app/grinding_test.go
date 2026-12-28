package app

import (
	"image"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
	"inkbrew/testkit"
)

func (p drawn) Grinding(h worded.Head, of application.GrindingPage) atlas.Drawn {
	return p.Said(p.Painter.Grinding(h, of), "grinders")
}

func (p drawn) Grinder(h worded.Head, of application.GrinderPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Grinder(h, of, says), "grinder %s%s", of.ID, says)
}

func (p drawn) Grinds(h worded.Head, of application.GrindsPage) atlas.Drawn {
	return p.Said(p.Painter.Grinds(h, of), "grinds")
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestGrindingOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Grinding)
	r.Sees("grinders")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("grinders")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-021, FR-040, FR-041: each place of the grinders' pages leads where it says; the page of one stays as the
// tablet turns.
func TestTheWaysOfGrinding(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Grinding)
	r.Sees("grinders")
	r.Does(paint.SeeHandGrinder, 1)
	r.Sees("grinder boxmill")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("grinder boxmill")
	r.Does(atlas.Move, 1)
	r.Sees("grinder wheelmill")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("grinders")
	r.Does(paint.SeeMotorGrinder, 0)
	r.Sees("grinder bladegrinder")
	r.Does(paint.CutGrinderOpen, 0)
	r.Sees("mechanism Blade grinder, stage 1 of 1")
	r.Does(paint.FollowMechanism, 0)
	r.Sees("grinder bladegrinder")
	r.Does(paint.FollowGrinder, 0)
	r.Sees("grinds")
	r.Does(paint.SeeBurrsAtWork, 0)
	r.Sees("mechanism Burrs, flat and conical, stage 1 of 2")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("grinders")
	r.Does(paint.SeeBurrs, 0)
	r.Sees("grinder burrs")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("grinders")
	r.Does(paint.SeeGrinds, 0)
	r.Sees("grinds")
}

// FR-009, FR-041: the measured grinds lead to the brewer they were drawn through and to the experiment.
func TestWhereTheGrindsLead(t *testing.T) {
	t.Parallel()
	for act, want := range map[atlas.Act]func(application.Page) bool{
		paint.SeeTheCone:    func(p application.Page) bool { return p.Subject == application.Brewing },
		paint.SeeExtraction: func(p application.Page) bool { return p.Subject == application.Laboratory },
	} {
		d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), &commonkit.Kept[worded.State[application.Page]]{}, &shots.Notebooks{}, &commonkit.Log{})
		d.SeeGrinds()
		(&pages{desk: d}).grindingTap(nil, atlas.Spot{Act: act}, image.Point{})
		if !want(d.Page()) {
			t.Errorf("%d leads to %+v", act, d.Page())
		}
	}
}
