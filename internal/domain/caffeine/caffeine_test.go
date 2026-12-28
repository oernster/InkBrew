package caffeine

import (
	"math"
	"testing"

	"remarkablepro-common/domain/molecules"
)

// FR-057: the values of a study are kept apart by what they are of.
func TestTheBasesOfAStudy(t *testing.T) {
	t.Parallel()
	l := New([]Study{{ID: "s"}}, []Value{{ID: "1", Study: "s", Basis: "volume"}, {ID: "2", Study: "s", Basis: "mass"}, {ID: "3", Study: "s", Basis: "volume"}, {ID: "4", Study: "t", Basis: "cup"}},
		[]Gap{{ID: "moka"}}, []Run{{Flow: 1}}, []molecules.Molecule{{ID: "caffeine", Atoms: []molecules.Atom{{N: 3, Sign: "N"}}}}, []Solvent{{ID: "water"}})
	if b := l.Bases("s"); len(b) != 2 || b[0] != "volume" || b[1] != "mass" || len(l.Of("s")) != 3 {
		t.Errorf("its values are of %v", b)
	}
	of := l.Molecules.One("caffeine")
	if of.Atom(3) == nil || of.Atom(3).Sign != "N" || of.Atom(1) != nil || l.Gaps.One("moka") == nil || l.Solvents.One("water") == nil || len(l.Runs) != 1 || l.Studies.One("s") == nil {
		t.Error("something is not found")
	}
}

// FR-076: a value of a volume goes into the experiment; one of a mass or a serving does not.
func TestInAHundredMillilitres(t *testing.T) {
	t.Parallel()
	const near = 1e-9
	for unit, want := range map[string]float64{"mg/L": 106, "mg/100 mL": 1060, "mg/mL": 106000} {
		v := Value{Value: 1060, Unit: unit}
		if got, of := v.InHundred(); !of || math.Abs(got-want) > near {
			t.Errorf("1060 %s is %v", unit, got)
		}
	}
	if _, of := (&Value{Value: 1, Unit: "mg/kg"}).InHundred(); of {
		t.Error("a kilogram is a volume")
	}
}

// FR-059: a serving, a cup and what a brew drew out of its coffee are amounts; so much in a litre or in a
// kilogram is not.
func TestAnAmountIsNoConcentration(t *testing.T) {
	t.Parallel()
	for v, amount := range map[Value]bool{
		{Unit: "mg/serving"}: true, {Unit: "mg/cup"}: true, {Unit: "mg/100 g", Basis: drawnFrom}: true,
		{Unit: "mg/L"}: false, {Unit: "mg/kg"}: false, {Unit: "mg/100 g", Basis: "food as described, by mass"}: false,
	} {
		if v.Amount() != amount {
			t.Errorf("%s of %q is an amount: %v", v.Unit, v.Basis, !amount)
		}
	}
}
