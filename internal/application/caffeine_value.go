package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/caffeine"
)

// ValuePage is one value with all that its source gives (FR-058). Spread says what its ± is, Sort what the
// value is of. Beside is where it stands among the others of its chart. ToLaboratory says that it can be put
// there.
type ValuePage struct {
	Value, Spread, Sort string
	Beside              Strip
	Facts               []atlas.Row
	Words               []string
	ToLaboratory        bool
	Before, After       bool
}

// Strip is the values of a chart on one scale, in a row for each way of brewing where there are two. Own is the
// place of the one that the page is of.
type Strip struct {
	Title string
	Rows  []string
	Scale atlas.Scale
	Marks []Mark
	Own   int
}

// Mark is a value of the strip in the row it stands in.
type Mark struct {
	At    float64
	Row   int
	Fill  BarFill
	Value string
}

// howItWasMade is what a food table never says of a drink.
const howItWasMade = "Way of brewing, doses, time and heat"

// TheValue is that page.
func (d *Desk) TheValue() ValuePage {
	v := d.Caffeine.Values.One(d.page.Caffeine.Value)
	s := d.Caffeine.Studies.One(v.Study)
	all, place := d.valuesBeside(v)
	ofWhat := "study"
	if len(d.Caffeine.Bases(s.ID)) > 1 {
		ofWhat = "size of cup"
	}
	of := ValuePage{Value: printed(v) + " " + v.Unit, Spread: spreadIs(v), Sort: valueOf(s, v), Beside: beside(all, place, ofWhat), Before: place > 0, After: place < len(all)-1}
	if v.Amount() {
		of.Value = printed(v) + " mg"
	}
	for _, g := range allGiven {
		made := g.brewing || g.name == itsWay.name
		if made && (s.Bean || s.Journal == "") {
			continue // no drink was made, else its table tells nothing of how
		}
		of.Facts = append(of.Facts, atlas.Plain(g.name, cmp.Or(g.of(v), NotGiven)))
	}
	if v.Range != "" {
		of.Facts = append(of.Facts, atlas.Plain("Lowest to highest", v.Range))
	}
	if s.Journal == "" {
		of.Facts = append(of.Facts, atlas.Plain(howItWasMade, NotGiven))
	}
	where, label := firstOf(v.Where, ", "), "In the paper"
	if s.Journal == "" {
		where, label = v.Where, "In the table"
	}
	of.Facts = append(of.Facts, atlas.Plain(label, where), atlas.Plain("Measured or worked out", cmp.Or(v.Kind, "measured")))
	of.Words = []string{ofTheirOwn(s, notYour), ofOneSort(s, v)}
	if v.Note != "" {
		of.Words = append(of.Words, asSentence(v.Note))
	}
	_, of.ToLaboratory = inTheLaboratory(v)
	return of
}

// spreadIs says what stands after the ± of a value.
func spreadIs(v *caffeine.Value) string {
	switch _, relative, _ := strings.Cut(v.Note, inPerCent+" "); {
	case relative != "":
		return "The spread is given as a relative standard deviation: " + relative
	case v.Spread == "":
		return "No spread is given."
	case v.SpreadIs == "":
		return "The paper never says what its ± is."
	}
	return "± is the " + v.SpreadIs
}

// valueOf says whether a value is an amount or a concentration and of what.
func valueOf(s *caffeine.Study, v *caffeine.Value) string {
	is := "A concentration"
	if v.Amount() {
		is = "An amount"
	}
	basis := firstOf(v.Basis, ",")
	per := s.Per
	switch {
	case v.Amount() && !v.PerDry():
		per = "in one " + strings.TrimPrefix(basis, "one ")
	case basis == foodAsDescribed:
		per += " of " + theFood
	}
	return is + ": caffeine " + per
}

// ofOneSort says what one value cannot tell (FR-059).
func ofOneSort(s *caffeine.Study, v *caffeine.Value) string {
	switch {
	case s.Bean:
		return "It tells what was found in the beans, not how much caffeine a cup of them holds."
	case v.PerDry():
		return "It tells how much was drawn out of the coffee, not how strong the drink was."
	case v.Amount():
		return "It tells how much caffeine there was, not how strong the drink was."
	case s.Journal == "":
		return "It tells what 100 g of that food held, not how much caffeine a cup of it held."
	}
	return "It tells how strong that drink was, not how much caffeine a cup of it held."
}

// beside is the strip of some values, those of a study or of one size of its cups, with the one in a place among them.
func beside(all []*caffeine.Value, place int, ofWhat string) Strip {
	const two = 2
	unit := all[place].Unit
	if all[place].Amount() {
		unit = "mg"
	}
	of := Strip{Title: fmt.Sprintf("Among the %d values of this %s, in %s", len(all), ofWhat, unit), Own: place}
	fills := fillsOf(all)
	low, high := math.Inf(1), math.Inf(-1)
	for i, v := range all {
		short := strings.TrimSuffix(howBrewed(v).short, " bean")
		row := slices.Index(of.Rows, short)
		if row < 0 {
			row = len(of.Rows)
			of.Rows = append(of.Rows, short)
		}
		of.Marks = append(of.Marks, Mark{At: v.Value, Row: row, Fill: fills[i], Value: v.Printed})
		low, high = min(low, v.Value), max(high, v.Value)
	}
	if len(of.Rows) != two {
		of.Rows = nil
		for i := range of.Marks {
			of.Marks[i].Row = 0
		}
	}
	if own := of.Marks[place].Row; own > 0 { // the row of the page's own value stands first
		slices.Reverse(of.Rows)
		for i := range of.Marks {
			of.Marks[i].Row = own - of.Marks[i].Row
		}
	}
	of.Scale = from(low, high)
	return of
}

// from is a scale of at most six round steps that holds two values and all between them.
func from(low, high float64) atlas.Scale {
	const most, ten = 6, 10
	for unit := math.Pow(ten, math.Floor(math.Log10(high-low))-1); ; unit *= ten {
		for _, k := range []float64{1, 2, 5} {
			step := unit * k
			a, b := math.Floor(low/step), math.Ceil(high/step)
			if n := b - a; n <= most {
				return atlas.ScaleOf(a*step, b*step, int(n), "")
			}
		}
	}
}

// PutInTheLaboratory sets the first cup of the experiment to the value showing (FR-060).
func (d *Desk) PutInTheLaboratory() { d.SeeValueInTheLaboratory(d.page.Caffeine.Value) }

// SeeItsStudy shows the chart that the value showing is in, with that value marked.
func (d *Desk) SeeItsStudy() {
	v := d.Caffeine.Values.One(d.page.Caffeine.Value)
	d.SeeStudy(v.Study)
	at := &d.page.Caffeine
	at.Basis, at.Value = slices.Index(d.Caffeine.Bases(v.Study), v.Basis), v.ID
}
