package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

func (p drawn) Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Mechanism(h, of, says), "mechanism %s, stage %d of %d%s", of.Name, of.Stage+1, len(of.Stages), says)
}

// FR-001, FR-008, FR-044: a page of them opens from a bookmark, steps through its stages by the arrows and by the list,
// keeps the stage as the tablet turns and leads back to the front page.
func TestMechanismOpens(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.store.State.Bookmarks = []application.Page{{Subject: application.Brewing, Brewing: application.BrewingAt{View: application.BrewerCutOpen, CutAt: application.CutAt{Mechanism: "moka"}}}}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	r.Sees("mechanism Moka pot, stage 1 of 3")
	r.Does(atlas.Move, 1)
	r.Sees("mechanism Moka pot, stage 2 of 3")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("mechanism Moka pot, stage 2 of 3")
	r.Does(paint.SeeStage, 2)
	r.Sees("mechanism Moka pot, stage 3 of 3")
	r.Does(atlas.Move, -1)
	r.Sees("mechanism Moka pot, stage 2 of 3")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}
