package application_test

import (
	"fmt"
	"strings"
	"testing"

	. "inkbrew/internal/application"
)

// dials are what the dials of the page of an espresso say, the run left out.
func dials(d desk) string {
	of := d.TheEspresso().Dials
	return of[FlowDial].Value + ", " + of[GrindDial].Value + ", " + of[HeatDial].Value
}

// FR-060, NFR-DIGITS-001: the page opens on the setting that was measured six times. Its points are the parts
// of the paper's file, against what had run through at the middle of each.
func TestAnEspressoPartByPart(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCaffeine(ThroughEspresso)
	of := d.TheEspresso()
	same(t, "the setting", dials(d), "2 mL/s, 1.7, 89 °C")
	same(t, "the run", of.Dials[RunDial].Value, "1 of 6")
	same(t, "what the dials go through", of.Dials[FlowDial].Under+", "+of.Dials[GrindDial].Under+", "+of.Dials[HeatDial].Under, "1 to 3, 1.4 to 2, 80 to 98 °C")
	var parts, cups []string
	for _, p := range of.Parts {
		parts = append(parts, p.Part+" "+p.Through+" "+p.Caffeine+" "+p.Solids)
	}
	for _, c := range of.Cups {
		cups = append(cups, c.Of+" "+c.Value)
	}
	same(t, "its parts", strings.Join(parts, "; "), "1 2.3 8.94 0.224; 2 7.9 6.71 0.153; 3 14.2 4.88 0.102; 5 26.2 2.78 0.055; 7 38.9 2.04 0.037; 10 56.1 1.22 0.020")
	same(t, "the cups the authors worked out", strings.Join(cups, "; "), "in the first 20 g 129.0 mg; in the first 40 g 183.8 mg; in the first 60 g 207.1 mg")
	same(t, "whose it is", strings.Contains(of.Words, "Both are concentrations.") && strings.HasSuffix(of.Words, "not of your cup."), true)
}

// FR-060: every run is drawn from its own parts, on scales that hold them all.
func TestEveryRun(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, r := range d.Desk.Caffeine.Runs {
		d.SeeRun(i)
		of := d.TheEspresso()
		same(t, "as many points as parts", len(of.Caffeine.Curve)+len(of.Solids.Curve), 2*len(r.Parts))
		for n, p := range r.Parts {
			same(t, "caffeine", of.Caffeine.Curve[n], [2]float64{p.Middle, p.Caffeine})
			same(t, "solids", of.Solids.Curve[n], [2]float64{p.Middle, p.Solids})
			same(t, "it is on the scales", p.Middle <= of.Caffeine.Across.To && p.Caffeine <= of.Caffeine.Up.To && p.Solids <= of.Solids.Up.To, true)
		}
		same(t, "its setting", dials(d), fmt.Sprintf("%g mL/s, %g, %g °C", r.Flow, r.Grind, r.Heat))
		same(t, "its cups", len(of.Cups), 3)
	}
}

// FR-060, FR-021: the arrows come to every setting that was measured from the one the page opens on. An arrow
// that is not grey turns its dial and turns it the way it points.
func TestTheArrowsReachEverySetting(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCaffeine(ThroughEspresso)
	seen, ahead := map[string]bool{dials(d): true}, []int{d.Page().Caffeine.Run}
	at := func(run int) string {
		d.SeeRun(run)
		return dials(d)
	}
	runs := len(d.Desk.Caffeine.Runs)
	first := 0
	for i := range runs {
		if at(i); d.Page().Caffeine.Run == 0 {
			first = i
		}
	}
	for len(ahead) > 0 {
		from := (first + ahead[0]) % runs
		ahead = ahead[1:]
		for dial := FlowDial; dial < RunDial; dial++ {
			for _, by := range []int{-1, 1} {
				before := at(from)
				arrow := d.TheEspresso().Dials[dial]
				d.SeeEspressoStep(dial, by)
				after := dials(d)
				same(t, "an arrow that is not grey leads on", after != before, by < 0 && arrow.Less || by > 0 && arrow.More)
				if !seen[after] {
					seen[after] = true
					ahead = append(ahead, d.Page().Caffeine.Run)
				}
			}
		}
	}
	same(t, "all of them", len(seen), 15)
	same(t, "as the page says", strings.Contains(d.TheEspresso().Words, "through the 15 settings"), true)
}

// FR-060: a setting that was measured more than once has its runs one after another; Reset shows the first.
func TestTheSameAgain(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCaffeine(ThroughEspresso)
	of := d.TheEspresso().Dials[RunDial]
	same(t, "there is none before the first", of.Less, false)
	d.SeeEspressoStep(RunDial, -1)
	same(t, "it stays", d.TheEspresso().Dials[RunDial].Value, "1 of 6")
	for range 9 {
		d.SeeEspressoStep(RunDial, 1)
	}
	of = d.TheEspresso().Dials[RunDial]
	same(t, "the last", of.Value, "6 of 6")
	same(t, "there is none after it", of.More, false)
	same(t, "the same setting", dials(d), "2 mL/s, 1.7, 89 °C")
	d.ResetEspresso()
	same(t, "the first again", d.TheEspresso().Dials[RunDial].Value, "1 of 6")
	d.SeeTheEspressos()
	same(t, "its study", d.Page().Caffeine.Study, "espressokinetics2023")
}
