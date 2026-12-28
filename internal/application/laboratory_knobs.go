package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkbrew/internal/domain/laboratory"
)

// Knob is one setting of an experiment.
type Knob int

const (
	KnobCoffee Knob = iota
	KnobWater
	KnobDry
	KnobDrink
	KnobSolids
	KnobFirstStrong
	KnobFirstVolume
	KnobSecondStrong
	KnobSecondVolume
	KnobStrong
	KnobVolume
	KnobMadeUp
)

// knob is how a setting is read and changed. result says that it may follow from another, as the
// water does where the ratio is held.
type knob struct {
	label, unit string
	dial        laboratory.Dial
	of          func(at LaboratoryAt) int
	with        func(at LaboratoryAt, v int) LaboratoryAt
	result      bool
}

// The units with the space before them where they have one.
const (
	labGrams       = " g"
	labPercent     = "%"
	labMillilitres = " mL"
	labMilligrams  = " mg"
	labInAHundred  = " mg/100 mL"
)

var (
	knobs = map[Knob]knob{
		KnobCoffee: {"Coffee", labGrams, laboratory.CoffeeTenths, func(at LaboratoryAt) int { return at.Ratio.Coffee }, func(at LaboratoryAt, v int) LaboratoryAt { at.Ratio = at.Ratio.WithCoffee(v); return at }, true},
		KnobWater:  {"Water poured in", labGrams, laboratory.WaterTenths, func(at LaboratoryAt) int { return at.Ratio.Water }, func(at LaboratoryAt, v int) LaboratoryAt { at.Ratio = at.Ratio.WithWater(v); return at }, true},

		KnobDry:    {"Dry coffee", labGrams, laboratory.CoffeeTenths, func(at LaboratoryAt) int { return at.Extraction.Coffee }, func(at LaboratoryAt, v int) LaboratoryAt { at.Extraction.Coffee = v; return at }, false},
		KnobDrink:  {"Mass of the drink", labGrams, laboratory.DrinkTenths, func(at LaboratoryAt) int { return at.Extraction.Drink }, func(at LaboratoryAt, v int) LaboratoryAt { at.Extraction.Drink = v; return at }, false},
		KnobSolids: {"Solids in the drink", labPercent, laboratory.SolidsHundredths, func(at LaboratoryAt) int { return at.Extraction.Solids }, func(at LaboratoryAt, v int) LaboratoryAt { at.Extraction.Solids = v; return at }, false},

		KnobFirstStrong:  {"Concentration", labInAHundred, laboratory.StrongHundredths, func(at LaboratoryAt) int { return at.Amount.First.Strong }, func(at LaboratoryAt, v int) LaboratoryAt { at.Amount.First.Strong, at.Value = v, ""; return at }, false},
		KnobFirstVolume:  {"Volume", labMillilitres, laboratory.CupMillilitres, func(at LaboratoryAt) int { return at.Amount.First.Volume }, func(at LaboratoryAt, v int) LaboratoryAt { at.Amount.First.Volume = v; return at }, false},
		KnobSecondStrong: {"Concentration", labInAHundred, laboratory.StrongHundredths, func(at LaboratoryAt) int { return at.Amount.Second.Strong }, func(at LaboratoryAt, v int) LaboratoryAt { at.Amount.Second.Strong, at.SecondValue = v, ""; return at }, false},
		KnobSecondVolume: {"Volume", labMillilitres, laboratory.CupMillilitres, func(at LaboratoryAt) int { return at.Amount.Second.Volume }, func(at LaboratoryAt, v int) LaboratoryAt { at.Amount.Second.Volume = v; return at }, false},

		KnobStrong: {"Concentration", labInAHundred, laboratory.StrongHundredths, func(at LaboratoryAt) int { return at.Dilution.Strong }, func(at LaboratoryAt, v int) LaboratoryAt { at.Dilution.Strong = v; return at }, false},
		KnobVolume: {"Volume", labMillilitres, laboratory.CupMillilitres, func(at LaboratoryAt) int { return at.Dilution.Volume }, func(at LaboratoryAt, v int) LaboratoryAt { at.Dilution = at.Dilution.WithVolume(v); return at }, false},
		KnobMadeUp: {"Made up to", labMillilitres, laboratory.MadeUpMillilitres, func(at LaboratoryAt) int { return at.Dilution.MadeUp }, func(at LaboratoryAt, v int) LaboratoryAt { at.Dilution = at.Dilution.WithMadeUp(v); return at }, false},
	}

	// knobsOf are those of each experiment.
	knobsOf = map[LaboratoryView][]Knob{
		TheRatio: {KnobCoffee, KnobWater}, TheExtraction: {KnobDry, KnobDrink, KnobSolids},
		TheAmount: {KnobFirstStrong, KnobFirstVolume, KnobSecondStrong, KnobSecondVolume}, TheDilution: {KnobStrong, KnobVolume, KnobMadeUp},
	}
)

// Setting is a knob as its experiment shows it, between the arrows that change it. Brief is it with a
// long unit in its name, for where that has no room beside the number; without a label for any other.
type Setting struct {
	Knob Knob
	atlas.Stepper
	Brief atlas.Stepper
}

