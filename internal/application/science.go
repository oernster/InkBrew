package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/subjects"
)

// ScienceView is a page of this subject. What is kept has its number, so a new one goes at the end.
type ScienceView int

const (
	AllPrinciples ScienceView = iota // group by group, on as many pages as they take
	OnePrinciple
	OneBelief
	scienceViews
)

// ScienceAt is where the reader is among the principles. Principle and Belief are the IDs of those
// last looked at.
type ScienceAt struct {
	View              ScienceView
	Principle, Belief string
}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at ScienceAt) with(from ScienceAt) ScienceAt {
	at.View = from.View
	switch from.View {
	case OnePrinciple:
		at.Principle = from.Principle
	case OneBelief:
		at.Belief = from.Belief
	}
	return at
}

// scienceTopic is the desk as this subject uses it.
type scienceTopic struct{ ofOne }

func (t scienceTopic) at() *ScienceAt { return &t.page.Science }

// one is what the page showing is about; nil for the list.
func (t scienceTopic) one() *subjects.Subject {
	switch at := t.at(); at.View {
	case OnePrinciple:
		return t.Subjects.One(at.Principle)
	case OneBelief:
		return t.Subjects.One(at.Belief)
	}
	return nil
}

func (t scienceTopic) Heading() string {
	switch s := t.one(); {
	case s == nil:
		return t.of.String()
	case s.Sort == subjects.Belief:
		return beliefOf(s).title
	default:
		return s.Title
	}
}

func (t scienceTopic) Called() string {
	if s := t.one(); s != nil {
		return s.Title
	}
	return t.of.String()
}

// Basis is Schematic where the app has drawn the thing (FR-064) and Measured where a study tested it.
func (t scienceTopic) Basis() string {
	switch s := t.one(); {
	case s == nil:
		return sourced
	case s.ID == extractionID:
		return schematic
	case s.Sort == subjects.Belief && beliefMeasured(s):
		return measuredHere
	}
	return sourced
}

func (t scienceTopic) Credits() string {
	switch s := t.one(); {
	case s == nil:
		return drawnForInkBrew
	case s.Sort == subjects.Belief:
		return t.beliefCredit(s)
	default:
		return t.principleCredit(s)
	}
}

// Reading is the article about the principle or the belief, of those its words are from.
func (t scienceTopic) Reading() string {
	if s := t.one(); s != nil {
		return credits.Article(s.Title, allWordsOf(s))
	}
	return ""
}

func (t scienceTopic) Matter() (atlas.Thing, bool) {
	s := t.one()
	if s == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "subject/" + s.ID, Name: s.Title, Sort: scienceSort(s)}, true
}

// scienceSort is what a principle or a belief is called in a list.
func scienceSort(s *subjects.Subject) string {
	if s.Sort == subjects.Belief {
		return "A belief that was tested"
	}
	return "A principle"
}

func (t scienceTopic) Mend(p *Page) {
	at := &p.Science
	at.Principle = t.subjectOf(at.Principle, []subjects.Sort{subjects.Science})
	at.Belief = t.subjectOf(at.Belief, []subjects.Sort{subjects.Belief})
	if at.View < 0 || at.View >= scienceViews || at.View == OnePrinciple && at.Principle == "" || at.View == OneBelief && at.Belief == "" {
		at.View = AllPrinciples
	}
}

func (t scienceTopic) Enter() { t.at().View = AllPrinciples }
func (t scienceTopic) Lead()  { t.at().View = AllPrinciples }

// Step goes among the principles in the order they are listed, else among the beliefs.
func (t scienceTopic) Step(n int) {
	if s := t.one(); s != nil {
		if to := t.principleBeside(s, n); to != "" {
			t.SeeSubject(to)
		}
	}
}

// principleBeside is the one n places from s; empty where there is none.
func (d *Desk) principleBeside(s *subjects.Subject, n int) string {
	all := d.principleSteps(s.Sort)
	i := slices.Index(all, s.ID)
	if i < 0 || i+n < 0 || i+n >= len(all) {
		return ""
	}
	return all[i+n]
}

// principleSteps are the principles or the beliefs in their order. What roasting does stands in the list as
// well but its pages are the bean's.
func (d *Desk) principleSteps(sort subjects.Sort) (out []string) {
	if sort == subjects.Belief {
		for _, s := range d.Subjects.Of(sort) {
			out = append(out, s.ID)
		}
		return out
	}
	for _, g := range d.Groups.Of(groups.Science) {
		for _, id := range g.Members {
			if s := d.Subjects.One(id); s != nil && s.Sort == sort {
				out = append(out, id)
			}
		}
	}
	return out
}

// SeeBeliefs shows the belief last looked at, else the first.
func (d *Desk) SeeBeliefs() {
	id := d.page.Science.Belief
	if all := d.principleSteps(subjects.Belief); id == "" && len(all) > 0 {
		id = all[0]
	}
	if id != "" {
		d.SeeSubject(id)
	}
}

// Entries are the principles and the beliefs, each found by the name of its article as well.
func (t scienceTopic) Entries() (out []atlas.Findable[Page]) {
	for _, s := range t.Subjects.All() {
		at := ScienceAt{View: OnePrinciple, Principle: s.ID}
		switch s.Sort {
		case subjects.Science:
		case subjects.Belief:
			at = ScienceAt{View: OneBelief, Belief: s.ID}
		default:
			continue
		}
		var also []string
		if article := credits.Article(s.Title, allWordsOf(&s)); article != "" && article != s.Title {
			also = []string{article}
		}
		out = append(out, atlas.Findable[Page]{Name: s.Title, Under: t.of.String() + ": " + scienceSort(&s), Also: also, Page: Page{Subject: Science, Science: at}})
	}
	return out
}

func (t scienceTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, s := range t.Subjects.All() {
		if s.Sort == subjects.Science || s.Sort == subjects.Belief {
			of = append(of, allWordsOf(&s)...)
		}
	}
	words = []string{
		"The words are whole sentences of the sources named here. The lines under the names in the list and the labels are our own.",
		"The drawing of extraction explains; it is not to scale. The examples beside it are worked out on the tablet.",
		"A belief stands beside what a study found and how it was measured. What one study found holds for its own coffee.",
	}
	for _, s := range t.Subjects.Of(subjects.Belief) {
		words = append(words, t.beliefBehind(s))
	}
	return t.of.String(), append(words, credits.Sources(of)...)
}

// allWordsOf is everything a subject takes from a source, its figures too, each with that source.
func allWordsOf(s *subjects.Subject) (of []cited.Words) {
	of = append(of, s.Words...)
	for _, a := range slices.Concat(s.Also, s.Differ) {
		of = append(of, a.Words)
	}
	for _, f := range s.Facts {
		if f.From.Name != "" {
			of = append(of, cited.Words{From: f.From})
		}
	}
	if s.Table != nil {
		of = append(of, cited.Words{From: s.Table.From})
	}
	if s.Formula != nil {
		of = append(of, cited.Words{From: s.Formula.From})
	}
	return of
}
