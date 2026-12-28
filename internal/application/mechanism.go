package application

import (
	"cmp"
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/things"
)

// CutAt is a mechanism that shows cut open: its ID with its stage, from 0. Grinding has those of the
// grinders and Brewing the rest.
type CutAt struct {
	Mechanism string
	Stage     int
}

// mendedCut is at where it is a stage there is of a mechanism that a subject has; the first stage of
// one with no such stage; else none.
func (d *Desk) mendedCut(at CutAt, s Subject) CutAt {
	drawn := d.Mechanisms.Drawn(at.Mechanism)
	if len(drawn) == 0 || d.subjectOfMechanism(at.Mechanism) != s {
		return CutAt{}
	}
	if at.Stage < 0 || at.Stage >= len(drawn) {
		at.Stage = 0
	}
	return at
}

// subjectOfMechanism is Grinding for that of a grinder or of a part of one.
func (d *Desk) subjectOfMechanism(id string) Subject {
	for _, v := range d.Wares.Of(things.Grinder, things.Part) {
		if v.Mechanism == id {
			return Grinding
		}
	}
	return Brewing
}

// cutAt is the part of the page that says which mechanism shows.
func (d *Desk) cutAt() *CutAt {
	if d.page.Subject == Grinding {
		return &d.page.Grinding.CutAt
	}
	return &d.page.Brewing.CutAt
}

// mechanism is the one that shows and stage what is told of its stage.
func (d *Desk) mechanism() *mechanisms.Mechanism { return d.Mechanisms.One(d.cutAt().Mechanism) }
func (d *Desk) stage() mechanisms.Stage          { return d.mechanism().Stages[d.cutAt().Stage] }

// mechanismTopic is a subject as it answers while one of its things is cut open: what is not here is
// answered by the subject's own topic.
type mechanismTopic struct {
	atlas.Topic[Page]
	*Desk
}

func (t mechanismTopic) Heading() string { return t.mechanism().Title }
func (t mechanismTopic) Basis() string   { return schematic }

// Called names the stage too, since each may be kept.
func (t mechanismTopic) Called() string {
	if len(t.mechanism().Stages) == 1 {
		return t.Heading()
	}
	return fmt.Sprintf("%s, stage %d", t.Heading(), t.cutAt().Stage+1)
}

func (t mechanismTopic) Credits() string {
	out := "Drawing: InkBrew."
	if words := t.stage().Words; len(words) > 0 {
		out += " Words: " + inBrief(words) + "."
	}
	return strings.TrimSpace(out + " " + t.mechanism().Credit)
}

// inBrief names the sources of some words: a study by who wrote it and its year.
func inBrief(of []cited.Words) string {
	short := make([]cited.Words, len(of))
	for i, w := range of {
		s := w.From
		if s.Revision == 0 {
			who, _, _ := strings.Cut(s.Name, ", ")
			s.Name, s.Address = who+s.Name[strings.LastIndex(s.Name, ","):], ""
		}
		short[i] = cited.Words{From: s}
	}
	return credits.Line(short)
}

// Reading is the article that the words of any stage are from.
func (t mechanismTopic) Reading() string {
	m := t.mechanism()
	return credits.Article(m.Name, stageWords(m))
}

func stageWords(m *mechanisms.Mechanism) (out []cited.Words) {
	for _, s := range m.Stages {
		out = append(out, s.Words...)
	}
	return out
}

// Step goes a stage on or back and stays at the first and at the last (FR-044).
func (t mechanismTopic) Step(n int) {
	if at := t.cutAt(); at.Stage+n >= 0 && at.Stage+n < len(t.mechanism().Stages) {
		at.Stage += n
	}
}

func (t mechanismTopic) Matter() (atlas.Thing, bool) {
	m := t.mechanism()
	return atlas.Thing{Key: "mechanism/" + m.ID, Name: m.Name, Sort: cutOpen}, true
}

// mechanismsOf are the mechanisms of a subject in their order.
func (d *Desk) mechanismsOf(s Subject) []*mechanisms.Mechanism {
	return d.Mechanisms.Where(func(m *mechanisms.Mechanism) bool { return d.subjectOfMechanism(m.ID) == s })
}

// mechanismEntries are the mechanisms of a subject for Find.
func (d *Desk) mechanismEntries(s Subject) (out []atlas.Findable[Page]) {
	for _, m := range d.mechanismsOf(s) {
		p := Page{Subject: s}
		if s == Grinding {
			p.Grinding = GrindingAt{View: GrinderCutOpen, CutAt: CutAt{Mechanism: m.ID}}
		} else {
			p.Brewing = BrewingAt{View: BrewerCutOpen, CutAt: CutAt{Mechanism: m.ID}}
		}
		out = append(out, atlas.Findable[Page]{Name: m.Title, Under: s.String(), Also: []string{m.Name}, Page: p})
	}
	return out
}

// way is a page that another leads to: what the button says with what it does.
type way struct {
	name string
	see  func()
}

// mechanismWays are the pages a mechanism leads to: each thing that works so, its recipes and whoever
// is told of with it.
func (d *Desk) mechanismWays() (out []way) {
	sorts := map[things.Sort]string{things.Brewer: "Brewer: ", things.Grinder: aGrinder + ": "}
	for _, v := range d.Wares.Where(func(v *things.Thing) bool { return v.Mechanism == d.mechanism().ID }) {
		name := sorts[v.Sort] + v.Named()
		if v.ID == instant {
			name = v.Title
		}
		out = append(out, way{name, func() { d.SeeThing(v.ID) }})
		if n := len(d.Wares.Making(v.ID)); n > 0 {
			out = append(out, way{recipesOf(n), func() { d.SeeRecipesOf(v.ID) }})
		}
		for _, r := range v.See {
			if sort, _ := r.Of(); sort == "person" {
				out = append(out, way{"Person: " + d.RefName(r), func() { d.SeeRef(r) }})
			}
		}
	}
	return out
}

// fewWords are the small numbers as a heading has them.
var fewWords = map[int]string{2: "two", 3: "three", 4: "four", 5: "five", 6: "six", 7: "seven", 8: "eight", 9: "nine"}

func recipesOf(n int) string {
	if n == 1 {
		return "Its recipe"
	}
	return "Its " + cmp.Or(fewWords[n], atlas.Count(n)) + " recipes"
}
