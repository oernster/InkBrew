package application_test

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/internal/domain/subjects"
	"inkbrew/testkit"
)

// setting is the knob named on the page showing.
func (d desk) setting(t *testing.T, which Knob) Setting {
	t.Helper()
	for _, s := range d.TheLaboratory().Settings {
		if s.Knob == which {
			return s
		}
	}
	t.Fatalf("no knob %d", which)
	return Setting{}
}

// experiment is the desk on an experiment with some settings.
func experiment(v LaboratoryView, change func(*LaboratoryAt)) desk {
	d := opened()
	d.SeeExperiment(v)
	d.Set(change)
	return d
}

// FR-071: four experiments to choose from; each has settings with their units, a result, a formula,
// what it takes for granted, what it leaves out, its source and the three others.
func TestEveryExperiment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Laboratory)
	cards := d.TheLaboratory().Cards
	same(t, "the experiments", len(cards), 4)
	for _, c := range cards {
		same(t, "it asks", strings.HasSuffix(c.Asks, "?"), true)
		d.SeeExperiment(c.View)
		of := d.TheLaboratory()
		same(t, c.Name, strings.Contains(d.Head().Title, c.Name), true)
		same(t, "the word for it", d.Head().Kind, "Worked out")
		same(t, "its source", d.Head().Credit != "", true)
		same(t, "its result", of.Label != "" && (of.Result != "" || len(of.Cups) == 2), true)
		same(t, "what stands behind it", of.Told.Formula != "" && of.Told.Letters != "" && of.Told.Granted != "" && of.Told.Leaves != "", true)
		same(t, "the others", len(of.Beside), len(cards)-1)
		for _, s := range of.Settings {
			same(t, s.Label+" has its number and its limits", strings.ContainsAny(s.Value, "0123456789") && strings.Contains(s.Under, " to "), true)
		}
	}
}

// FR-009, FR-011: an experiment that is found opens as it was left.
func TestAnExperimentIsFoundAsItWasLeft(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(TheRatio)
	d.TapKnob(KnobCoffee, 1)
	left := d.Page().Laboratory
	d.Contents()
	d.Look(slices.IndexFunc(d.Things(), func(f atlas.Findable[Page]) bool { return f.Page.Laboratory.View == TheRatio }))
	same(t, "as it was left", d.Page().Laboratory, left)
}

// FR-071: an experiment whose source sentence is not there shows none in its place.
func TestAnExperimentWithNoSentence(t *testing.T) {
	t.Parallel()
	from := testkit.Sources()
	all := slices.Clone(from.Subjects.All())
	all[slices.IndexFunc(all, func(s subjects.Subject) bool { return s.ID == "extraction" })].Words = nil
	from.Subjects = subjects.New(all)
	d := openedOver(from)
	d.SeeExperiment(TheRatio)
	same(t, "no sentence", d.TheLaboratory().Told.Quoted, "")
}

// FR-071: Reset gives one experiment the settings of the first start and leaves the others.
func TestReset(t *testing.T) {
	t.Parallel()
	const up = 1
	d := opened()
	for _, v := range []LaboratoryView{TheRatio, TheExtraction, TheAmount, TheDilution} {
		d.SeeExperiment(v)
		for _, s := range d.TheLaboratory().Settings {
			d.TapKnob(s.Knob, up)
		}
	}
	d.SeeExperiment(TheRatio)
	changed := d.Page().Laboratory
	same(t, "all are changed", changed.Ratio != first.Ratio && changed.Extraction != first.Extraction && changed.Amount != first.Amount && changed.Dilution != first.Dilution, true)
	d.ResetExperiment()
	want := changed
	want.Ratio = first.Ratio
	same(t, "one is as at the first start", d.Page().Laboratory, want)
	for _, v := range []LaboratoryView{TheExtraction, TheAmount, TheDilution} {
		d.SeeExperiment(v)
		d.ResetExperiment()
	}
	want = first
	want.View = TheDilution
	same(t, "all are", d.Page().Laboratory, want)
	same(t, "it is kept", d.own.Experiments.State, want)
}

