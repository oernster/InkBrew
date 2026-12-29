package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/caffeine"
)

// charts goes through every chart there is: each study for each of its bases.
func charts(d desk, do func(s caffeine.Study, basis string, of StudyPage)) {
	for _, s := range d.Desk.Caffeine.Studies.All() {
		for i, basis := range d.Desk.Caffeine.Bases(s.ID) {
			d.SeeStudy(s.ID)
			d.SeeBasis(i)
			do(s, basis, d.TheStudy())
		}
	}
}

// FR-057, NFR-DIGITS-001: a chart holds the values of one study and one basis, each as it is printed and at
// its place on one scale from nought; every value is in one chart, under a name no other has.
func TestOneStudyAndOneBasis(t *testing.T) {
	t.Parallel()
	d := opened()
	shown := map[string]int{}
	charts(d, func(s caffeine.Study, basis string, of StudyPage) {
		names := map[string]bool{}
		for i, b := range of.Bars {
			d.SeeValueAt(i)
			v := valueOf(d, d.Page().Caffeine.Value)
			shown[v.ID]++
			same(t, v.ID+" is of the study", v.Study, s.ID)
			same(t, v.ID+" is of the basis", v.Basis, basis)
			same(t, v.ID+" is of the unit", strings.Contains(of.Title, strings.Split(v.Unit, "/")[0]), true)
			same(t, v.ID+" as printed", strings.HasPrefix(b.Value, v.Printed) && strings.HasSuffix(b.Value, v.Spread), true)
			same(t, v.ID+" to draw", b.At, v.Value)
			same(t, v.ID+" stands on the scale", b.Low >= of.Scale.From && b.High <= of.Scale.To, true)
			same(t, v.ID+" has its spread", b.High > b.Low, v.Spread != "" && strings.Trim(v.Spread, "0.") != "")
			name := b.Group + ", " + b.Name
			same(t, name+" is named once", b.Name == "" || names[name], false)
			names[name] = true
			d.SeeItsStudy()
		}
		same(t, s.ID+" begins at nought", of.Scale.From, 0)
	})
	for _, v := range d.Desk.Caffeine.Values.All() {
		same(t, v.ID+" is in one chart", shown[v.ID], 1)
	}
}

// FR-057, FR-059: each chart says whether its values are an amount or a concentration, what neither can tell,
// that they are of the study's coffee and what the spread is.
func TestWhatAChartSays(t *testing.T) {
	t.Parallel()
	d := opened()
	charts(d, func(s caffeine.Study, basis string, of StudyPage) {
		words := strings.Join(of.Words, " ")
		amount := strings.Contains(basis, "cup") || strings.Contains(basis, "serving") || strings.Contains(basis, "capsule") || strings.Contains(basis, "drawn into")
		same(t, s.ID+" says which: "+basis, of.Sort, map[bool]string{true: "an amount", false: "a concentration"}[amount])
		same(t, s.ID+" is not of the reader's cup", strings.Contains(words, "coffee, not of your cup."), true)
		same(t, s.ID+" says what it cannot tell", strings.Contains(words, " nothing of "), true)
		same(t, s.ID+" says of its spread", strings.Contains(words, "spread"), true)
	})
	for study, want := range map[string]string{
		aStudy:                 "The line across the end of each bar is the spread: the 95% confidence interval.",
		"ultrasound2022":       "The line across the end of each bar is the spread. The paper never says what its ± is.",
		"usda_sr":              "The source gives no spread for these values.",
		"espressokinetics2023": "The paper gives the spread in per cent: it stands with each value.",
		theCapsules:            "The spread is the standard deviation. Nine capsules hold less than 5 mg: the decaffeinated ones.",
	} {
		d.SeeStudy(study)
		same(t, study+"'s spread", d.TheStudy().Words[0], want)
	}
}

