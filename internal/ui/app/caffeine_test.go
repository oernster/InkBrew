package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

func (p drawn) Caffeine(h worded.Head, of application.CaffeinePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Caffeine(h, of, says), "caffeine: %s", of.Words)
}

func (p drawn) CaffeineTold(h worded.Head, of application.ToldOfCaffeine, article bool, says string) atlas.Drawn {
	return p.Said(p.Painter.CaffeineTold(h, of, article, says), "of caffeine: %s, %s", h.Title, says)
}

func (p drawn) Studies(h worded.Head, of application.StudiesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Studies(h, of, page), "%s, page %d", h.Title, page)
}

func (p drawn) Study(h worded.Head, of application.StudyPage) atlas.Drawn {
	return p.Said(p.Painter.Study(h, of), "a study: %s, %s, marked %d, most first %v", h.Title, of.Title, of.Chosen, of.MostFirst)
}

func (p drawn) Value(h worded.Head, of application.ValuePage) atlas.Drawn {
	return p.Said(p.Painter.Value(h, of), "a value: %s", of.Value)
}

func (p drawn) Espresso(h worded.Head, of application.EspressoPage) atlas.Drawn {
	return p.Said(p.Painter.Espresso(h, of), "an espresso: %s, %s, run %s", of.Dials[0].Value, of.Dials[2].Value, of.Dials[3].Value)
}

func (p drawn) Gaps(h worded.Head, of []application.GapRow) atlas.Drawn {
	return p.Said(p.Painter.Gaps(h, of), "missing: %d", len(of))
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestCaffeineOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Caffeine)
	r.Sees("caffeine: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("caffeine: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-055, FR-056: the doors and the buttons of the first page lead on; the control at the foot leads back.
func TestFromTheMolecule(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Caffeine)
	for _, one := range []struct {
		act  atlas.Act
		at   int
		sees string
	}{
		{paint.SeeDoor, 0, "Measured in the cup, page "}, {paint.SeeDoor, 1, "Measured in the bean, page "}, {paint.SeeDoor, 2, "an espresso: "},
		{paint.SeeMissing, 0, "missing: 3"}, {paint.SeeOfCaffeine, 0, "of caffeine: Caffeine"},
	} {
		r.Sees("caffeine: ")
		r.Does(one.act, one.at)
		r.Sees(one.sees)
		r.Does(atlas.Go, atlas.NavFirst)
	}
	r.Sees("caffeine: ")
	r.Does(paint.SeeAmount, 0)
	r.Sees("laboratory")
}

// FR-056, FR-057, FR-058: a line of the list opens its study, a bar its value; from there the study again, then
// the list at the study it was left at.
func TestFromTheStudiesToAValue(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Caffeine)
	r.Sees("caffeine: ")
	r.Does(paint.SeeDoor, 1)
	r.Sees("Measured in the bean, page ")
	r.Does(paint.SeeTab, 0)
	r.Sees("Measured in the cup, page ")
	r.Does(paint.SeeStudy, 6)
	r.Sees("a study: One coffee, hot and cold, Caffeine in mg/L of the drink")
	r.Does(paint.SeeValue, 2)
	r.Sees("a value: 1040 ± 70 mg/L")
	r.Does(atlas.Move, 1)
	r.Sees("a value: 1130 ± 50 mg/L")
	r.Does(paint.SeeItsStudy, 0)
	r.Sees("a study: One coffee, hot and cold, Caffeine in mg/L of the drink, marked 3")
	r.Does(paint.SeeStudies, 0)
	r.Sees("Measured in the cup, page -1")
	r.Does(paint.SeeStudy, 6)
	r.Sees("a study: One coffee, hot and cold")
	r.Does(paint.SeeAmount, 0)
	r.Sees("laboratory")
}

// FR-057, FR-076: a bar of many is marked by a tap or by the arrows, sorted by a button; a value goes into the
// laboratory.
func TestAmongManyBars(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Caffeine)
	r.Sees("caffeine: ")
	r.Does(paint.SeeDoor, 0)
	r.Sees("Measured in the cup, page ")
	r.Does(paint.SeeStudy, 0)
	r.Sees("a study: 65 capsules from Italy")
	r.Does(paint.SeeBar, 4)
	r.Sees("marked 4, most first false")
	r.Does(paint.SeeBarBeside, 1)
	r.Sees("marked 5")
	r.Does(paint.SeeMostFirst, 0)
	r.Sees("most first true")
	r.Does(paint.SeeMarked, 0)
	r.Sees("a value: ")
	r.Does(paint.SeeItsStudy, 0)
	r.Sees("a study: 65 capsules from Italy")
	r.Does(paint.SeeStudies, 0)
	r.Sees("Measured in the cup, page ")
	r.Does(paint.SeeStudy, 6)
	r.Sees("a study: One coffee, hot and cold")
	r.Does(paint.SeeValue, 0)
	r.Sees("a value: ")
	r.Does(paint.PutInLaboratory, 0)
	r.Sees("laboratory")
}

// FR-060: the dials of the espresso turn both ways and Reset puts them back; its study has a chart for each size
// of cup.
func TestTurningTheDials(t *testing.T) {
	t.Parallel()
	const flowUp, runUp, runDown = 1, 7, 6
	r := opened(t, application.Caffeine)
	r.Sees("caffeine: ")
	r.Does(paint.SeeDoor, 2)
	r.Sees("an espresso: 2 mL/s, 89 °C, run 1 of 6")
	r.Does(paint.TurnDial, runUp)
	r.Sees("run 2 of 6")
	r.Does(paint.TurnDial, runDown)
	r.Sees("run 1 of 6")
	r.Does(paint.TurnDial, flowUp)
	r.Sees("an espresso: 3 mL/s")
	r.Does(paint.ResetEspresso, 0)
	r.Sees("an espresso: 2 mL/s, 89 °C, run 1 of 6")
	r.Does(paint.SeeTheEspressos, 0)
	r.Sees("a study: Espresso caught part by part, Caffeine in mg in one cup of 20 g")
	r.Does(paint.SeeBasis, 2)
	r.Sees("Caffeine in mg in one cup of 60 g")
}

// FR-061: what is missing leads to what there is of it and to the espresso.
func TestFromWhatIsMissing(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Caffeine)
	r.Sees("caffeine: ")
	r.Does(paint.SeeMissing, 0)
	r.Sees("missing: 3")
	r.Does(paint.SeeEspresso, 0)
	r.Sees("an espresso: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("caffeine: ")
	r.Does(paint.SeeMissing, 0)
	r.Sees("missing: 3")
	r.Does(paint.SeeGapWay, 1)
	r.Sees("a drink: Turkish coffee")
}
