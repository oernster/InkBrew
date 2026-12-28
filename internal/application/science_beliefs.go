package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/subjects"
)

// beliefTest is what the app sets beside a belief: a title, the values of one study that bear on it and
// where its page leads. Both the values and the page are those of the data.
type beliefTest struct {
	title  string
	values []string
	bar    func(v *caffeine.Value) string // what stands under a bar
	leads  told.Ref
}

// beliefs are they by the ID of the belief.
var beliefs = map[string]beliefTest{
	"belief-dark":          {"Roast and caffeine", []string{"rao2020-004", "rao2020-005", "rao2020-006"}, func(v *caffeine.Value) string { return text.Capital(v.Roast) + " roast" }, "subject/roast-caffeine"},
	"belief-cold-caffeine": {"Cold water and caffeine", []string{"fuller2017-010", "fuller2017-003", "fuller2017-004"}, beliefBrew, "thing/coldbrew"},
	"belief-espresso":      {"Espresso against a mug", []string{"shopsserving2024-001", "shopsserving2024-004"}, func(v *caffeine.Value) string { return v.Method }, "page/amount"},
	"belief-cold-acid":     {title: "Cold brew and acids", leads: "thing/coldbrew"},
}

// beliefOf is that of a subject; one that is not among them has its own title and nothing beside it.
func beliefOf(s *subjects.Subject) beliefTest {
	of := beliefs[s.ID]
	of.title = cmp.Or(of.title, s.Title)
	return of
}

// BeliefPage is a belief beside what was found and under which conditions (FR-065). It never says
// whether the belief holds. What it has no room for stands in About these figures.
type BeliefPage struct {
	Question   string
	Chart      *BeliefChart // nil for none
	Under      string       // the heading of the conditions
	Conditions []atlas.Row
	Words      Passage // those of the study itself, else of the first source
	Remark     string
	Others     []BeliefWords
	Study      string // the button to the study, empty for none
	Leads      string // the button to another page, empty for none
	ScienceStands
}

// BeliefWords is what another source says, under a heading or after its name in a line.
type BeliefWords struct{ Who, Heading, Words string }

// BeliefChart is the values of one study beside each other, from nought to Top.
type BeliefChart struct {
	Title string
	Scale atlas.Scale
	Bars  []BeliefBar
}

// BeliefBar is a value with how far it was spread. Says is it as printed.
type BeliefBar struct {
	Name, Says    string
	Value, Spread float64
}

// beliefTests are the values that stand beside a belief.
func (d *Desk) beliefTests(s *subjects.Subject) (out []*caffeine.Value) {
	for _, id := range beliefOf(s).values {
		if v := d.Caffeine.Values.One(id); v != nil {
			out = append(out, v)
		}
	}
	return out
}

func (d *Desk) beliefPage(s *subjects.Subject) BeliefPage {
	of := BeliefPage{
		Question: s.Title, Leads: d.RefName(beliefOf(s).leads),
		ScienceStands: ScienceStands{Before: d.principleBeside(s, -1) != "", After: d.principleBeside(s, 1) != ""},
	}
	study := ""
	if tests := d.beliefTests(s); len(tests) > 0 {
		study = d.Caffeine.Studies.One(tests[0].Study).Name
		of.Chart, of.Conditions = beliefValues(s, tests), beliefConditions(tests)
		of.Remark = beliefOverlap(tests) + "These values are of this study's coffee, not of your cup."
		of.Study, of.Under = "The study", "Under these conditions"
	} else if len(s.Facts) > 0 {
		of.Under, of.Conditions = "What was measured", principleFacts(s)
	}
	for i, w := range s.Words {
		said := BeliefWords{Who: sourceName(w.From), Heading: sourceName(w.From), Words: strings.Join(w.Sentences, " ")}
		switch said.Who {
		case study:
			said.Heading = "In the study's words"
		case wikipedia:
		default:
			said.Heading += ", in their words"
		}
		if i == 0 {
			of.Words = Passage{said.Heading, said.Words}
			continue
		}
		of.Others = append(of.Others, said)
	}
	return of
}