// FR-072: a step stops at the limit that is written beside it; the arrow that would pass it is not
// offered. The mass of coffee never reaches 0.
func TestAKnobStopsAtItsLimit(t *testing.T) {
	t.Parallel()
	const enough = 500 // steps from any limit to the other
	for which, limits := range map[Knob]struct {
		view        LaboratoryView
		least, most string
		under       string
	}{
		KnobCoffee: {TheRatio, "1 g", "100 g", "1 to 100 g"}, KnobWater: {TheRatio, "10 g", "2000 g", "10 to 2000 g"},
		KnobDry: {TheExtraction, "1 g", "100 g", "1 to 100 g"}, KnobDrink: {TheExtraction, "5 g", "2000 g", "5 to 2000 g"}, KnobSolids: {TheExtraction, "0%", "20%", "0 to 20%"},
		KnobFirstStrong: {TheAmount, "0 mg/100 mL", "400 mg/100 mL", "0 to 400"}, KnobFirstVolume: {TheAmount, "10 mL", "500 mL", "10 to 500 mL"},
		KnobSecondStrong: {TheAmount, "0 mg/100 mL", "400 mg/100 mL", "0 to 400"}, KnobSecondVolume: {TheAmount, "10 mL", "500 mL", "10 to 500 mL"},
		KnobStrong: {TheDilution, "0 mg/100 mL", "400 mg/100 mL", "0 to 400"}, KnobVolume: {TheDilution, "10 mL", "500 mL", "10 to 500 mL"},
	} {
		d := opened()
		d.SeeExperiment(limits.view)
		for range enough {
			d.TapKnob(which, -1)
		}
		s := d.setting(t, which)
		same(t, "the least", s.Value, limits.least)
		same(t, "the limits beside it", s.Under, limits.under)
		same(t, "only up from there", !s.Less && s.More, true)
		for range enough {
			d.TapKnob(which, 1)
		}
		s = d.setting(t, which)
		same(t, "the most", s.Value, limits.most)
		same(t, "only down from there", s.Less && !s.More, true)
		same(t, "a short form where the unit is long", s.Brief.Label != "", strings.Contains(s.Value, "/"))
	}
}

// FR-073: 20 g and 300 g give 1:15; at that ratio 32 g of coffee needs 480 g of water. Grind and time
// do not scale with them.
func TestTheRatioOnItsPage(t *testing.T) {
	t.Parallel()
	d := experiment(TheRatio, func(at *LaboratoryAt) { at.Ratio = laboratory.RatioSet{Coffee: 200, Water: 3000} })
	of := d.TheLaboratory()
	same(t, "the ratio", of.Result, "1:15")
	same(t, "the row of what is set", of.Table.Rows[of.Table.Marked][0], "20 g")
	same(t, "it is free", of.Ratio.Held, false)
	same(t, "the note", strings.Contains(of.Told.Leaves, "Grind and time"), true)
	same(t, "a sentence of the source", strings.HasPrefix(of.Told.Quoted, "Brew ratio describes"), true)
	found := false
	for _, r := range of.Table.Rows {
		found = found || r[0] == "32 g" && r[1] == "480 g"
	}
	same(t, "32 g needs 480 g", found, true)

	d.HoldRatio()
	d.TapKnob(KnobCoffee, 1)
	of = d.TheLaboratory()
	same(t, "it is held", of.Ratio.Held, true)
	same(t, "the ratio stays", of.Result, "1:15")
	same(t, "the water went with it", d.Page().Laboratory.Ratio.Water > 3000, true)
	d.FreeRatio()
	water := d.Page().Laboratory.Ratio.Water
	d.TapKnob(KnobCoffee, 1)
	same(t, "the water stays", d.Page().Laboratory.Ratio.Water, water)
}

// FR-072, FR-073: where the ratio is held, the mass at its limit is named beside the one it holds.
func TestAHeldRatioAtALimit(t *testing.T) {
	t.Parallel()
	const enough = 500
	d := experiment(TheRatio, func(at *LaboratoryAt) { at.Ratio = laboratory.RatioSet{Coffee: 200, Water: 6000}.Hold() })
	for range enough {
		d.TapKnob(KnobCoffee, 1)
	}
	same(t, "what holds the coffee", d.setting(t, KnobCoffee).Under, "water stops: 2000 g")
	same(t, "the water has its own limits", d.setting(t, KnobWater).Under, "10 to 2000 g")
}

// FR-074: 18 g, 36 g and 9% give 18%; 20 g, 260 g and 1.35% give 17.55%. What stays in the grounds is
// not counted and no one value is right.
func TestTheExtractionOnItsPage(t *testing.T) {
	t.Parallel()
	for want, s := range map[string]laboratory.ExtractionSet{"18%": {Coffee: 180, Drink: 360, Solids: 900}, "17.55%": {Coffee: 200, Drink: 2600, Solids: 135}} {
		d := experiment(TheExtraction, func(at *LaboratoryAt) { at.Extraction = s })
		of := d.TheLaboratory()
		same(t, "the extraction", of.Result, want)
		same(t, "nothing is over", of.Drink.Over, "")
		same(t, "the note", strings.Contains(of.Told.Leaves, "wet grounds is not counted") && strings.Contains(of.Told.Leaves, "No one value is right"), true)
		same(t, "a sentence of the source", of.Told.Quoted != "", true)
	}
}

