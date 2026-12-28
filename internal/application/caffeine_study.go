package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/caffeine"
)

// StudyPage is the chart of one study's values of one basis (FR-057). Title says of what they are and Sort
// whether that is an amount or a concentration. Many says that there are too many to name each: the bars then
// stand upright and Marked tells of the one that is marked. Bases are the others that the study has, where it
// has more than one. ToAmount says that the page leads to how much a cup holds.
type StudyPage struct {
	Title, Sort   string
	Bars          []StudyBar
	Scale         atlas.Scale
	Many          bool
	Chosen        int
	Marked        atlas.Stepper
	MostFirst     bool
	Shared        []atlas.Row
	Words         []string
	Bases         []string
	Basis         int
	ToAmount      bool
	Before, After bool
}

// StudyBar is a value with the ends of its spread; Low and High are the value where it has none. Group is what the
// bars beside it share, empty for none.
type StudyBar struct {
	Group, Name, Value string
	At, Low, High      float64
	Fill               BarFill
}

// BarFill tells the bars of a cold brew from those of a hot one, with a pattern as well as a colour; the
// name of each says it too.
type BarFill int

// The fills there are.
const (
	PlainBar  BarFill = iota
	ColdBar           // steeped cold or dripped over ice
	LongerBar         // cold for longer than others of its study
	HotBar            // of a study that has cold ones too
)

// mostNamed is how many bars have room for a name each.
const mostNamed = 16

// basisOf is what the chart of a study is of: the reader's choice of those it has.
func (d *Desk) basisOf(study string) string { return d.Caffeine.Bases(study)[d.page.Caffeine.Basis] }

// valuesOf are the values of a study for one basis in the order of its chart: group beside group.
func (d *Desk) valuesOf(study, basis string) []*caffeine.Value {
	all := d.Caffeine.Values.Where(func(v *caffeine.Value) bool { return v.Study == study && v.Basis == basis })
	if _, _, own := d.ownNames(all[0]); own {
		return all
	}
	by := namingOf(all)
	first := map[string]int{}
	for i, v := range all {
		if g := inParts(v, by.group); first[g] == 0 {
			first[g] = i + 1
		}
	}
	slices.SortStableFunc(all, func(a, b *caffeine.Value) int {
		return cmp.Compare(first[inParts(a, by.group)], first[inParts(b, by.group)])
	})
	return all
}

// charted are the values of the study showing as its chart has them.
func (d *Desk) charted() []*caffeine.Value {
	at := d.page.Caffeine
	all := d.valuesOf(at.Study, d.basisOf(at.Study))
	if at.MostFirst && len(all) > mostNamed {
		slices.SortStableFunc(all, func(a, b *caffeine.Value) int { return cmp.Compare(b.Value, a.Value) })
	}
	return all
}

// marked is the place of the value last looked at among some, else that of the highest.
func (d *Desk) marked(all []*caffeine.Value) (at int) {
	for i, v := range all {
		if v.ID == d.page.Caffeine.Value {
			return i
		}
		if v.Value > all[at].Value {
			at = i
		}
	}
	return at
}

// valuesBeside are the values of the chart that a value is in, with its place there.
func (d *Desk) valuesBeside(v *caffeine.Value) ([]*caffeine.Value, int) {
	of := d.valuesOf(v.Study, v.Basis)
	return of, slices.Index(of, v)
}

// TheStudy is that page.
func (d *Desk) TheStudy() StudyPage {
	at := d.page.Caffeine
	s, all := d.Caffeine.Studies.One(at.Study), d.charted()
	beside, place := d.studiesBeside(s)
	of := StudyPage{
		Title: isOf(s, all[0]), Sort: oneOf(sortOf(all[0])), Bars: d.studyBars(all), Many: len(all) > mostNamed, Chosen: d.marked(all), MostFirst: at.MostFirst,
		Basis: at.Basis, Before: place > 0, After: place < len(beside)-1,
	}
	_, volume := all[0].InHundred()
	of.ToAmount = volume
	most := 0.
	for _, b := range of.Bars {
		most = max(most, b.High)
	}
	of.Scale = upTo(most)
	if bases := d.Caffeine.Bases(s.ID); len(bases) > 1 {
		for _, b := range bases {
			of.Bases = append(of.Bases, text.Capital(firstOf(b, ",")))
		}
	}
	of.Shared = sharedBy(all)
	if of.Many {
		of.Marked = d.markedBar(of, all[of.Chosen])
		if _, same := itsDrink.shared(all); !same {
			of.Shared = append([]atlas.Row{atlas.Plain(itsDrink.name, itsDrink.of(all[of.Chosen]))}, of.Shared...)
		}
	}
	of.Words = studyWords(s, all, of.Many)
	return of
}

