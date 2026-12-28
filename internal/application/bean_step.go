package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/subjects"
)

// Shape is what is left round a bean at a stage, as it is drawn.
type Shape int

const (
	WholeCherry Shape = iota
	InMucilage        // with the parchment under it
	InWater
	InParchment
	BareBean
)

// Stage is one of a way from the cherry to the bean.
type Stage struct {
	Shape Shape
	Words string
}

// stages are those of the four ways; each is what the sentences on its page tell.
var stages = map[string][]Stage{
	"natural":    {{WholeCherry, "The cherry"}, {WholeCherry, "Dried whole"}, {BareBean, "Every layer stripped at once"}},
	"washed":     {{WholeCherry, "The cherry"}, {InMucilage, "Stripped of skin and pulp"}, {InWater, "Fermented, then washed"}, {InParchment, "Dried in its parchment"}, {BareBean, "Hulled"}},
	"honey":      {{WholeCherry, "The cherry"}, {InMucilage, "Stripped of its skin"}, {InMucilage, "Dried in its mucilage"}, {BareBean, "Hulled"}},
	"wet-hulled": {{WholeCherry, "The cherry"}, {InParchment, "In its parchment, still wet"}, {BareBean, "Hulled while wet"}, {BareBean, "Dried bare"}},
}

// inMarks are the steps drawn in a few marks on their own page too, for want of a photograph.
var inMarks = []string{"grading", "first-crack", "second-crack", "roast-profile"}

// What of roasting the pages of no one step show: beside these steps they are a tap away.
var (
	byDegree  = []string{"roasting", "roast-colour", "first-crack", "second-crack"}
	byMinutes = []string{"roasting", "first-crack", "roast-profile"}
)

// StepShot is a photograph on the page of a step.
type StepShot struct{ ID, Shows string }

// StepPage is a step or what heat does (FR-035, FR-038). Stages are empty for one that is no way to
// the bean; Marks says that it is drawn in a few marks. See are the pages that belong to it, Beside
// the other ways where those are pages of another sort.
type StepPage struct {
	ID     string
	Stages []Stage
	Marks  bool
	Told   []string // its sentences, all of them
	Shots  []StepShot
	Alone  string // the credit of a page with room for the first photograph only
	See    atlas.Ways
	Beside []BeanCell
}

func (d *Desk) isDrawn(s *subjects.Subject) bool {
	return len(stages[s.ID]) > 0 || slices.Contains(inMarks, s.ID)
}

// How much a step's page has room for.
const (
	mostStepShots = 2
	mostStepWays  = 4
	mostBeside    = 2
)

// stepShots are the photographs on a step's page; those of the degrees of roast have one of their own.
func (d *Desk) stepShots(s *subjects.Subject) []string {
	var out []string
	for _, id := range s.Photographs {
		if !slices.ContainsFunc(d.Measured.Degrees.All(), degreeShown(id)) {
			out = append(out, id)
		}
	}
	return out[:min(len(out), mostStepShots)]
}

// stepCredit is the credit of a step's page with some photographs on it.
func (d *Desk) stepCredit(s *subjects.Subject, shots []string) string {
	says := "Words: " + credits.Line(s.Words) + "."
	if d.isDrawn(s) {
		says += " " + drawnHere
	}
	if of := d.creditOf(shots); of != "" {
		says += " " + of
	}
	return says
}

// TheStep is the page of the step showing.
func (d *Desk) TheStep() StepPage {
	s := d.step()
	page := StepPage{ID: s.ID, Stages: stages[s.ID], Marks: slices.Contains(inMarks, s.ID)}
	for _, w := range s.Words {
		page.Told = append(page.Told, w.Sentences...)
	}
	shots := d.stepShots(s)
	page.Alone = d.stepCredit(s, shots[:min(len(shots), 1)])
	for _, p := range d.Gallery.Held(shots) {
		page.Shots = append(page.Shots, StepShot{p.ID, p.Shows})
	}
	for _, r := range s.See {
		page.See = page.See.To(d.RefName(r), d.RefName(r), func() { d.SeeRef(r) })
	}
	if slices.Contains(byDegree, s.ID) {
		page.See = page.See.To(degreesName, degreesName, func() { d.SeeBean(DegreesOfRoast) })
	}
	if slices.Contains(byMinutes, s.ID) {
		page.See = page.See.To(roastsName, roastsName, func() { d.SeeBean(MeasuredRoasts) })
	}
	others := d.besides(s)
	if len(s.See) > 0 {
		page.Beside = others[:min(len(others), mostBeside)]
		return page
	}
	for _, c := range others[:min(len(others), mostStepWays-len(page.See))] {
		page.See = page.See.To(c.Name, c.Name, func() { d.SeeSubject(c.ID) })
	}
	return page
}

// The groups that a step in none is put beside.
var nearest = map[subjects.Sort]string{subjects.Step: "bean-after", subjects.Heat: "bean-heat"}

// besides are the other steps of a step's group.
func (d *Desk) besides(s *subjects.Subject) (out []BeanCell) {
	of := cmp.Or(d.Groups.With(groups.Bean, s.ID), d.Groups.One(nearest[s.Sort]))
	for _, id := range of.Members {
		if id != s.ID {
			out = append(out, d.beanCell(d.Subjects.One(id)))
		}
	}
	return out
}
