package laboratory

import (
	_ "embed"
	"encoding/json"
	"math"
	"testing"
)

// cases are results worked out apart from this code. Those of experiments of a later release are not
// of any here yet.
//
//go:embed testdata/cases.json
var cases []byte

const close = 1e-9

// sums are the experiments by the names the cases have.
var sums = map[string]func(g map[string]float64) float64{
	"ratio": func(g map[string]float64) float64 { return Ratio(g["coffee_g"], g["water_g"]) },
	"scale": func(g map[string]float64) float64 {
		s := RatioSet{Coffee: CoffeeTenths.Of(g["coffee_g"]), Water: WaterTenths.Of(g["water_g"])}
		return WaterTenths.In(s.Hold().WithCoffee(CoffeeTenths.Of(g["wanted_coffee_g"])).Water)
	},
	"yield": func(g map[string]float64) float64 {
		return Extraction(g["coffee_g"], g["beverage_g"], g["solids_percent"])
	},
	"amount":   func(g map[string]float64) float64 { return Amount(g["mg_per_100_ml"], g["ml"]) },
	"dilution": func(g map[string]float64) float64 { return Diluted(g["mg_per_100_ml"], g["ml"], g["made_up_to_ml"]) },
}

// FR-073, FR-074, FR-076, FR-077: every formula gives what was worked out by hand.
func TestTheFormulas(t *testing.T) {
	t.Parallel()
	var all []struct {
		Experiment string
		Given      map[string]float64
		Result     float64
	}
	if err := json.Unmarshal(cases, &all); err != nil {
		t.Fatal(err)
	}
	tried := map[string]bool{}
	for _, c := range all {
		sum, here := sums[c.Experiment]
		if !here {
			continue
		}
		tried[c.Experiment] = true
		if got := sum(c.Given); math.Abs(got-c.Result) > close*math.Max(1, c.Result) {
			t.Errorf("%s of %v gives %v, not %v", c.Experiment, c.Given, got, c.Result)
		}
	}
	if len(tried) != len(sums) {
		t.Errorf("only %v were tried", tried)
	}
}

// FR-071, FR-076: the first settings are within their limits and give what the drawings show; a set
// with nothing in it is not one.
func TestTheFirstSettings(t *testing.T) {
	t.Parallel()
	if !FirstRatio.Holds() || !FirstExtraction.Holds() || !FirstAmount.Holds() || !FirstDilution.Holds() {
		t.Error("a first setting is past a limit")
	}
	if (RatioSet{}).Holds() || (ExtractionSet{}).Holds() || (AmountSet{}).Holds() || (DilutionSet{}).Holds() || (DilutionSet{Strong: 1, Volume: 50, MadeUp: 40}).Holds() {
		t.Error("nothing at all holds")
	}
	if r, e := FirstRatio.Ratio(), FirstExtraction.Result(); r != 15 || e != 18 || FirstExtraction.Too() {
		t.Errorf("a ratio of %v and an extraction of %v", r, e)
	}
	first, second := FirstAmount.First.Milligrams(), FirstAmount.Second.Milligrams()
	if first != 60 || second != 100 || Marks(first) != 12 || FirstAmount.First.Strong <= FirstAmount.Second.Strong {
		t.Errorf("the strong cup has %v and the weak one %v", first, second)
	}
	if FirstDilution.Result() != 37.5 || FirstDilution.Cup().Milligrams() != 60 {
		t.Errorf("made up it is %v", FirstDilution.Result())
	}
	if Dissolved(36, 9) != 3.24 {
		t.Errorf("%v g are dissolved", Dissolved(36, 9))
	}
}

// FR-072: a setting stays at its limit; the mass of coffee is never 0.
func TestTheLimits(t *testing.T) {
	t.Parallel()
	if s := FirstRatio.WithCoffee(-5).WithWater(1 << 20); s.Coffee != CoffeeTenths.Least || s.Water != WaterTenths.Most || s.Coffee == 0 {
		t.Errorf("past the limits it is %+v", s)
	}
	for name, d := range map[string]Dial{"coffee": CoffeeTenths, "water": WaterTenths, "drink": DrinkTenths, "solids": SolidsHundredths, "caffeine": StrongHundredths, "cup": CupMillilitres, "made up": MadeUpMillilitres} {
		if last := d.Taps[len(d.Taps)-1]; !d.Has(d.First) || last[0] != d.Most || d.Of(d.In(d.First)) != d.First {
			t.Errorf("%s: it begins at %d and its last step is up to %d", name, d.First, last[0])
		}
	}
}

// FR-073: a ratio that is held stays as it is through every step; where one mass would pass its limit
// both stop there.
func TestARatioThatIsHeld(t *testing.T) {
	t.Parallel()
	held := FirstRatio.Hold()
	if held.Hold() != held || held.Free() != FirstRatio || !held.Holds() || held.Ratio() != 15 {
		t.Errorf("held it is %+v", held)
	}
	if s := held.WithCoffee(320); s.Water != 4800 {
		t.Errorf("32 g want %d", s.Water)
	}
	if s := held.WithWater(2250); s.Coffee != 150 {
		t.Errorf("225 g of water want %d", s.Coffee)
	}
	strong := RatioSet{Coffee: 1000, Water: 1000}.Hold()
	if s := strong.WithWater(5000); s.Water != 1000 || s.Coffee != 1000 {
		t.Errorf("past the coffee's limit it is %+v", s)
	}
	weak := RatioSet{Coffee: 100, Water: 20000}.Hold()
	if s := weak.WithCoffee(500); s.Coffee != 100 || s.Water != 20000 {
		t.Errorf("past the water's limit it is %+v", s)
	}
}

// FR-075: more than all of the coffee is said to be so.
func TestMoreThanThereIs(t *testing.T) {
	t.Parallel()
	if s := (ExtractionSet{Coffee: 100, Drink: 2000, Solids: 600}); !s.Holds() || s.Result() != 120 || !s.Too() {
		t.Errorf("%v of it is dissolved", s.Result())
	}
}

// FR-078: what a drink is made up to never goes below what it was.
func TestItIsNotMadeSmaller(t *testing.T) {
	t.Parallel()
	if s := FirstDilution.WithMadeUp(30); s.MadeUp != 40 || !s.Holds() {
		t.Errorf("40 mL are made up to %d", s.MadeUp)
	}
	if s := FirstDilution.WithMadeUp(41); s.MadeUp != 41 {
		t.Errorf("40 mL are made up to %d", s.MadeUp)
	}
	if s := FirstDilution.WithVolume(200); s.MadeUp != 200 || !s.Holds() {
		t.Errorf("200 mL are made up to %d", s.MadeUp)
	}
}
