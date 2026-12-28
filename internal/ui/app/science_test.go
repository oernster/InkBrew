package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// Science says which page of the list was asked for, -1 for the one of the principle last looked at.
func (p drawn) Science(h worded.Head, of application.SciencePage, page int, article bool, says string) atlas.Drawn {
	return p.Said(p.Painter.Science(h, of, page, article, says), "science: view %d, page %d, %s.", of.View, page, h.Title)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestScienceOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science: view 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("science: view 0")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// extraction is the place of that principle in the list: the first of the second page.
const extraction = 24

// onExtraction is the app on its page, come to by way of the list.
func onExtraction(t *testing.T) *rig {
	r := opened(t, application.Science)
	r.Sees("science: view 0")
	r.Does(atlas.Turn, 1)
	r.Sees("view 0, page 1")
	r.Does(paint.SciencePrinciple, extraction)
	r.Sees("view 1", "Extraction.")
	return r
}

// FR-063: the list turns to its other pages; a line of it opens its principle, whose foot leads back to
// the page the line is on.
func TestAPrincipleFromTheList(t *testing.T) {
	t.Parallel()
	r := onExtraction(t)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("view 0", "Science.")
	r.Box(paint.SciencePrinciple, extraction) // which is there again
}

// FR-064: a principle leads to its experiment, to what else it names and to the one after it.
func TestWhereAPrincipleLeads(t *testing.T) {
	t.Parallel()
	r := onExtraction(t)
	r.Does(paint.ScienceTry, 0)
	r.Sees("laboratory: ", "Extraction")

	r = onExtraction(t)
	r.Does(atlas.Move, 1)
	r.Sees("Dissolving.")
	r.Does(atlas.Move, -1)
	r.Sees("Extraction.")
	r.Does(paint.ScienceAlso, 0)
	r.Sees("grinds")
}

// FR-065: the beliefs open from the list; one leads to its study and to the page beside it.
func TestABeliefAndWhereItLeads(t *testing.T) {
	t.Parallel()
	for act, to := range map[atlas.Act]string{paint.ScienceStudy: "a study: Three roasts brewed hot and cold", paint.ScienceBeside: "step roast-caffeine: Caffeine and roast"} {
		r := opened(t, application.Science)
		r.Sees("science: view 0")
		r.Does(paint.ScienceBeliefs, 0)
		r.Sees("view 2", "Roast and caffeine.")
		r.Does(act, 0)
		r.Sees(to)
	}
}