// FR-057: nine of the capsules were decaffeinated and each of those held less than 5 mg, as the page says.
func TestTheDecaffeinatedCapsules(t *testing.T) {
	t.Parallel()
	const little, nine = 5, 9
	n := 0
	for _, v := range opened().Desk.Caffeine.Of(theCapsules) {
		same(t, v.ID+" holds little where it was taken out", v.Value < little, v.Decaf)
		if v.Decaf {
			n++
		}
	}
	same(t, "how many", n, nine)
}

// FR-057: what all the values of a chart share stands beside it, each way of brewing with its own; what the
// coffee was is not given where the paper does not say.
func TestWhatTheyShare(t *testing.T) {
	t.Parallel()
	d := opened()
	for study, want := range map[string]string{
		aStudy:           "Coffee: Kona, Hawaii; Species: Arabica; Dry coffee: 35.0 g; Water: 350 mL; Cold steeped at: 21 to 25 °C; Hot cafetière at: 98 °C; Samples: 6: 3 brews, each measured twice; Analysis: HPLC",
		"icedrip2025":    "Coffee: Yunnan, China; Species: Arabica; Roast: medium; Grind: 250 to 595 µm; Dry coffee: 40 g; Cold water: 400 g; Ice drip water: 300 g and 100 g of ice; Cold steeped for: 24 h; Ice drip dripped for: 6 h; Cold steeped at: 4 °C; Ice drip dripped at: 20 ± 3 °C; Samples: 3 readings; Analysis: HPLC",
		"threebrews2021": "Species: Arabica; Cold coffee in water: 300 g in 5000 mL; V60 coffee in water: 21 g in 350 mL; Cold steeped for: 24 h; V60 poured for: 3.5 min; Cold steeped at: 10 °C, with water of 19.3 °C; V60 poured at: 96 °C; Samples: 6, as the paper prints it; Analysis: HPLC; Roast and grind: not given",
		theCapsules:      "Drink made: 47.7 ± 3.5 mL; Way of brewing: capsule espresso; Samples: 4: 2 capsules from each of 2 lots; Analysis: UHPLC-MS/MS; Coffee, roast and grind: not given",
		"threecups2021":  "Samples: 10 samples of each kind, each measured 3 times; Analysis: UHPLC-MS",
	} {
		d.SeeStudy(study)
		var rows []string
		for _, r := range d.TheStudy().Shared {
			rows = append(rows, strings.TrimSpace(r.Label+" "+r.Note)+": "+r.Value)
		}
		same(t, study, strings.Join(rows, "; "), want)
	}
}

// FR-057: what was brewed cold is told from what was brewed hot; what stood cold for longer from what did not.
func TestTheFillsOfTheBars(t *testing.T) {
	t.Parallel()
	d := opened()
	fills := map[BarFill]int{}
	charts(d, func(s caffeine.Study, _ string, of StudyPage) {
		for _, b := range of.Bars {
			fills[b.Fill]++
			if strings.HasPrefix(strings.ToLower(b.Name), "cold") {
				same(t, s.ID+" "+b.Name, b.Fill == ColdBar || b.Fill == LongerBar, true)
			}
			if strings.HasPrefix(strings.ToLower(b.Name), "hot") {
				same(t, s.ID+" "+b.Name, b.Fill, HotBar)
			}
		}
	})
	same(t, "there are bars of every sort", len(fills), 4)
	d.SeeStudy(aStudy)
	of := d.TheStudy().Bars
	same(t, "the first", fmt.Sprint(of[0].Name, of[0].Fill == ColdBar), "cold, 6 h 40 mintrue")
	same(t, "the longer", fmt.Sprint(of[1].Name, of[1].Fill == LongerBar), "cold, 24 htrue")
}

