package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
)

func cellNames(of []BeanCell) (out []string) {
	for _, c := range of {
		out = append(out, c.Name)
	}
	return out
}

// FR-035: the page the subject opens on has the steps in order, then roasting; each opens its page.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Bean)
	of := d.TheBeanPage()
	list(t, "four ways", of.Ways, []BeanCell{{"natural", "Natural", "dried whole"}, {"washed", "Washed", "dried in its parchment"}, {"honey", "Honey", "dried in its mucilage"}, {"wet-hulled", "Wet-hulled", "hulled while wet"}})
	list(t, "then", cellNames(of.After), []string{"Fermentation", "Drying", "Hulling", "Sorting", "Grading"})
	list(t, "others", cellNames(of.More), []string{"Carbonic maceration", "Demucilaging", "Monsooned coffee", "Decaffeination", "Kopi luwak"})
	list(t, "heat", cellNames(of.Heat), []string{"Roasting", "Colour", "First crack", "Second crack", "Roast profile"})
	list(t, "more of it", cellNames(of.HeatMore), []string{"Drum roaster", "Hot-air roaster", "Maillard reaction", "Caramelisation", "Torrefacto"})
	for _, c := range slices.Concat(of.Ways, of.After, of.More, of.Heat, of.HeatMore) {
		d.SeeSubject(c.ID)
		same(t, "it opens", d.TheStep().ID, c.ID)
		same(t, "it says something", len(d.TheStep().Told) > 0, true)
	}
}

// FR-035: the arrows go through every step there is, those of the first page in its order.
func TestTheStepsInARow(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("natural")
	all := len(d.Subjects.Of(subjects.Step)) + len(d.Subjects.Of(subjects.Heat))
	seen := map[string]bool{}
	for range all {
		seen[d.TheStep().ID] = true
		d.Move(1)
	}
	same(t, "all of them", len(seen), all)
	same(t, "round again", d.TheStep().ID, "natural")
	d.Move(1)
	same(t, "the second", d.TheStep().ID, "washed")
}

// FR-035, FR-020: a way from the cherry to the bean has its stages, a step with no photograph a few
// marks or neither; none shows a degree of roast, which has a page of its own.
func TestAStep(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("washed")
	of := d.TheStep()
	same(t, "its stages", len(of.Stages), 5)
	same(t, "from the cherry", of.Stages[0], Stage{WholeCherry, "The cherry"})
	same(t, "to the bean", of.Stages[4], Stage{BareBean, "Hulled"})
	list(t, "the ways beside it", cellNames(of.Beside), []string{"Natural", "Honey"})
	list(t, "what belongs to it", of.See.Names(), []string{"Fermentation", "Drying", "Hulling", "Mechanical demucilaging"})
	same(t, "it has photographs", len(of.Shots), 2)
	of.See[0].See()
	same(t, "one of them opens", d.Head().Title, "Fermentation")
	d.SeeSubject("first-crack")
	of = d.TheStep()
	same(t, "in a few marks", of.Marks, true)
	list(t, "where else heat is told of", of.See.Names(), []string{"Eleven degrees of roast", "Four roasts, measured", "Roasting", "Colour"})
	for i, view := range []BeanView{DegreesOfRoast, MeasuredRoasts} {
		of.See[i].See()
		same(t, "it opens", d.Page().Bean.View, view)
	}
	d.SeeSubject("first-crack")
	d.TheStep().See[2].See()
	same(t, "another step", d.TheStep().ID, "roasting")
	degrees := map[string]bool{}
	for _, v := range d.Measured.Degrees.All() {
		degrees[v.Photograph] = true
	}
	for _, s := range append(d.Subjects.Of(subjects.Step), d.Subjects.Of(subjects.Heat)...) {
		d.SeeSubject(s.ID)
		of := d.TheStep()
		same(t, s.ID+" shows no degree of roast", slices.ContainsFunc(of.Shots, func(p StepShot) bool { return degrees[p.ID] }), false)
		same(t, s.ID+" is either drawn or shown", of.Marks && len(of.Shots) > 0, false)
	}
}

// FR-036: eleven degrees of one coffee, one at a time, each in the photographer's Fahrenheit with the
// Celsius worked out; the first is not roasted and the last is at 480 °F.
func TestTheDegrees(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeBean(DegreesOfRoast)
	of := d.TheDegree()
	same(t, "eleven", len(of.All), 11)
	same(t, "the first", of.Name, "Its photographer's name for it: Unroasted.")
	same(t, "names differ", of.NotTheSame, "Names for roasts are not the same everywhere.")
	same(t, "which is worked out", of.Worked, "The photographer gives each temperature in Fahrenheit; the Celsius beside it is worked out.")
	same(t, "none before it", !of.Less && of.More, true)
	same(t, "nothing is told of near it", len(of.Near), 0)
	d.Move(-1)
	same(t, "it stays", d.TheDegree().Place, "1 of 11")
	for range 20 {
		d.Move(1)
	}
	of = d.TheDegree()
	same(t, "the last", of.Fahrenheit+", "+of.Celsius+", "+of.Place, "480 °F, 249 °C, 11 of 11")
	same(t, "none after it", of.Less && !of.More && of.All[10].On, true)
	d.SeeDegreeAt(6)
	of = d.TheDegree()
	same(t, "a crack near it", of.Fahrenheit == "440 °F" && strings.Contains(strings.Join(of.Near, " "), "second crack"), true)
	same(t, "what its bookmark is called", d.Keep() != "" && called(d) == "Eleven degrees of roast: 440 °F", true)
	same(t, "its credit", d.Head().Credit, "Photographs: Dan Bollinger, CC BY-SA 3.0. Words: Wikipedia, CC BY-SA 4.0.")
	same(t, "its article", d.Article() != "", true)
}

