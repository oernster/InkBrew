package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/subjects"
)

// FR-055: the first page has the atoms of the record, eight of carbon, ten of hydrogen, four of nitrogen and
// two of oxygen, the formula, the molar mass and four doors, each of which leads where it says.
func TestTheMolecule(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Caffeine)
	of := d.TheCaffeinePage()
	var atoms, facts, doors []string
	for _, a := range of.Atoms {
		atoms = append(atoms, fmt.Sprint(a.Count, " ", a.Name))
	}
	for _, f := range of.Facts {
		facts = append(facts, f.Label+" "+f.Value)
	}
	for _, w := range of.Doors {
		doors = append(doors, w.Name+", "+w.Under)
	}
	same(t, "the atoms", strings.Join(atoms, ", "), "8 carbon, 10 hydrogen, 4 nitrogen, 2 oxygen")
	same(t, "all of them", len(of.Molecule.Atoms), 24)
	for _, b := range of.Molecule.Bonds {
		same(t, "a bond joins two of them", of.Molecule.Atom(b.From) != nil && of.Molecule.Atom(b.To) != nil, true)
	}
	same(t, "the figures", strings.Join(facts, ", "), "Formula C₈H₁₀N₄O₂, Molar mass 194.19 g/mol")
	same(t, "the doors", strings.Join(doors, "; "), "Measured in the cup, 15 studies; Measured in the bean, 3 studies; Through an espresso, 48 runs; Decaffeination, four ways to do it")
	same(t, "the words", strings.HasPrefix(of.Words, "The caffeine in coffee beans serves as a toxic substance") && strings.Contains(of.Words, ". Caffeine has evolved"), true)
	same(t, "the other subjects", of.Others, "11 subjects")
	for i, want := range []CaffeineAt{{View: AllStudies}, {View: AllStudies, InTheBean: true}, {View: ThroughEspresso}, {View: TakingItOut}} {
		d := opened()
		d.SeeDoor(i)
		same(t, "where a door leads", d.Page().Caffeine, want)
	}
}

// FR-002, FR-003, FR-012: each page of caffeine is called by what is on it, has its word and its source; the
// first and those of one subject have an article.
func TestTheHeadsOfCaffeine(t *testing.T) {
	t.Parallel()
	for _, one := range []struct {
		see                          func(d desk)
		title, kind, credit, article string
	}{
		{func(d desk) { d.Show(Caffeine) }, "Caffeine", "Sources", "Atoms: PubChem, CID 2519", "Caffeine"},
		{func(d desk) { d.SeeOfCaffeine() }, "Caffeine", "Sources", "Words: Wikipedia, CC BY-SA 4.0. Photograph: ", "Caffeine"},
		{func(d desk) { d.SeeStudies(false) }, "Measured in the cup", "Measured", "Studies: CC BY 4.0; food tables: CC BY 4.0 and CC0.", ""},
		{func(d desk) { d.SeeStudies(true) }, "Measured in the bean", "Measured", "Studies: CC BY 4.0. Each is named", ""},
		{func(d desk) { d.SeeStudy(aStudy) }, "One coffee, hot and cold", "Measured", "Fuller and Rao, 2017, Scientific Reports, doi 10.1038/s41598-017-18247-4, CC BY 4.0.", ""},
		{func(d desk) { d.SeeStudy(theCapsules) }, "65 capsules from Italy", "Measured", "Angelino and others, 2018, ", ""},
		{func(d desk) { d.SeeStudy("usda_sr") }, "Food table of the United States", "Measured", "USDA, SR Legacy, 2018, CC0.", ""},
		{func(d desk) { d.SeeValue(aValue) }, "One value", "Measured", "Fuller and Rao, 2017, ", ""},
		{func(d desk) { d.SeeCaffeine(ThroughEspresso) }, "Through an espresso", "Measured", "Schmieder and others, 2023, ", ""},
		{func(d desk) { d.SeeCaffeine(WhatIsMissing) }, "What is missing", "Measured", "Drawn for InkBrew, not to scale.", ""},
	} {
		d := opened()
		one.see(d)
		h := d.Head()
		same(t, "the title", h.Title, one.title)
		same(t, one.title+": its word", h.Kind, one.kind)
		same(t, one.title+": its source is "+h.Credit, strings.HasPrefix(h.Credit, one.credit), true)
		same(t, one.title+": its article", d.Article(), one.article)
	}
}

