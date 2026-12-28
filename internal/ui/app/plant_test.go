package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/paint"
	"inkbrew/testkit"
)

func (p drawn) Plant(h worded.Head, of application.PlantPage) atlas.Drawn {
	return p.Said(p.Painter.Plant(h, of), "plant: %s", h.Title)
}

func (p drawn) PlantSpecies(h worded.Head, of application.SpeciesList, page int) atlas.Drawn {
	return p.Said(p.Painter.PlantSpecies(h, of, page), "species from %d: %s", page, h.Title)
}

func (p drawn) PlantOne(h worded.Head, of application.SpeciesPage, says string) atlas.Drawn {
	return p.Said(p.Painter.PlantOne(h, of, says), "one species: %s", h.Title)
}

func (p drawn) PlantNames(h worded.Head, of application.OtherNamesPage) atlas.Drawn {
	return p.Said(p.Painter.PlantNames(h, of), "other names: %s", h.Title)
}

func (p drawn) PlantThings(h worded.Head, of application.PlantList) atlas.Drawn {
	return p.Said(p.Painter.PlantThings(h, of), "things: %s", h.Title)
}

func (p drawn) PlantCherry(h worded.Head, of application.CherryPage, says string) atlas.Drawn {
	return p.Said(p.Painter.PlantCherry(h, of, says), "cherry: %s", h.Title)
}

func (p drawn) PlantTold(h worded.Head, of application.PlantTold, says string) atlas.Drawn {
	return p.Said(p.Painter.PlantTold(h, of, says), "told: %s", h.Title)
}

// walk is the app beside a desk that is led to where each tap should lead.
type walk struct {
	*rig
	d *application.Desk
}

func walking(t *testing.T, s application.Subject) walk {
	r := opened(t, s)
	w := walk{r, application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log)}
	w.d.Show(s)
	return w
}

// taps does act and sees the page, of a sort, that the desk is led to.
func (w walk) taps(act atlas.Act, at int, sort string, see func(d *application.Desk)) {
	w.T.Helper()
	w.Does(act, at)
	see(w.d)
	w.Sees(sort + ": " + w.d.Head().Title)
}

// to leads the desk along a link.
func to(l application.PlantLink) func(*application.Desk) {
	return func(d *application.Desk) { d.SeeRef(l.To) }
}

// seePlant leads the desk to a page of the plant that is of no one thing.
func seePlant(v application.PlantView) func(*application.Desk) {
	return func(d *application.Desk) { d.SeePlant(v) }
}

// first leads the desk one step back.
func first(d *application.Desk) { d.First() }

// next leads the desk to the thing after.
func next(d *application.Desk) { d.Move(1) }

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestPlantOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Plant)
	r.Sees("plant: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("plant: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-030, FR-031: from the plant to its genus and to the species, from one species to the next, its other
// names and a variety; the list opens again on the page that has the species last looked at.
func TestTheWaysThroughTheSpecies(t *testing.T) {
	t.Parallel()
	w := walking(t, application.Plant)
	w.Sees("plant: ")
	w.taps(paint.PlantGenus, 0, "told", to(w.d.ThePlantPage().Genus))
	w.taps(atlas.Go, atlas.NavFirst, "plant", first)
	w.taps(paint.PlantOpen, int(application.AllSpecies), "species from -1", seePlant(application.AllSpecies))
	rows := w.d.AllTheSpecies().Rows
	w.Does(atlas.Turn, 1)
	w.Sees("species from 1: ")
	row := len(layout.Portrait.Plant.Species.Columns) // the first of the second page
	w.taps(paint.PlantOne, row, "one species", func(d *application.Desk) { d.SeeRef(rows[row].To) })
	w.taps(atlas.Move, 1, "one species", next)
	w.taps(atlas.Go, atlas.NavFirst, "species from -1", first)
	w.Does(paint.PlantOne, row+1)
	w.Sees("one species: " + rows[row+1].Name)
}

// FR-031, FR-032: a species leads to its other names and to what comes from it, which leads to what comes
// from it in turn, its species and its story.
func TestTheWaysOnFromAVariety(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.store.State.Bookmarks = []application.Page{{Subject: application.Plant, Plant: application.PlantAt{View: application.OneSpecies, Species: "arabica"}}}
	r.start()
	w := walk{r, application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log)}
	w.d.SeeSpecies("arabica")
	w.Sees("front")
	w.Does(atlas.Go, atlas.NavBookmarks)
	w.Sees("bookmarks 1")
	w.Does(atlas.Bookmark, 0)
	w.Sees("one species: Coffea arabica")
	w.taps(paint.PlantOpen, int(application.OtherNames), "other names", seePlant(application.OtherNames))
	w.taps(atlas.Go, atlas.NavFirst, "one species", first)
	w.taps(paint.PlantVariety, 0, "told", to(w.d.TheSpecies().Kin[0]))
	bourbon := w.d.OneOfThePlantPage()
	w.taps(paint.PlantTold+paint.ToldSpecies, 0, "one species", to(bourbon.Species))
	w.taps(paint.PlantVariety, 0, "told", to(w.d.TheSpecies().Kin[0]))
	w.taps(paint.PlantTold+paint.ToldKin, 1, "told", to(bourbon.Kin[1]))
	w.taps(paint.PlantTold+paint.ToldSee, 0, "told", to(w.d.OneOfThePlantPage().See[0]))
	w.taps(atlas.Go, atlas.NavFirst, "things", first)
}

// FR-032, FR-034: the lists of varieties and of pests lead to one of each; a pest leads to its story.
func TestTheWaysThroughTheLists(t *testing.T) {
	t.Parallel()
	w := walking(t, application.Plant)
	w.Sees("plant: ")
	w.taps(paint.PlantOpen, int(application.AllPests), "things", seePlant(application.AllPests))
	pests := w.d.TheListOfThePlant()
	w.taps(paint.PlantThing, len(pests.Cards), "told", to(application.PlantLink{To: pests.Rows[0].To}))
	w.taps(atlas.Go, atlas.NavFirst, "things", first)
	w.taps(paint.PlantOpen, int(application.AllVarieties), "things", seePlant(application.AllVarieties))
	w.taps(paint.PlantOpen, int(application.AllPests), "things", seePlant(application.AllPests))
	w.taps(paint.PlantOpen, int(application.AllGrowing), "things", seePlant(application.AllGrowing))
	w.taps(paint.PlantOpen, int(application.AllPests), "things", seePlant(application.AllPests))
	w.taps(paint.PlantThing, 0, "told", to(application.PlantLink{To: pests.Cards[0].To}))
	w.Does(paint.PlantTold+paint.ToldStory, 0)
	w.Sees("history: ")
}

// FR-034: a tap on a layer of the cherry opens it; the other parts and how the bean is made stand beside.
func TestTheWaysThroughTheCherry(t *testing.T) {
	t.Parallel()
	w := walking(t, application.Plant)
	w.Sees("plant: ")
	w.taps(paint.PlantOpen, int(application.TheCherry), "cherry", seePlant(application.TheCherry))
	for i := range w.d.TheCherryPage().Layers {
		w.taps(paint.PlantLayer, i, "told", func(d *application.Desk) { d.SeeLayer(i) })
		w.taps(atlas.Go, atlas.NavFirst, "cherry", first)
	}
	w.taps(paint.PlantPart, 0, "told", to(w.d.TheCherryPage().Others[0]))
	w.taps(atlas.Go, atlas.NavFirst, "cherry", first)
	w.Does(paint.PlantProcess, 0)
	w.Sees("bean: ")
}