// least and most are the limits of a knob now: what a cup is made up to never goes below the volume
// it is made up from (FR-078).
func (k knob) limits(at LaboratoryAt, which Knob) (least, most int) {
	if which == KnobMadeUp {
		return at.Dilution.Volume, k.dial.Most
	}
	return k.dial.Least, k.dial.Most
}

// knobTapped is where a tap on an arrow of a knob takes the settings, no further than its limit (FR-072).
func knobTapped(at LaboratoryAt, which Knob, way int) LaboratoryAt {
	k := knobs[which]
	return k.with(at, k.dial.To(atlas.Ladder(k.dial.Taps).After(k.of(at), way)))
}

// TapKnob goes a step of a knob: down where way is below 0, else up.
func (d *Desk) TapKnob(which Knob, way int) {
	d.Set(func(at *LaboratoryAt) { *at = knobTapped(*at, which, way) })
}

// labSettings are the knobs of the experiment showing.
func (d *Desk) labSettings() (out []Setting) {
	at := d.page.Laboratory
	for _, which := range knobsOf[at.View] {
		k := knobs[which]
		v, says := k.of(at), labExact
		if k.result {
			says = labResult
		}
		least, most := k.limits(at, which)
		limits := fmt.Sprintf("%s to %s", labExact(k.dial.In(least)), labExact(k.dial.In(most)))
		of := Setting{Knob: which, Stepper: atlas.Stepper{
			Label: k.label, Value: says(k.dial.In(v)) + k.unit, Under: knobLimits(at, which, limits+k.unit),
			Less: knobTapped(at, which, -1) != at, More: knobTapped(at, which, 1) != at,
		}}
		if k.unit == labInAHundred {
			of.Under = limits
			of.Brief = of.Stepper
			of.Brief.Label, of.Brief.Value = "mg in 100 mL", says(k.dial.In(v))
		}
		out = append(out, of)
	}
	return out
}

// knobLimits is the limits of a knob, else the mass at its limit that holds this one where the ratio is
// held.
func knobLimits(at LaboratoryAt, which Knob, limits string) string {
	of, other := at.Ratio, map[Knob]Knob{KnobCoffee: KnobWater, KnobWater: KnobCoffee}
	by, two := other[which]
	if !two || !of.Held() {
		return limits
	}
	mine, its := knobs[which], knobs[by]
	v, at2 := mine.of(at), its.of(at)
	if (at2 == its.dial.Least || at2 == its.dial.Most) && v != mine.dial.Least && v != mine.dial.Most {
		return map[Knob]string{KnobCoffee: "coffee", KnobWater: "water"}[by] + " stops: " + labExact(its.dial.In(at2)) + its.unit
	}
	return limits
}

// HoldRatio holds the ratio of the two masses from now on; Free sets each by itself (FR-073).
func (d *Desk) HoldRatio() { d.Set(func(at *LaboratoryAt) { at.Ratio = at.Ratio.Hold() }) }
func (d *Desk) FreeRatio() { d.Set(func(at *LaboratoryAt) { at.Ratio = at.Ratio.Free() }) }

// ResetExperiment gives the experiment showing the settings of the first start and leaves the others (FR-071).
func (d *Desk) ResetExperiment() {
	d.Set(func(at *LaboratoryAt) {
		first := LaboratoryAt{View: at.View}.mended()
		*at = at.with(first)
	})
}

// PutAValue goes to the studies, whence a value comes into one of the two cups (FR-076).
func (d *Desk) PutAValue(second bool) {
	d.Set(func(at *LaboratoryAt) { at.ToSecond = second })
	d.SeeCaffeine(AllStudies)
}

// SeeTheValue shows the measured value that a cup was set to; the studies for one of the reader's
// own.
func (d *Desk) SeeTheValue(second bool) {
	at := d.page.Laboratory
	id := at.Value
	if second {
		id = at.SecondValue
	}
	if id == "" {
		d.PutAValue(second)
		return
	}
	d.Set(func(at *LaboratoryAt) { at.ToSecond = second })
	d.SeeValue(id)
}

// put sets the strength of the cup that a value was asked for; the next one is for the first again.
func (at *LaboratoryAt) put(strong int, id string) {
	if at.ToSecond {
		at.Amount.Second.Strong, at.SecondValue, at.ToSecond = strong, id, false
		return
	}
	at.Amount.First.Strong, at.Value = strong, id
}

// The digits of a result (NFR-DIGITS-001) and those that a sum is sure of.
const (
	labDigits     = 4
	labSureDigits = 12
)

// labResult is what an experiment works out, in at most four digits, a half rounded up and no nought at
// the end of a fraction.
func labResult(v float64) string { return labPlain(figures.Near(v, labSureDigits).Round(labDigits)) }

// labExact is a setting with every digit it has.
func labExact(v float64) string { return labPlain(figures.Near(v, labSureDigits)) }

// labPlain is a number with no comma between its thousands.
func labPlain(d figures.Decimal) string {
	return strings.ReplaceAll(figures.Plain(d.Float(), labSureDigits).String(), ",", "")
}
