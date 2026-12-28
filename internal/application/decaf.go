package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/subjects"
)

// decafTopic is Caffeine as it answers on the pages of how it is taken out: what is not here is
// answered by the subject's own topic.
type decafTopic struct{ caffeineTopic }

// decafName is what the page of the processes is called.
const decafName = "Decaffeination"

func (t decafTopic) Basis() string { return sourced }

func (t decafTopic) onOne() bool { return t.at().View == OneWayOut }

func (t decafTopic) Heading() string {
	if t.onOne() {
		return t.Subjects.One(t.at().Way).Title
	}
	return decafName
}

func (t decafTopic) Called() string { return t.Heading() }

func (t decafTopic) Reading() string {
	if t.onOne() {
		s := t.Subjects.One(t.at().Way)
		return credits.Article(s.Title, ofSubject(s))
	}
	return ""
}

func (t decafTopic) Credits() string {
	if t.onOne() {
		s := t.Subjects.One(t.at().Way)
		return plantCredit("", ofSubject(s), t.Gallery.One(t.face(s.ID, s.Photographs)))
	}
	out := plantCredit("", t.decafWords(), nil)
	if len(t.leftIn()) > 0 {
		out += " Values: USDA; AFCD, CC BY 4.0."
	}
	return out
}

func (t decafTopic) Matter() (atlas.Thing, bool) {
	if t.onOne() {
		return atlas.Thing{Key: "subject/" + t.at().Way, Name: t.Heading(), Sort: decafName}, true
	}
	return atlas.Thing{}, false
}

// Lead goes from one of them to the page of the processes, from that one to the page of the subject.
func (t decafTopic) Lead() {
	if t.onOne() {
		t.at().View = TakingItOut
		return
	}
	t.caffeineTopic.Lead()
}

// Step goes among the subjects of decaffeination.
func (t decafTopic) Step(n int) {
	if to := t.nextWay(n); t.onOne() && to != "" {
		t.at().Way = to
	}
}

// nextWay is the ID of the one n places on; empty where the list has ended.
func (d *Desk) nextWay(n int) string {
	all := d.Subjects.Of(subjects.Decaffeination)
	at := slices.IndexFunc(all, func(s *subjects.Subject) bool { return s.ID == d.page.Caffeine.Way }) + n
	if at < 0 || at >= len(all) {
		return ""
	}
	return all[at].ID
}

// decafEntries are the ways of taking it out for Find, with the page of the processes.
func (d *Desk) decafEntries() (out []atlas.Findable[Page]) {
	add := func(name string, at CaffeineAt) {
		out = append(out, atlas.Findable[Page]{Name: name, Under: "How caffeine is taken out", Page: Page{Subject: Caffeine, Caffeine: at}})
	}
	add(decafName, CaffeineAt{View: TakingItOut})
	for _, s := range d.Subjects.Of(subjects.Decaffeination) {
		add(s.Title, CaffeineAt{View: OneWayOut, Way: s.ID})
	}
	return out
}

// Solvent is what the caffeine goes into, by the formula under its vessel.
type Solvent struct{ Formula string }

// DecafProcess is a way of taking the caffeine out: what does it, what is told of it and the page with
// the rest.
type DecafProcess struct {
	PlantLink
	Solvents []Solvent
	Told     string
}

// DecafLeft is what a food table has for instant powder as it is and for that without caffeine, in
// milligrams in 100 g as it prints them (FR-062).
type DecafLeft struct {
	Table         string
	Regular, Less DecafValue
}

// DecafValue is one of them: as it is printed, with the number to draw it by.
type DecafValue struct {
	Printed string
	Value   float64
}

// DecafPage is the page of how caffeine is taken out. Never says that none of it is ever all gone; Study
// is what a source found in cups.
type DecafPage struct {
	Processes    []DecafProcess
	Left         []DecafLeft
	Never, Study string
	First        PlantLink // the first process sold; empty for none
}

// neverFree stands under the values: such a coffee is never called free of caffeine.
const neverFree = "Decaffeinated coffee is not free of caffeine. These are values of the powder, not of a cup."

