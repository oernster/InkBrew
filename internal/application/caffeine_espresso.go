package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/caffeine"
)

// EspressoPage is one espresso as it ran, part by part (FR-060): the dials that choose it, the two charts
// of its parts against what has run through, the same parts in figures and what the paper worked out
// for cups of its setting.
type EspressoPage struct {
	Dials            []atlas.Stepper
	Caffeine, Solids atlas.Chart
	Parts            []PartRow
	Cups             []Cup
	Words            string
}

// PartRow is a part in figures. No figure has more digits than the paper's (NFR-DIGITS-001).
type PartRow struct{ Part, Through, Caffeine, Solids string }

// Cup is the caffeine of a cup of a setting that the paper worked out.
type Cup struct{ Of, Value string }

// Dial is what an arrow of the page changes.
type Dial int

// The dials there are.
const (
	FlowDial Dial = iota
	GrindDial
	HeatDial
	RunDial // the same setting again
)

// setting is one of those that were measured with its espressos, the first of which is in place from.
type setting struct {
	flow, grind, heat float64
	from, runs        int
}

// on is what a dial says at a setting.
func (s setting) on(d Dial) float64 { return [...]float64{s.flow, s.grind, s.heat}[d] }

// settings are those measured, in the order of the paper's experiments.
func (d *Desk) settings() (out []setting) {
	for i, r := range d.Caffeine.Runs {
		if n := len(out) - 1; n >= 0 && out[n].flow == r.Flow && out[n].grind == r.Grind && out[n].heat == r.Heat {
			out[n].runs++
			continue
		}
		out = append(out, setting{r.Flow, r.Grind, r.Heat, i, 1})
	}
	return out
}

// firstRun is the place of the espresso that the page opens on: the first of the setting measured most often.
func (d *Desk) firstRun() int {
	return slices.MaxFunc(d.settings(), func(a, b setting) int { return cmp.Compare(a.runs, b.runs) }).from
}

// running is the place of the espresso showing among all and that of its setting.
func (d *Desk) running() (run, set int) {
	run = (d.firstRun() + d.page.Caffeine.Run) % len(d.Caffeine.Runs)
	for i, s := range d.settings() {
		if s.from <= run {
			set = i
		}
	}
	return run, set
}

