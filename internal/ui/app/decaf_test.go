package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
	"inkbrew/testkit"
)

func (p drawn) Decaf(h worded.Head, of application.DecafPage) atlas.Drawn {
	return p.Said(p.Painter.Decaf(h, of), "decaf: %s", h.Title)
}

func (p drawn) DecafTold(h worded.Head, of application.PlantTold, says string) atlas.Drawn {
	return p.Said(p.Painter.DecafTold(h, of, says), "way out: %s", h.Title)
}

// atDecaf is the app on the page of the processes, come to from a bookmark.
func atDecaf(t *testing.T) walk {
	r := newRig(t)
	r.store.State.Bookmarks = []application.Page{{Subject: application.Caffeine, Caffeine: application.CaffeineAt{View: application.TakingItOut}}}
	r.start()
	w := walk{r, application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log)}
	w.d.SeeCaffeine(application.TakingItOut)
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	r.Sees("decaf: ")
	return w
}

// FR-001, FR-008: a page of them opens from a bookmark, turns with the tablet and leads back to the
// front page.
func TestDecafOpens(t *testing.T) {
	t.Parallel()
	r := atDecaf(t)
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("decaf: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-062: each process opens, as does the first one sold; one leads to the others and back.
func TestTheWaysThroughDecaf(t *testing.T) {
	t.Parallel()
	w := atDecaf(t)
	page := w.d.TheDecaf()
	for i, one := range page.Processes {
		w.taps(paint.DecafWay, i, "way out", func(d *application.Desk) { d.SeeRef(one.To) })
		w.taps(atlas.Go, atlas.NavFirst, "decaf", first)
	}
	w.taps(paint.DecafFirst, 0, "way out", to(page.First))
	w.taps(paint.DecafTold+paint.ToldSee, 0, "way out", to(w.d.OneWayOutPage().See[0]))
	w.taps(atlas.Move, 1, "way out", next)
	w.taps(atlas.Go, atlas.NavFirst, "decaf", first)
	w.Does(paint.DecafStudies, 0)
	w.Sees("Measured in the cup")
}

// FR-062: what is not known is a step from the processes.
func TestWhatIsMissingIsReached(t *testing.T) {
	t.Parallel()
	w := atDecaf(t)
	w.Does(paint.DecafMissing, 0)
	w.Sees("missing: 3")
}