// oneOf is a sort of value as a chart says it of its own: "an amount".
func oneOf(sort string) string {
	if sort == anAmount {
		return "an " + sort
	}
	return "a " + sort
}

// studyBars are some values with their names.
func (d *Desk) studyBars(all []*caffeine.Value) (out []StudyBar) {
	by, fills := namingOf(all), fillsOf(all)
	for i, v := range all {
		b := StudyBar{Group: inParts(v, by.group), Name: inParts(v, by.own), Value: printed(v), At: v.Value, Low: v.Value, High: v.Value, Fill: fills[i]}
		if group, name, own := d.ownNames(v); own {
			b.Group, b.Name = group, name
		}
		if b.Group == "" {
			b.Name = text.Capital(b.Name)
		}
		if by, ok := spreadOf(v); ok {
			b.Low, b.High = v.Value-by, v.Value+by
		}
		out = append(out, b)
	}
	return out
}

// spreadOf is the spread of a value; false where it has none.
func spreadOf(v *caffeine.Value) (by float64, ok bool) {
	_, err := fmt.Sscanf(v.Spread, "%g", &by)
	return by, err == nil
}

// fillsOf tells what was brewed cold from the rest, where a study has both or cold alone; also what stood cold
// for longer.
func fillsOf(all []*caffeine.Value) (out []BarFill) {
	const bottled = "ready to drink"
	shortest, any := math.MaxInt, false
	cold := func(v *caffeine.Value) bool {
		return strings.HasPrefix(v.Method, "cold brew") || v.Method == "ice drip"
	}
	for _, v := range all {
		if cold(v) {
			any = true
			if t, ok := minutes(v.Time); ok {
				shortest = min(shortest, t)
			}
		}
	}
	for _, v := range all {
		fill := PlainBar
		switch t, _ := minutes(v.Time); {
		case cold(v) && t > shortest:
			fill = LongerBar
		case cold(v):
			fill = ColdBar
		case any && v.Method != bottled:
			fill = HotBar
		}
		out = append(out, fill)
	}
	return out
}

// upTo is a scale from nought to past a value in at least six round steps.
func upTo(most float64) atlas.Scale {
	const least, ten = 6, 10
	for unit := math.Pow(ten, math.Ceil(math.Log10(most))); ; unit /= ten {
		for _, k := range []float64{5, 4, 2, 1} {
			step := unit * k / ten
			if n := math.Ceil(most / step); n >= least {
				return atlas.ScaleOf(0, n*step, int(n), "")
			}
		}
	}
}

// markedBar tells of the bar that is marked, between the arrows to those beside it.
func (d *Desk) markedBar(of StudyPage, v *caffeine.Value) atlas.Stepper {
	b, unit := of.Bars[of.Chosen], v.Unit
	name := joined(b.Group, b.Name)
	if _, _, own := d.ownNames(v); own {
		name = "Capsule " + b.Name
	}
	if v.Amount() {
		unit = "mg"
	}
	return atlas.Stepper{Label: name + ", the marked bar", Value: b.Value + " " + unit, Less: of.Chosen > 0, More: of.Chosen < len(of.Bars)-1}
}

// SeeBar marks the bar in place i, SeeBarBeside the one n further on.
func (d *Desk) SeeBar(i int) { d.page.Caffeine.Value = d.charted()[i].ID }

func (d *Desk) SeeBarBeside(n int) {
	all := d.charted()
	d.SeeBar(max(0, min(d.marked(all)+n, len(all)-1)))
}

// SeeValueAt opens the value in place i of the chart, SeeMarked the one that is marked.
func (d *Desk) SeeValueAt(i int) { d.SeeValue(d.charted()[i].ID) }
func (d *Desk) SeeMarked()       { d.SeeValueAt(d.marked(d.charted())) }

// SeeMostFirst sorts the bars of a chart of many by what they say or leaves them as the study has them.
func (d *Desk) SeeMostFirst() {
	d.page.Caffeine.Value = d.charted()[d.marked(d.charted())].ID
	d.page.Caffeine.MostFirst = !d.page.Caffeine.MostFirst
}

// SeeBasis shows the values of the basis in place i of the study's own.
func (d *Desk) SeeBasis(i int) { d.page.Caffeine.Basis, d.page.Caffeine.Value = i, "" }