// FR-057: a study of many values marks one of them, the highest at first; the arrows beside it and a tap on a
// bar mark another. Sorted, the highest stands first and the same value stays marked.
func TestAStudyOfMany(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeStudy(theCapsules)
	of := d.TheStudy()
	same(t, "it is of many", of.Many, true)
	same(t, "the marked one", of.Marked.Label+": "+of.Marked.Value, "Capsule C-48, the marked bar: 207.99 ± 4.20 mg")
	for _, b := range of.Bars {
		same(t, "none is higher", b.At <= of.Bars[of.Chosen].At, true)
	}
	d.SeeBarBeside(1)
	same(t, "the next", d.TheStudy().Marked.Label, "Capsule D-49, the marked bar")
	d.SeeMostFirst()
	sorted := d.TheStudy()
	same(t, "sorted", slices.IsSortedFunc(sorted.Bars, func(a, b StudyBar) int { return int(max(-1, min(1, (b.At-a.At)*1000))) }), true)
	same(t, "the same is marked", sorted.Marked.Label, "Capsule D-49, the marked bar")
	d.SeeMostFirst()
	d.SeeBar(0)
	d.SeeBarBeside(-1)
	first := d.TheStudy()
	same(t, "at the first it stays", first.Chosen, 0)
	same(t, "no arrow back", first.Marked.Less, false)
	same(t, "one on", first.Marked.More, true)
	d.SeeMarked()
	same(t, "the marked value opens", d.Page().Caffeine.Value, "capsules2018-001")
	d.SeeStudy("infusions2021")
	same(t, "one with a unit of its own", d.TheStudy().Marked.Value, "78.30 ± 0.34 mg/100 mL")
}

// FR-057: the cups of the espressos are of three sizes, each a chart of its own.
func TestTheSizesOfACup(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeTheEspressos()
	same(t, "the sizes", strings.Join(d.TheStudy().Bases, "; "), "Cup of 20 g; Cup of 40 g; Cup of 60 g")
	for i := range d.TheStudy().Bases {
		d.SeeBasis(i)
		of := d.TheStudy()
		same(t, "the one showing", of.Basis, i)
		same(t, "its values", len(of.Bars), 15)
		d.SeeValueAt(3)
		same(t, "it stands among those of its size", strings.HasPrefix(d.TheValue().Beside.Title, "Among the 15 values of this size of cup, in mg"), true)
		d.SeeItsStudy()
		same(t, "back to its size", d.Page().Caffeine.Basis, i)
	}
	d.SeeStudy(aStudy)
	same(t, "a study of one basis has no choice", len(d.TheStudy().Bases), 0)
}

// FR-059, FR-071: a chart of a concentration in a volume leads to how much a cup holds; one of an amount does
// not.
func TestTheWayToTheAmount(t *testing.T) {
	t.Parallel()
	d := opened()
	for study, want := range map[string]bool{aStudy: true, "infusions2021": true, theCapsules: false, "threebrews2021": false, "beansroast2021": false, "usda_sr": false} {
		d.SeeStudy(study)
		same(t, study, d.TheStudy().ToAmount, want)
	}
}

// FR-058, FR-059: every value has all that its source gives, says what it is of and what it cannot tell; what
// is missing is not given.
func TestEveryValue(t *testing.T) {
	t.Parallel()
	d := opened()
	drink := []string{"Coffee", "Species", "Roast", "Grind", "Way of brewing", "Dry coffee", "Water", "Drink made", "Time", "Temperature", "Samples", "Analysis"}
	bean := []string{"Coffee", "Species", "Roast", "Grind", "Samples", "Analysis"}
	for _, v := range d.Desk.Caffeine.Values.All() {
		d.SeeValue(v.ID)
		of, s := d.TheValue(), d.Desk.Caffeine.Studies.One(v.Study)
		names := drink
		if s.Bean || s.Journal == "" {
			names = bean
		}
		for _, name := range names {
			same(t, v.ID+" says of "+name, rowOf(of.Facts, name) != "", true)
		}
		same(t, v.ID+" is measured or worked out", rowOf(of.Facts, "Measured or worked out") != "", true)
		same(t, v.ID+" as printed", strings.HasPrefix(of.Value, v.Printed), true)
		kind := "A concentration: caffeine "
		if v.Amount() {
			kind = "An amount: caffeine "
		}
		same(t, v.ID+" says which", strings.HasPrefix(of.Sort, kind), true)
		same(t, v.ID+" is not of the reader's cup", strings.Contains(of.Words[0], "coffee, not of your cup."), true)
		same(t, v.ID+" says what it cannot tell", strings.HasPrefix(of.Words[1], "It tells ") && strings.Contains(of.Words[1], ", not how "), true)
		own := of.Beside.Marks[of.Beside.Own]
		same(t, v.ID+" is marked among the others", own.Value, v.Printed)
		same(t, v.ID+" stands in the first row", own.Row, 0)
		for _, m := range of.Beside.Marks {
			same(t, v.ID+": all are on the scale", m.At >= of.Beside.Scale.From && m.At <= of.Beside.Scale.To, true)
		}
	}
}