// decafProcesses are the three on the page: the subject of each, a word its sentence there has and what
// is said after it, for a name that the next line does not explain.
var decafProcesses = []struct {
	id, name, has, after string
	in                   []Solvent
}{
	{"decaf-water", "Water", "is a solution", "", []Solvent{{"H₂O"}}},
	{"decaf-carbon-dioxide", "Carbon dioxide", "dissolves into", "", []Solvent{{"CO₂"}}},
	{"decaf-solvents", "Ethyl acetate and dichloromethane", "solvents are", " Methylene chloride is another name of dichloromethane.", []Solvent{{"C₄H₈O₂"}, {"CH₂Cl₂"}}},
}

// decafStudy is the subject that tells what is left in cups; decafFirst that of the first process.
const (
	decafStudy = "decaf-left"
	decafFirst = "decaf-first"
)

// sentenceWith is the first sentence of a subject that has some words in it, else its first; it has none
// for a subject that there is not or that has no sentences.
func (d *Desk) sentenceWith(id, has string) (out cited.Words) {
	s := d.Subjects.One(id)
	if s == nil {
		return out
	}
	for _, w := range s.Words {
		for _, one := range w.Sentences {
			if len(out.Sentences) == 0 || strings.Contains(one, has) {
				out = cited.Words{Sentences: []string{one}, From: w.From}
			}
			if strings.Contains(one, has) {
				return out
			}
		}
	}
	return out
}

func (d *Desk) studyOfCups() cited.Words { return d.sentenceWith(decafStudy, "controlled study") }

// decafWords are all the words of others on the page.
func (d *Desk) decafWords() (out []cited.Words) {
	for _, p := range decafProcesses {
		out = append(out, d.sentenceWith(p.id, p.has))
	}
	return append(out, d.studyOfCups())
}

// leftIn are the values of the two food tables that have both powders.
func (d *Desk) leftIn() (out []DecafLeft) {
	for _, t := range []struct{ table, regular, less string }{
		{"Food table of the United States", "usda_sr-004", "usda_sr-006"}, {"Food table of Australia", "afcd3-001", "afcd3-002"},
	} {
		regular, less := d.Caffeine.Values.One(t.regular), d.Caffeine.Values.One(t.less)
		if regular != nil && less != nil {
			out = append(out, DecafLeft{t.table, DecafValue{regular.Printed, regular.Value}, DecafValue{less.Printed, less.Value}})
		}
	}
	return out
}

// TheDecaf is that page.
func (d *Desk) TheDecaf() DecafPage {
	of := DecafPage{Left: d.leftIn(), Never: neverFree, Study: strings.Join(d.studyOfCups().Sentences, " ")}
	for _, p := range decafProcesses {
		if says := d.sentenceWith(p.id, p.has).Sentences; len(says) > 0 {
			of.Processes = append(of.Processes, DecafProcess{PlantLink{p.name, "subject/" + told.Ref(p.id)}, p.in, says[0] + p.after})
		}
	}
	if d.Subjects.One(decafFirst) != nil {
		of.First = PlantLink{"The first process", "subject/" + decafFirst}
	}
	return of
}

// OneWayOutPage is the page of the way showing, with the others under it.
func (d *Desk) OneWayOutPage() PlantTold {
	here := d.Subjects.One(d.page.Caffeine.Way)
	of := d.toldOfThe(here)
	of.InList = true
	of.Before, of.After = d.nextWay(-1) != "", d.nextWay(1) != ""
	for _, s := range d.Subjects.Of(subjects.Decaffeination) {
		if link := (PlantLink{s.Title, plantRef(s)}); s != here && !slices.Contains(of.See, link) {
			of.See = append(of.See, link)
		}
	}
	return of
}

// decafBehind is what About these figures says of these pages: caffeine has it with its own.
func (d *Desk) decafBehind() []string {
	var all []cited.Words
	for _, s := range d.Subjects.Of(subjects.Decaffeination) {
		all = append(all, ofSubject(s)...)
	}
	return append([]string{
		"What is told of decaffeination is in the words of the sources below." + d.wasRead("They were", "decaffeination") + " The vessels on its page are drawings of InkBrew's own and are not to scale. The caffeine left in instant powder is as two food tables print it: that of the US Department of Agriculture and the Australian Food Composition Database, Release 3." + d.wasRead("Both were", "food-tables"),
	}, credits.Sources(all)...)
}

func (t decafTopic) Behind() (heading string, words []string) { return t.of.String(), t.decafBehind() }