// FR-006, FR-016: a value is called by its study and by what it says, in the bookmarks and over its notes;
// a study by who made it.
func TestWhatAValueIsCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeValue(aValue)
	d.Keep()
	d.SeeStudy(aStudy)
	d.Keep()
	d.SeeCaffeine(ThroughEspresso)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the page of runs", rows[0].Name, "Through an espresso")
	same(t, "the study", rows[1].Name, "Fuller and Rao, 2017")
	same(t, "the value", rows[2].Name, "Fuller and Rao, 2017: 1040 ± 70 mg/L")
}

// FR-055, FR-020: each subject of caffeine has its words with the source of each; where one has a photograph
// it says what is on it and whose it is. The arrows go round them.
func TestTheSubjectsOfCaffeine(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Subjects.Of(subjects.Caffeine)
	d.SeeOfCaffeine()
	seen, pictures := map[string]bool{}, 0
	for range all {
		of, v := d.TheToldOfCaffeine(), d.Subjects.One(d.Page().Caffeine.Told)
		seen[v.ID] = true
		var words []string
		sources := 0
		for _, p := range of.Told {
			words = append(words, p.Words)
			if p.Aside {
				sources++
			}
		}
		for _, w := range v.Words {
			same(t, v.ID+" has all of its words", strings.Contains(strings.Join(words, "\n"), strings.Join(w.Sentences, " ")), true)
		}
		want := 0
		if len(v.Words) > 1 {
			want = len(v.Words)
		}
		if len(v.Facts) > 0 {
			want++
		}
		same(t, v.ID+" names the source of each", sources, want)
		same(t, v.ID+" has its figures", len(of.Facts), len(v.Facts))
		if of.Shown != "" {
			pictures++
			same(t, v.ID+" says what is shown and whose it is", of.Shows != "" && strings.Contains(of.Credit, "Photograph: "), true)
		}
		d.Move(1)
	}
	same(t, "all of them", len(seen), len(all))
	same(t, "some have a photograph", pictures > 0, true)
	same(t, "round the end", d.Page().Caffeine.Told, all[0].ID)
	d.Move(-1)
	last := d.Page().Caffeine.Told
	same(t, "round the beginning", last, all[len(all)-1].ID)
	d.Show(Caffeine)
	d.SeeOfCaffeine()
	same(t, "the one last looked at", d.Page().Caffeine.Told, last)
}

// FR-056, FR-059: the studies of the drink and those of the bean, sorted by how many values each has, with
// what each value is of; the page says that no value is of the reader's cup.
func TestTheStudies(t *testing.T) {
	t.Parallel()
	d := opened()
	values := 0
	for _, bean := range []bool{false, true} {
		d.SeeStudies(bean)
		of := d.TheStudies()
		same(t, "which", of.Bean, bean)
		same(t, "the buttons", strings.Join(of.Tabs, "; "), "In the cup, 15; In the bean, 3")
		same(t, "whose", slices.Contains(of.Words, "Every value is of its study's coffee, not of your cup."), true)
		for i, r := range of.Rows {
			values += r.Values
			same(t, r.Name+" is sorted", i == 0 || r.Values <= of.Rows[i-1].Values, true)
			same(t, r.Name+" says what it measured", r.What != "" && r.Per != "", true)
			same(t, r.Name+" says which sort", r.Sort == "amount" || r.Sort == "concentration", true)
			same(t, r.Name+" is of the drink or of the bean", bean, strings.Contains(r.Per, "bean"))
		}
	}
	same(t, "every value is in one", values, len(d.Desk.Caffeine.Values.All()))
	d.SeeStudies(false)
	d.SeeStudyAt(6)
	same(t, "a line opens its study", d.Page().Caffeine.Study, aStudy)
	d.SeeTheStudies()
	same(t, "the list opens at it", d.TheStudies().First, 6)
}

// FR-021: the list a page leads to is that of the study or the value showing; that of the espressos and of
// what is missing is of the drink. An arrow stays in the list and stops at its ends.
func TestFromAStudyToItsList(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeStudy("beansroast2021")
	d.SeeTheStudies()
	same(t, "of a study of beans", d.Page().Caffeine.InTheBean, true)
	d.SeeCaffeine(WhatIsMissing)
	d.SeeTheStudies()
	same(t, "of what is missing", d.Page().Caffeine.InTheBean, false)
	for _, bean := range []bool{false, true} {
		d.SeeStudies(bean)
		rows := d.TheStudies().Rows
		d.SeeStudyAt(0)
		for i := range rows {
			of := d.TheStudy()
			same(t, "an arrow back", of.Before, i > 0)
			same(t, "an arrow on", of.After, i < len(rows)-1)
			same(t, "its place", d.Desk.Caffeine.Studies.One(d.Page().Caffeine.Study).Name, rows[i].Name)
			d.Move(1)
		}
		same(t, "it stays at the last", d.Desk.Caffeine.Studies.One(d.Page().Caffeine.Study).Name, rows[len(rows)-1].Name)
	}
}

