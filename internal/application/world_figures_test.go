package application_test

import (
	"slices"
	"testing"

	. "inkbrew/internal/application"
)

// FR-025, FR-005: a country's figures by year. The last year of Nicaragua is not known and has no
// bar; the last figure there is stands beside it.
func TestTheFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("NI")
	d.SeeFigures()
	same(t, "its page", d.Page().World.View, CountryFigures)
	of := d.TheFigures().Panels
	same(t, "four charts", len(of), 4)
	harvest := of[0]
	same(t, "the last year", harvest.Last, "2024: not known")
	same(t, "the last figure", harvest.Newest, "2023: 143,337 t, official")
	same(t, "no bar for it", slices.ContainsFunc(harvest.Years, func(b Bar) bool { return b.Year == 2024 }), false)
	same(t, "the area has one that is not official", of[1].Every, false)
	same(t, "the scale starts at nothing", harvest.Up.From == 0 && harvest.Up.Marks[0].Label == "0", true)
	same(t, "the years", harvest.Across.Marks[0].Label+" "+harvest.Across.Marks[len(harvest.Across.Marks)-1].Label, "1961 2024")
	d.SeeMap()
	same(t, "back at the map", d.Page().World.View, OneCountry)
	d.SeeCountry("PR")
	d.SeeAllFigures()
	none := d.TheFigures().Panels[Exported]
	same(t, "a kind with no figure", len(none.Years) == 0 && none.Last == "2024: not known" && !none.Every, true)
}

// FR-026: a large harvest beside hardly any exports by FAO's own figures stands beside them with no
// word on why. These are all the countries it marks, with the last year each time.
func TestWhatDoesNotFitTogether(t *testing.T) {
	t.Parallel()
	d := opened()
	var marked []string
	for _, c := range d.Growers.All() {
		d.SeeCountry(c.ID)
		if d.TheCountry(aCorner).Fit {
			d.SeeFigures()
			same(t, c.ID+": it comes first", d.Page().World.View, CountryFit)
			marked = append(marked, c.ID+" "+d.TheFit().Year)
		}
	}
	slices.Sort(marked)
	list(t, "the countries", marked, []string{"CF 2024", "CM 1998", "CU 1966", "DO 2022", "LK 2001", "MG 2023", "MY 1999", "PH 2024", "PY 1988", "TH 2010", "VE 2020", "YE 1997"})
	d.SeeFit("CF")
	of := d.TheFit()
	same(t, "the harvest", of.Harvest, Cell{"324,923 t", "worked out by FAO"})
	same(t, "the exports", of.Exports, Cell{"50 t", ""})
	same(t, "what it says", of.Says, "For the same year FAO gives exports of only 50 t of green coffee.")
	same(t, "the years", len(of.Rows) == 11 && of.Rows[0].Year == "2024" && of.Rows[2].Exports.Value == "not known", true)
	d.SeeFit("BR")
	of = d.TheFit()
	same(t, "nothing is said of one that fits", of.Year+of.Says, "2024")
	d.SeeFit("NI")
	same(t, "nor of one that is not known", d.TheFit().Harvest, Cell{Value: "not known"})
}