// beliefBehind is what the page of a belief has no room for, for About these figures: the rest of what
// its values were measured on and what else its sources say, each passage with its source.
func (d *Desk) beliefBehind(s *subjects.Subject) string {
	const between = " "
	some := []string{s.Title}
	if tests := d.beliefTests(s); len(tests) > 0 {
		var of []string
		for _, r := range beliefShared(tests, beliefRest) {
			of = append(of, strings.ToLower(r.Label)+" "+r.Value)
		}
		some = append(some, "The values beside it: "+strings.Join(append(of, beliefNotes(s, tests)...), "; ")+".")
	}
	for _, a := range slices.Concat(s.Also, s.Differ) {
		some = append(some, a.Label+" ("+sourceName(a.Words.From)+"): "+strings.Join(a.Words.Sentences, between))
	}
	return strings.Join(some, between)
}

func beliefValues(s *subjects.Subject, tests []*caffeine.Value) *BeliefChart {
	const steps = 6
	of, most := &BeliefChart{Title: "What one study found: caffeine in " + tests[0].Unit}, 0.
	for _, v := range tests {
		bar := BeliefBar{Name: beliefOf(s).bar(v), Says: v.Printed + " ± " + v.Spread, Value: v.Value, Spread: beliefSpread(v)}
		of.Bars, most = append(of.Bars, bar), max(most, bar.Value+bar.Spread)
	}
	of.Scale = roundScale(most, steps)
	return of
}

// roundScale is a scale from nought in the smallest round steps that reach a value in so many of them or
// fewer.
func roundScale(most float64, steps int) atlas.Scale {
	const ten, slack = 10, 1e-9
	if most <= 0 {
		return atlas.ScaleOf(0, 1, 1, "")
	}
	power := math.Pow(ten, math.Floor(math.Log10(most/float64(steps))))
	for _, by := range []float64{1, 2, 2.5, 4, 5} {
		if n := math.Ceil(most/(by*power) - slack); n <= float64(steps) {
			return atlas.ScaleOf(0, by*power*n, int(n), "")
		}
	}
	n := math.Ceil(most/(ten*power) - slack)
	return atlas.ScaleOf(0, ten*power*n, int(n), "")
}

// beliefSpread is what stands after the ± of a value.
func beliefSpread(v *caffeine.Value) float64 {
	by, _ := strconv.ParseFloat(v.Spread, 64)
	return by
}

// beliefOverlap says that the spreads of all of some values have a part in common, where they have.
func beliefOverlap(of []*caffeine.Value) string {
	low, high := math.Inf(-1), math.Inf(1)
	for _, v := range of {
		low, high = max(low, v.Value-beliefSpread(v)), min(high, v.Value+beliefSpread(v))
	}
	many := map[int]string{2: "two", 3: "three"}[len(of)]
	if low > high || many == "" {
		return ""
	}
	return "The " + many + " spreads overlap. "
}

// beliefCondition is one thing a value was measured under: its name and how it is read, with its unit
// after it.
type beliefCondition struct {
	name, after string
	of          func(*caffeine.Value) string
}

// beliefDrawn are those that the page of a belief has, beliefRest the others.
var (
	beliefDrawn = []beliefCondition{
		{"Brewed in", "", beliefMethod}, {"Dry coffee", labGrams, func(v *caffeine.Value) string { return v.Dose }}, {"Water", "", beliefWater},
		{"Time", "", func(v *caffeine.Value) string { return beliefTime(v.Time) }}, {"Measurements", "", func(v *caffeine.Value) string { return v.Count }}, {"Thin line", "", func(v *caffeine.Value) string { return v.SpreadIs }},
	}
	beliefRest = []beliefCondition{
		{"Sample", "", func(v *caffeine.Value) string { return v.Sample }}, {"Roast", "", func(v *caffeine.Value) string { return v.Roast }},
		{"Grind", "", func(v *caffeine.Value) string { return v.Grind }}, {"Measurements", "", func(v *caffeine.Value) string { return v.Count + " (" + v.CountIs + ")" }},
	}
)