func called(d desk) string {
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

// FR-037: four roasts by five measured points each. The page says that nothing between them was
// measured and that the first is the heat of the roaster.
func TestTheRoasts(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeBean(MeasuredRoasts)
	of := d.TheRoasts()
	list(t, "the moments", of.Moments, []string{"Charge temperature", "Turning point", "Yellow phase", "First crack", "Drop/end of roast"})
	var from []string
	for _, l := range of.Lines {
		from = append(from, l.From+", "+l.Sort)
		same(t, "its points", len(l.Points), 5)
		for _, p := range l.Points {
			same(t, "on the chart", p.Minutes <= of.Across.To && p.Celsius >= of.Up.From && p.Celsius <= of.Up.To, true)
		}
	}
	list(t, "the coffees", from, []string{"Mexico, Arabica", "Rwanda, Arabica", "Nicaragua, Robusta", "Indonesia, Robusta"})
	same(t, "a point as printed", of.Lines[0].Points[1].Time+" "+of.Lines[0].Points[1].Heat, "1:33 88.5 °C")
	same(t, "what the line is", of.Joined, "The dashed lines only join the points: nothing between them was measured.")
	same(t, "whose heat it is", of.TheRoaster, "The study takes the first point as the heat of the roaster and the other four as that of the beans.")
	same(t, "its credit", d.Head().Credit, "Bruno and others, 2026, Scientific Reports, Table 3, CC BY 4.0. Names of moments as printed there.")
	same(t, "no article", d.Article(), "")
	d.First()
	same(t, "nor of the steps", d.Article(), "")
	d.SeeBean(MeasuredRoasts)
	before := d.Page()
	d.Move(1)
	same(t, "none beside it", d.Page(), before)
}

// FR-038: the page of kopi luwak says that the animals are caged and that they are force-fed.
func TestKopiLuwak(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("civet")
	told := strings.Join(d.TheStep().Told, " ")
	for _, words := range []string{"battery cages", "force-fed"} {
		same(t, words, strings.Contains(told, words), true)
	}
}

// FR-003, FR-008, FR-014, FR-016: what a page of the bean is called, is from and is found by.
func TestWhatThePagesOfTheBeanAreCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("washed")
	same(t, "drawn and shown", strings.HasPrefix(d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Drawing: InkBrew. Photographs: "), true)
	same(t, "its article", d.Article() != "", true)
	same(t, "the notes of a step", writtenOn(t, d, "subject/washed"), "Washed, Step to the bean")
	d.SeeSubject("maillard")
	same(t, "of roasting", writtenOn(t, d, "subject/maillard"), "The Maillard reaction, Roasting")
	same(t, "no photograph is credited", strings.Contains(d.Head().Credit, "Photograph"), false)
	d.SeeSubject("civet")
	same(t, "one photograph", strings.Contains(d.Head().Credit, " Photograph: "), true)
	for view, key := range map[BeanView]string{DegreesOfRoast: "page/degrees", MeasuredRoasts: "page/roasts"} {
		d.SeeBean(view)
		writtenOn(t, d, key)
	}
	d.SeeBean(TheBean)
	same(t, "back to the steps", d.Head().Title, "Bean")
	same(t, "which has no notes", d.NotesLabel(), "")
	same(t, "found by its name", d.Find("Full city").Rows[0].Under, "Degree of roast")
	same(t, "and by its heat", d.Find("480 °F").Rows[0].Name, "Spanish, 480 °F")
}

// FR-038: where a step's page has room for one of its photographs its credit names that one alone.
func TestTheCreditOfOnePhotograph(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("washed")
	of := d.TheStep()
	same(t, "photographs", len(of.Shots), 2)
	first := d.Gallery.Held([]string{of.Shots[0].ID})[0].Picture
	same(t, "alone", strings.HasSuffix(of.Alone, " Photograph: "+first.Maker+", "+first.Licence+"."), true)
	same(t, "both", strings.Contains(d.Head().Credit, " Photographs: "+first.Maker), true)
	d.SeeSubject("honey")
	same(t, "with none", d.TheStep().Alone, d.Head().Credit)
}