// FR-061: moka, Turkish and brewed decaffeinated coffee are named with why there is no sound value; each
// leads on.
func TestWhatIsMissing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCaffeine(WhatIsMissing)
	var names []string
	var ways []string
	for _, g := range d.TheGaps() {
		names = append(names, g.Name)
		same(t, g.Name+" says why", len(g.Words) > 0, true)
		same(t, g.Name+" stands where its first way is", g.At, len(ways))
		ways = append(ways, g.Ways...)
	}
	same(t, "the drinks", strings.Join(names, ", "), "Moka coffee, Turkish coffee, Brewed decaffeinated coffee")
	same(t, "the ways", strings.Join(ways, ", "), "Moka pot, Turkish coffee, Decaffeination, The food table")
	for i, want := range []Subject{Brewing, Hot, Caffeine, Caffeine} {
		d := opened()
		d.SeeGapWay(i)
		same(t, "where it leads", d.Page().Subject, want)
	}
}

// FR-014: the subjects of caffeine, its studies, the runs and what is missing are found, a study by its
// authors, its title or what it measured; each result shows its page.
func TestFindingWhatWasMeasured(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Subjects.Of(subjects.Caffeine)
	want := map[string]CaffeineAt{
		"Measured in the bean": {View: AllStudies, InTheBean: true}, "Through an espresso": {View: ThroughEspresso}, "What is missing": {View: WhatIsMissing},
		of[len(of)-1].Title: {View: OneOfCaffeine, Told: of[len(of)-1].ID}, "capsules from Italy": {View: OneStudy, Study: theCapsules},
	}
	for _, s := range d.Desk.Caffeine.Studies.All() {
		want[s.Name] = CaffeineAt{View: OneStudy, Study: s.ID}
	}
	for typed, at := range want {
		found := slices.ContainsFunc(d.Find(typed).Rows, func(r atlas.Listed) bool {
			d := opened()
			d.Look(r.At)
			return d.Page().Subject == Caffeine && d.Page().Caffeine == at
		})
		same(t, typed+" is found", found, true)
	}
}

const (
	theCapsules = "capsules2018"
	aStudy      = "fuller2017"
	aValue      = "fuller2017-009"
)

// FR-004: About these figures names every study with its address.
func TestBehindTheValues(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Caffeine)
	var all []string
	for _, b := range d.Figures().Body {
		all = append(all, b.Text)
	}
	said := strings.Join(all, "\n")
	for _, s := range d.Desk.Caffeine.Studies.All() {
		same(t, s.ID+" with its address and its licence", strings.Contains(said, s.Address) && strings.Contains(said, s.Licence), true)
	}
}

// FR-016: the notes of a value, of a study and of a subject are apart and each leads back to its page; the
// pages of many things have none. Notes of a value that is not there are not listed.
func TestTheNotesOfCaffeine(t *testing.T) {
	t.Parallel()
	d := opened()
	line := ink.NewBook().With(ink.NewBook().Page().Written(ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 1}, {X: 2, Y: 2}})))
	for _, key := range []string{"value/" + aValue, "value/none", "study/" + aStudy, "subject/caffeine-found"} {
		same(t, "kept", d.books.Write(key, line), nil)
	}
	of := map[string]CaffeineAt{}
	for i, n := range d.Notes() {
		d.OpenNotes(i)
		of[n.Name] = d.Page().Caffeine
		same(t, n.Name+" has the control", d.Head().Notes, "Notes 1")
	}
	same(t, "how many", len(of), 3)
	same(t, "the value", of["Fuller and Rao, 2017: 1040 ± 70 mg/L"].Value, aValue)
	same(t, "the study", of["Fuller and Rao, 2017"].Study, aStudy)
	same(t, "the subject", of["Finding caffeine"].Told, "caffeine-found")
	for _, v := range []CaffeineView{TheCaffeine, AllStudies, ThroughEspresso, WhatIsMissing} {
		d.SeeCaffeine(v)
		same(t, "it has none", d.Head().Notes, "")
	}
}

// valueOf is a value by its ID.
func valueOf(d desk, id string) *caffeine.Value { return d.Desk.Caffeine.Values.One(id) }

// rowOf is what a list of figures says of one.
func rowOf(of []atlas.Row, name string) string {
	for _, r := range of {
		if r.Label == name {
			return r.Value
		}
	}
	return ""
}