// rungs are what a dial says at some of the settings, each once and rising.
func rungs(all []setting, on Dial) (out []float64) {
	for _, s := range all {
		out = append(out, s.on(on))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// beyond is the setting that an arrow of a dial leads to: of those one rung on, the one whose other dials
// are nearest. Of some as near it takes the one with most dials at an end, then an arrow up the higher and
// one down the lower, so that every setting can be come to; false where there is no rung more. Not every
// setting was measured, so another dial may move with it.
func beyond(all []setting, from int, on Dial, by int) (int, bool) {
	place := func(s setting, d Dial) int { return slices.Index(rungs(all, d), s.on(d)) }
	want := place(all[from], on) + by
	var best []int
	found := -1
	for i, s := range all {
		if place(s, on) != want {
			continue
		}
		off, ends, high := 0, 0, 0
		for d := FlowDial; d < RunDial; d++ {
			if d != on {
				off += max(place(s, d)-place(all[from], d), place(all[from], d)-place(s, d))
				high += by * place(s, d)
			}
			if p := place(s, d); p == 0 || p == len(rungs(all, d))-1 {
				ends++
			}
		}
		if is := []int{-off, ends, high}; slices.Compare(is, best) > 0 {
			found, best = i, is
		}
	}
	return found, found >= 0
}

// SeeEspressoStep turns a dial by one; at its end it stays.
func (d *Desk) SeeEspressoStep(on Dial, by int) {
	run, set := d.running()
	all := d.settings()
	to := run
	if on == RunDial {
		if s := all[set]; run+by >= s.from && run+by < s.from+s.runs {
			to = run + by
		}
	} else if next, ok := beyond(all, set, on, by); ok {
		to = all[next].from
	}
	d.SeeRun(to)
}

// SeeRun shows the espresso in a place among all that were caught.
func (d *Desk) SeeRun(i int) {
	d.page.Caffeine.Run = (i - d.firstRun() + len(d.Caffeine.Runs)) % len(d.Caffeine.Runs)
}

// ResetEspresso shows the espresso that the page opens on.
func (d *Desk) ResetEspresso() { d.page.Caffeine.Run = 0 }

// SeeTheEspressos opens the study that caught them, for the cups of its middle size.
func (d *Desk) SeeTheEspressos() { d.SeeStudy(theEspresso) }

// TheEspresso is that page.
func (d *Desk) TheEspresso() EspressoPage {
	const (
		through, throughSteps   = 70, 7
		strongest, caffeineStep = 10, 5
		thickest, solidsSteps   = .3, 6
	)
	run, set := d.running()
	all := d.settings()
	now, of := all[set], EspressoPage{}
	for on, name := range []string{"Flow", "Grinder's setting", "Water set to"} {
		dial := Dial(on)
		has := rungs(all, dial)
		_, less := beyond(all, set, dial, -1)
		_, more := beyond(all, set, dial, 1)
		unit := map[Dial]string{FlowDial: " mL/s", HeatDial: " °C"}[dial]
		under := map[Dial]string{HeatDial: " °C"}[dial]
		of.Dials = append(of.Dials, atlas.Stepper{Label: name, Value: fmt.Sprintf("%g%s", now.on(dial), unit), Under: fmt.Sprintf("%g to %g%s", has[0], has[len(has)-1], under), Less: less, More: more})
	}
	again := run - now.from
	of.Dials = append(of.Dials, atlas.Stepper{Label: "Run", Value: fmt.Sprintf("%d of %d", again+1, now.runs), Under: "the same again", Less: again > 0, More: again < now.runs-1})

	across := atlas.ScaleOf(0, through, throughSteps, "")
	of.Caffeine = atlas.Chart{Title: "Caffeine, mg in 1 g of the drink", Across: across, Up: atlas.ScaleOf(0, strongest, caffeineStep, "")}
	of.Solids = atlas.Chart{Title: "Solids, g in 1 g of the drink", Across: across, Up: atlas.ScaleOf(0, thickest, solidsSteps, "")}
	for _, p := range d.Caffeine.Runs[run].Parts {
		of.Caffeine.Curve = append(of.Caffeine.Curve, [2]float64{p.Middle, p.Caffeine})
		of.Solids.Curve = append(of.Solids.Curve, [2]float64{p.Middle, p.Solids})
		of.Parts = append(of.Parts, partRow(p))
	}
	for _, v := range d.Caffeine.Of(theEspresso) {
		if experimentOf(v) == set+1 {
			of.Cups = append(of.Cups, Cup{"in the first " + v.Made, printed(v) + " mg"})
		}
	}
	of.Words = fmt.Sprintf("The dashed line only joins the points. Both are concentrations. The arrows step through the %d settings that were measured. %s", len(all), notYours)
	return of
}

// partRow is a part in figures.
func partRow(p caffeine.Fraction) PartRow {
	return PartRow{fmt.Sprint(p.Part), fmt.Sprintf("%.1f", p.Middle), fmt.Sprintf("%.2f", p.Caffeine), fmt.Sprintf("%.3f", p.Solids)}
}

// GapRow is a drink of which little or nothing sound was measured, with why and the ways on (FR-061). At is the
// place of the first of those among all of the page's.
type GapRow struct {
	Name  string
	Words []string
	Ways  []string
	At    int
}

// TheGaps are those drinks.
func (d *Desk) TheGaps() (out []GapRow) {
	at := 0
	for _, g := range d.Caffeine.Gaps.All() {
		ways := d.gapWays(&g).Names()
		out = append(out, GapRow{g.Name, g.Words, ways, at})
		at += len(ways)
	}
	return out
}

// gapWays are the ways on from one of them. The study of a gap is a food table.
func (d *Desk) gapWays(g *caffeine.Gap) (w atlas.Ways) {
	for _, r := range g.See {
		name := d.RefName(r)
		if strings.HasPrefix(string(r), "study/") {
			name = "The food table"
		}
		w = w.To(name, "", func() { d.SeeRef(r) })
	}
	return w
}

// SeeGapWay goes the way in place i of all of the page's.
func (d *Desk) SeeGapWay(i int) {
	var all atlas.Ways
	for _, g := range d.Caffeine.Gaps.All() {
		all = append(all, d.gapWays(&g)...)
	}
	all[i].See()
}
