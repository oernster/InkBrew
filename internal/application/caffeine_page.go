package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/molecules"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/subjects"
)

// CaffeinePage is the page the subject opens on (FR-055): the molecule with how many atoms of each sort
// it has, two sentences and the doors to what was measured. Curve is the espresso drawn on a door. Others
// is the button to the subjects of its own words.
type CaffeinePage struct {
	Molecule *molecules.Molecule
	Atoms    []Atoms
	Facts    []atlas.Row
	Words    string
	Doors    []Door
	Curve    []caffeine.Fraction
	Others   string
}

// Atoms are those of one sort in a molecule.
type Atoms struct {
	Sign, Name string
	Count      int
}

// Door leads to what was measured.
type Door struct{ Name, Under string }

// elements are the atoms of caffeine in the order of its formula.
var elements = []Atoms{{Sign: "C", Name: "carbon"}, {Sign: "H", Name: "hydrogen"}, {Sign: "N", Name: "nitrogen"}, {Sign: "O", Name: "oxygen"}}

// chosen are how the sentences of the plant that the first page has begin.
var chosen = []string{"The caffeine in coffee beans", "Caffeine has evolved"}

// molecule is that of caffeine.
func (d *Desk) molecule() *molecules.Molecule { return &d.Caffeine.Molecules.All()[0] }

// ofThePlant are those sentences with their source.
func (d *Desk) ofThePlant() (out cited.Words) {
	of := d.Subjects.One(thePlant).Words[0]
	out.From = of.From
	for _, s := range of.Sentences {
		for _, c := range chosen {
			if strings.HasPrefix(s, c) {
				out.Sentences = append(out.Sentences, s)
			}
		}
	}
	return out
}

// TheCaffeinePage is that page.
func (d *Desk) TheCaffeinePage() CaffeinePage {
	const facts = 2 // its formula and its mass
	of := CaffeinePage{Molecule: d.molecule(), Words: strings.Join(d.ofThePlant().Sentences, " "), Curve: d.Caffeine.Runs[d.firstRun()].Parts}
	for _, e := range elements {
		for _, a := range of.Molecule.Atoms {
			if a.Sign == e.Sign {
				e.Count++
			}
		}
		of.Atoms = append(of.Atoms, e)
	}
	of.Facts = factsOf(d.Subjects.One(theSubstance))[:facts]
	for _, w := range d.doors() {
		of.Doors = append(of.Doors, w.Door)
	}
	of.Others = atlas.HowMany(len(d.Subjects.Of(subjects.Caffeine)), "subject")
	return of
}

// aDoor is one with where it leads.
type aDoor struct {
	Door
	see func()
}

func (d *Desk) doors() []aDoor {
	return []aDoor{
		{Door{inTheCup, studiesIn(d.studiesOf(false))}, func() { d.SeeStudies(false) }},
		{Door{inTheBean, studiesIn(d.studiesOf(true))}, func() { d.SeeStudies(true) }},
		{Door{throughOne, atlas.HowMany(len(d.Caffeine.Runs), "run")}, func() { d.SeeCaffeine(ThroughEspresso) }},
		{Door{"Decaffeination", spelled[len(d.Caffeine.Solvents.All())] + " ways to do it"}, func() { d.SeeCaffeine(TakingItOut) }},
	}
}

// SeeDoor goes through the door in place i.
func (d *Desk) SeeDoor(i int) { d.doors()[i].see() }

// SeeOfCaffeine shows the subject of its own words last looked at, else the first.
func (d *Desk) SeeOfCaffeine() {
	if d.page.Caffeine.Told == "" {
		d.page.Caffeine.Told = d.Subjects.Of(subjects.Caffeine)[0].ID
	}
	d.SeeCaffeine(OneOfCaffeine)
}

// ToldOfCaffeine is the page of one subject of its own words. Shown is the ID of its photograph, empty
// for none, with what is on it.
type ToldOfCaffeine struct {
	Shown, Shows string
	Facts        []atlas.Row
	Told         []Paragraph
	Credit       string
}

// Paragraph is a paragraph; an aside, such as its source, is smaller.
type Paragraph struct {
	Words string
	Aside bool
}

// TheToldOfCaffeine is that page. Where its words are of more than one source, each source stands over
// its own: a sentence may lean on the one before it. The source of the figures stands last.
func (d *Desk) TheToldOfCaffeine() ToldOfCaffeine {
	v := d.Subjects.One(d.page.Caffeine.Told)
	of := ToldOfCaffeine{Facts: factsOf(v)}
	for _, w := range v.Words {
		if len(v.Words) > 1 {
			of.Told = append(of.Told, Paragraph{Words: credits.Source(w.From, "paper"), Aside: true})
		}
		of.Told = append(of.Told, Paragraph{Words: strings.Join(w.Sentences, " ")})
	}
	for _, a := range v.Also {
		of.Told = append(of.Told, Paragraph{Words: a.Label + ": " + strings.Join(a.Words.Sentences, " ")})
	}
	of.Credit = "Words: " + credits.Line(ofSubject(v)) + "."
	if held := d.Gallery.Held(v.Photographs); len(held) > 0 {
		of.Shown, of.Shows = held[0].ID, held[0].Shows
		of.Credit += " " + credits.Shared(photographed(held[0]))
	}
	if len(v.Facts) > 0 {
		var from []cited.Words
		for _, f := range v.Facts {
			from = append(from, cited.Words{From: f.From})
		}
		of.Told = append(of.Told, Paragraph{Words: "Figures: " + credits.Line(from) + ".", Aside: true})
	}
	return of
}

// factsOf are the figures of a subject, the digits of a formula as it is written.
func factsOf(v *subjects.Subject) (rows []atlas.Row) {
	for _, f := range v.Facts {
		r := atlas.Plain(f.Name, f.Value)
		if f.Name == "Formula" {
			r = atlas.Plain(f.Name, lowerDigits.Replace(f.Value))
		}
		r.Note = f.Note
		rows = append(rows, r)
	}
	return rows
}