// FR-058: what a value of each sort says.
func TestSomeValues(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string][]string{
		aValue:                     {"1040 ± 70 mg/L", "± is the 95% confidence interval", "A concentration: caffeine in 1 L of the drink", "hot, cold", "measured"},
		"fuller2017-003":           {"1130 ± 50 mg/L", "± is the 95% confidence interval", "A concentration: caffeine in 1 L of the drink", "cold, hot", "measured"},
		"capsules2018-048":         {"207.99 ± 4.20 mg", "± is the standard deviation", "An amount: caffeine in one capsule as made", "", "measured"},
		"espressokinetics2023-005": {"183.9 mg", "The spread is given as a relative standard deviation: 2.9 %", "An amount: caffeine in one cup of 40 g", "", "calculated from measured fractions"},
		"ultrasound2022-001":       {"0.64 ± 0.00 mg/mL", "The paper never says what its ± is.", "A concentration: caffeine in 1 mL of the drink", "", "measured"},
		"afcd3-006":                {"68 mg/100 g", "No spread is given.", "A concentration: caffeine in 100 g of the food described", "", "measured"},
		"beansroast2021-001":       {"11104 ± 777 mg/kg", "± is the standard deviation", "A concentration: caffeine in 1 kg of the bean", "green, roasted", "measured"},
		"threebrews2021-001":       {"711 ± 9 mg", "± is the standard deviation", "An amount: caffeine from 100 g of dry coffee", "cold, V60", "measured"},
	} {
		d.SeeValue(id)
		of := d.TheValue()
		got := []string{of.Value, of.Spread, of.Sort, strings.Join(of.Beside.Rows, ", "), rowOf(of.Facts, "Measured or worked out")}
		same(t, id, strings.Join(got, "; "), strings.Join(want, "; "))
	}
	d.SeeValue("afcd3-006")
	same(t, "a food table tells nothing of how", rowOf(d.TheValue().Facts, "Way of brewing, doses, time and heat"), "not given")
	d.SeeValue(aValue)
	same(t, "what a paper leaves out", rowOf(d.TheValue().Facts, "Drink made"), "not given")
}

// FR-058: the arrows go through the values of a chart in its order and stop at its ends.
func TestFromValueToValue(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeStudy(aStudy)
	bars := d.TheStudy().Bars
	d.SeeValueAt(0)
	d.Move(-1)
	for i, b := range bars {
		of := d.TheValue()
		same(t, "its place", strings.HasPrefix(of.Value, b.Value), true)
		same(t, "an arrow back", of.Before, i > 0)
		same(t, "an arrow on", of.After, i < len(bars)-1)
		d.Move(1)
	}
	same(t, "it stays at the last", strings.HasPrefix(d.TheValue().Value, bars[len(bars)-1].Value), true)
	d.SeeItsStudy()
	same(t, "its study", d.Page().Caffeine.Study, aStudy)
	same(t, "with it marked", d.TheStudy().Chosen, len(bars)-1)
}

// FR-076: a value of a volume goes into the laboratory's first cup; one of another basis has no such button.
func TestAValueIntoTheLaboratory(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeValue("capsules2018-048")
	same(t, "an amount", d.TheValue().ToLaboratory, false)
	d.SeeValue(aValue)
	same(t, "a concentration", d.TheValue().ToLaboratory, true)
	d.PutInTheLaboratory()
	same(t, "the experiment", d.Page().Laboratory.View, TheAmount)
	same(t, "the value", d.Page().Laboratory.Value, aValue)
}
