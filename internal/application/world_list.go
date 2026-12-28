package application

import (
	"cmp"
	"slices"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/letters"

	"inkbrew/internal/domain/growers"
)

// Cell is a figure in a table with the word for its flag; that is empty where the figure is official
// or not known.
type Cell struct{ Value, Flag string }

// CountryRow is a country in the list (FR-024): its harvest, its area and its yield. Under says what
// it exported where that is hardly any of a large harvest (FR-026).
type CountryRow struct {
	ID, Name, Under string
	Cells           [measures]Cell
}

// measures is how many figures the list has of each country.
const measures = 3

// CountriesPage is the list of a year. Heads are its columns, each with its unit.
type CountriesPage struct {
	Year  atlas.Stepper
	Sorts []atlas.Option
	Heads [measures]struct{ Name, Unit string }
	Rows  []CountryRow
}

// cell is the figure of a year in a table.
func cell(of harvests.Series, year int) Cell {
	f, known := of.In(year)
	switch {
	case !known:
		return Cell{Value: NotKnown}
	case f.Flag == harvests.Official:
		return Cell{Value: amount(f.Value)}
	}
	return Cell{Value: amount(f.Value), Flag: f.Flag.Said()}
}

// sorted puts the countries of a year in an order: the most first or by their names. One with no
// such figure comes after all that have one.
func (d *Desk) sorted(by CountrySort, year int) func(a, b *growers.Country) int {
	byName := func(a, b *growers.Country) int { return cmp.Compare(letters.Fold(a.Name), letters.Fold(b.Name)) }
	of := map[CountrySort]func(*growers.Country) harvests.Series{
		ByHarvest: func(c *growers.Country) harvests.Series { return c.Harvest }, ByArea: func(c *growers.Country) harvests.Series { return c.Area }, ByYield: func(c *growers.Country) harvests.Series { return c.Yield },
	}[by]
	if of == nil {
		return byName
	}
	const none = -1
	figure := func(c *growers.Country) float64 {
		if f, known := of(c).In(year); known {
			return f.Value
		}
		return none
	}
	return func(a, b *growers.Country) int { return cmp.Or(cmp.Compare(figure(b), figure(a)), byName(a, b)) }
}

// TheCountries is that page: those with a harvest given for the year and those of whom it is not
// known.
func (d *Desk) TheCountries() CountriesPage {
	at, year := d.page.World, d.Year()
	page := CountriesPage{Year: d.yearStepper()}
	for i, name := range []string{"Harvest", "Area", "Yield", "Name"} {
		page.Sorts = append(page.Sorts, atlas.Option{Name: name, On: CountrySort(i) == at.Sort, At: i})
	}
	for i, unit := range []string{"t", "ha", "kg/ha"} {
		page.Heads[i].Name, page.Heads[i].Unit = page.Sorts[i].Name, unit
	}
	missing := d.Growers.Missing(year)
	some := d.Growers.Where(func(c *growers.Country) bool {
		_, given := c.Harvest.In(year)
		return given || slices.Contains(missing, c)
	})
	slices.SortStableFunc(some, d.sorted(at.Sort, year))
	for _, c := range some {
		row := CountryRow{ID: c.ID, Name: c.Name, Cells: [measures]Cell{cell(c.Harvest, year), cell(c.Area, year), cell(c.Yield, year)}}
		if c.FewExports(year) {
			row.Under = "exports: " + worded(c.Exports, year)
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// yearStepper is the year between the arrows to the one before and the one after.
func (d *Desk) yearStepper() atlas.Stepper {
	year := d.Year()
	return atlas.Stepper{Label: "Year", Value: strconv.Itoa(year), Less: year > d.Growers.First(), More: year < d.Growers.Last()}
}

// SortCountries puts the list in another order; SeeCountries shows it.
func (d *Desk) SortCountries(by CountrySort) { d.page.World.Sort = by }

func (d *Desk) SeeCountries() { d.page.Subject, d.page.World.View = World, AllCountries }