// beliefConditions are how some values were measured. What the study does not say of any is named in one
// line (FR-005).
func beliefConditions(of []*caffeine.Value) []atlas.Row {
	out := beliefShared(of, beliefDrawn)
	var none []string
	for _, c := range beliefDrawn {
		if !slices.ContainsFunc(out, func(r atlas.Row) bool { return r.Label == c.name }) {
			none = append(none, strings.ToLower(c.name))
		}
	}
	if len(none) > 0 {
		out = append(out, atlas.Plain(text.Capital(NotGiven), strings.Join(none, ", ")))
	}
	return out
}

// beliefShared is what some values share of those conditions, else what each had in their order; one that
// is given of none is left out.
func beliefShared(of []*caffeine.Value, all []beliefCondition) (out []atlas.Row) {
	for _, c := range all {
		var some []string
		for _, v := range of {
			if got := c.of(v); got != "" && !slices.Contains(some, got+c.after) {
				some = append(some, got+c.after)
			}
		}
		if len(some) > 0 {
			out = append(out, atlas.Plain(c.name, strings.Join(some, "; ")))
		}
	}
	return out
}

// beliefMethod is what a value was brewed in, with what the data has in brackets after a comma.
func beliefMethod(v *caffeine.Value) string {
	return strings.NewReplacer("cafetiere", "cafetière", " (", ", ", ")", "").Replace(v.Method)
}

// beliefNotes is what a study adds to its values, each after the name of its bar.
func beliefNotes(s *subjects.Subject, of []*caffeine.Value) (out []string) {
	for _, v := range of {
		if v.Note != "" {
			out = append(out, beliefOf(s).bar(v)+": "+v.Note)
		}
	}
	return out
}

// beliefWater is how much water a value was brewed with and how hot it was, in degrees Celsius.
func beliefWater(v *caffeine.Value) string {
	if v.Heat == "" {
		return v.Water
	}
	return strings.TrimSpace(v.Water + " at " + v.Heat + " °C")
}

// beliefBrew is a bar of a brew that was hot or cold for so long.
func beliefBrew(v *caffeine.Value) string {
	how := "Cold, "
	if strings.Contains(v.Method, "hot") {
		how = "Hot, "
	}
	return how + beliefTime(v.Time)
}

// beliefTime is a time as printed; minutes past an hour and a half are read as hours.
func beliefTime(time string) string {
	const longest, hour = 90, 60
	in, of := strings.CutSuffix(time, " min")
	n, err := strconv.Atoi(in)
	switch {
	case !of || err != nil || n <= longest:
		return time
	case n%hour == 0:
		return fmt.Sprintf("%d h", n/hour)
	}
	return fmt.Sprintf("%d h %d min", n/hour, n%hour)
}

// SeeTheStudy shows the study whose values stand beside the belief showing; SeeBeside the page that it
// leads to.
func (d *Desk) SeeTheStudy() {
	if tests := d.beliefTests(d.Subjects.One(d.page.Science.Belief)); len(tests) > 0 {
		d.SeeStudy(tests[0].Study)
	}
}

func (d *Desk) SeeBeside() { d.SeeRef(beliefOf(d.Subjects.One(d.page.Science.Belief)).leads) }

// beliefMeasured says that a study speaks of a belief, else it stands in words of others alone.
func beliefMeasured(s *subjects.Subject) bool {
	return len(beliefOf(s).values) > 0 || slices.ContainsFunc(s.Words, func(w cited.Words) bool { return !strings.HasPrefix(w.From.Name, cited.FromWiki) })
}

// beliefCredit names the study of the values with its number, then the sources of the words on the page,
// those of one licence together.
func (d *Desk) beliefCredit(s *subjects.Subject) string {
	var c creditNames
	if tests := d.beliefTests(s); len(tests) > 0 {
		of := d.Caffeine.Studies.One(tests[0].Study)
		c.add(of.Name+", doi "+of.DOI, of.Licence)
	}
	for _, w := range s.Words {
		c.add(sourceName(w.From), w.From.Licence)
	}
	return c.line()
}