// FR-075: 10 g, 200 g and 6% show that more would be dissolved than there was coffee.
func TestMoreThanThereIsOnItsPage(t *testing.T) {
	t.Parallel()
	of := experiment(TheExtraction, func(at *LaboratoryAt) {
		at.Extraction = laboratory.ExtractionSet{Coffee: 100, Drink: 2000, Solids: 600}
	}).TheLaboratory()
	same(t, "the words", of.Drink.Over, "More would be dissolved than there was coffee.")
	same(t, "the extraction", of.Result, "120%")
	same(t, "how much more", of.Drink.More, "2 g")
}

// FR-076: 150 mg/100 mL in 40 mL gives 60 mg; 40 mg/100 mL in 250 mL gives 100 mg. The stronger cup
// need not be the one that holds more.
func TestTwoCups(t *testing.T) {
	t.Parallel()
	cup := func(strong, volume int) laboratory.Cup { return laboratory.Cup{Strong: strong * 100, Volume: volume} }
	for _, c := range []struct {
		a, b laboratory.Cup
		says string
	}{
		{cup(150, 40), cup(40, 250), "The first is the stronger; the second holds more."},
		{cup(40, 250), cup(150, 40), "The second is the stronger; the first holds more."},
		{cup(100, 100), cup(100, 100), "Both are as strong and hold as much."},
		{cup(100, 100), cup(100, 200), "Both are as strong; the second holds more."},
		{cup(100, 100), cup(50, 200), "The first is the stronger; both hold as much."},
		{cup(100, 200), cup(50, 200), "The first is the stronger and holds more."},
	} {
		of := experiment(TheAmount, func(at *LaboratoryAt) { at.Amount = laboratory.AmountSet{First: c.a, Second: c.b} }).TheLaboratory()
		same(t, "how they compare", of.Compared, c.says)
		if c.a == cup(150, 40) {
			same(t, "the first", of.Cups[0].Holds, "60 mg")
			same(t, "the second", of.Cups[1].Holds, "100 mg")
			same(t, "the smaller is drawn smaller", of.Cups[0].Tall < of.Cups[1].Tall, true)
		}
	}
	for says, of := range map[string]laboratory.Cup{
		"No caffeine, no mark": cup(0, 100), "Less than one mark of 5 mg": cup(1, 100), "1 mark of 5 mg": cup(5, 100), "About 1 mark of 5 mg": cup(6, 100), "12 marks of 5 mg": cup(150, 40), "About 12 marks of 5 mg": cup(61, 100),
	} {
		got := experiment(TheAmount, func(at *LaboratoryAt) { at.Amount.First = of }).TheLaboratory()
		same(t, "its marks", got.Cups[0].Says, says)
	}
}

// FR-076: a value of a study goes into the cup it was asked for; the cup names the study and leads to
// the value until the reader changes it.
func TestAValueOfAStudyInACup(t *testing.T) {
	t.Parallel()
	const value, own = "rao2020-004", "Put in a value of a study"
	d := opened()
	d.SeeExperiment(TheAmount)
	same(t, "of the reader's own", d.TheLaboratory().Cups[1].From, own)
	d.SeeTheValue(true)
	same(t, "it leads to the studies", d.Page().Caffeine.View, AllStudies)
	same(t, "the value goes in", d.SeeValueInTheLaboratory(value), true)
	at := d.Page().Laboratory
	same(t, "the second cup has it", at.SecondValue, value)
	same(t, "the first is as it was", at.Value == "" && at.Amount.First == first.Amount.First, true)
	same(t, "whose it is", d.TheLaboratory().Cups[1].From, "A value of Rao and others, 2020")
	d.SeeTheValue(true)
	same(t, "it leads to the value", d.Page().Caffeine.Value, value)
	d.SeeExperiment(TheAmount)
	d.SeeTheValue(false)
	d.SeeValueInTheLaboratory(value)
	same(t, "the next goes into the first", d.Page().Laboratory.Value, value)
	d.TapKnob(KnobFirstStrong, 1)
	d.TapKnob(KnobSecondStrong, 1)
	at = d.Page().Laboratory
	same(t, "changed, it is nobody's value", at.Value+at.SecondValue, "")
}

// FR-077: 150 mg/100 mL and 40 mL made up to 160 mL give 37.5 mg/100 mL; the 60 mg stay as they were.
func TestTheDilutionOnItsPage(t *testing.T) {
	t.Parallel()
	of := experiment(TheDilution, func(at *LaboratoryAt) { at.Dilution = laboratory.DilutionSet{Strong: 15000, Volume: 40, MadeUp: 160} }).TheLaboratory()
	same(t, "the concentration", of.Result, "37.5 mg/100 mL")
	same(t, "before", of.Facts[0].Value, "60 mg")
	same(t, "after", of.Facts[1].Value, "60 mg")
	same(t, "both ends are marked", len(of.Glasses.Chart.Points), 2)
	none := experiment(TheDilution, func(at *LaboratoryAt) { at.Dilution = laboratory.DilutionSet{Volume: 40, MadeUp: 40} }).TheLaboratory()
	same(t, "nothing in it", none.Result, "0 mg/100 mL")
	same(t, "one end", len(none.Glasses.Chart.Points), 1)
	same(t, "the scale has a height", none.Glasses.Chart.Up.To > 0, true)
}

// FR-078: the last volume stops at the first, which the page says.
func TestNotBelowTheFirstVolume(t *testing.T) {
	t.Parallel()
	const enough = 500
	d := experiment(TheDilution, func(at *LaboratoryAt) { at.Dilution = laboratory.DilutionSet{Strong: 15000, Volume: 40, MadeUp: 160} })
	for range enough {
		d.TapKnob(KnobMadeUp, -1)
	}
	s := d.setting(t, KnobMadeUp)
	same(t, "it stops", s.Value, "40 mL")
	same(t, "its limit", s.Under, "40 to 1000 mL")
	same(t, "it is said", strings.HasSuffix(d.TheLaboratory().Told.Granted, "it stops at 40 mL."), true)
	for range enough {
		d.TapKnob(KnobMadeUp, 1)
	}
	same(t, "and at the other side", d.setting(t, KnobMadeUp).Value, "1000 mL")
}

// FR-079: both experiments with caffeine say that they say nothing of how much to drink.
func TestTheExperimentsAreNoAdvice(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, v := range []LaboratoryView{TheAmount, TheDilution} {
		d.SeeExperiment(v)
		same(t, d.Head().Title, strings.Contains(d.TheLaboratory().Told.Leaves, "says nothing of how much to drink"), true)
	}
}

// mostDigits is what a result may have (NFR-DIGITS-001).
const mostDigits = 4

var number = regexp.MustCompile(`\d+(\.\d+)?`)

// digits are the significant ones of the last number of what a page says.
func digits(says string) int {
	all := number.FindAllString(says, -1)
	if len(all) == 0 {
		return 0
	}
	last := all[len(all)-1]
	whole := !strings.Contains(last, ".")
	last = strings.TrimLeft(strings.ReplaceAll(last, ".", ""), "0")
	if whole {
		last = strings.TrimRight(last, "0")
	}
	return len(last)
}

// NFR-DIGITS-001: no result of an experiment has more than four digits, whatever is set.
func TestTheDigitsOfAResult(t *testing.T) {
	t.Parallel()
	const tries = 3000
	dice := rand.New(rand.NewPCG(1, 2))
	some := func(d laboratory.Dial) int { return d.Least + dice.IntN(d.Most-d.Least+1) }
	d := opened()
	for range tries {
		d.Set(func(at *LaboratoryAt) {
			at.Ratio = laboratory.RatioSet{Coffee: some(laboratory.CoffeeTenths), Water: some(laboratory.WaterTenths)}
			at.Extraction = laboratory.ExtractionSet{Coffee: some(laboratory.CoffeeTenths), Drink: some(laboratory.DrinkTenths), Solids: some(laboratory.SolidsHundredths)}
			at.Amount.First = laboratory.Cup{Strong: some(laboratory.StrongHundredths), Volume: some(laboratory.CupMillilitres)}
			at.Dilution = laboratory.DilutionSet{Strong: some(laboratory.StrongHundredths), Volume: some(laboratory.CupMillilitres)}.WithMadeUp(some(laboratory.MadeUpMillilitres))
		})
		var shown []string
		d.SeeExperiment(TheRatio)
		of := d.TheLaboratory()
		shown = append(shown, strings.TrimPrefix(of.Result, "1:"))
		for _, r := range of.Table.Rows {
			shown = append(shown, r[1])
		}
		d.SeeExperiment(TheExtraction)
		of = d.TheLaboratory()
		shown = append(shown, of.Result, of.Facts[0].Value, of.Drink.More)
		for _, r := range of.Table.Rows {
			shown = append(shown, r[len(r)-1])
		}
		d.SeeExperiment(TheAmount)
		shown = append(shown, d.TheLaboratory().Cups[0].Holds)
		d.SeeExperiment(TheDilution)
		of = d.TheLaboratory()
		shown = append(shown, strings.TrimSuffix(of.Result, " mg/100 mL"), of.Facts[0].Value, of.Glasses.Chart.Points[0].Says)
		for _, s := range shown {
			if digits(s) > mostDigits {
				t.Fatalf("%q has more than %d digits", s, mostDigits)
			}
		}
	}
}
