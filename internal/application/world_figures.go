package application

import (
	"fmt"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/harvests"

	"inkbrew/internal/domain/growers"
)

// Kind is one of the figures there are of a country.
type Kind int

const (
	Harvested Kind = iota
	Planted
	Yielded
	Exported
)

// kinds are what each is called with its unit.
var kinds = [...]struct{ title, unit string }{
	Harvested: {"Harvest", "t"}, Planted: {"Area harvested", "ha"}, Yielded: {"Yield", "kg/ha"}, Exported: {"Exports of green coffee", "t"},
}

// Bar is a year on a chart; one with no figure has none. Official is by FAO's flag.
type Bar struct {
	Year     int
	Value    float64
	Official bool
}

// Bars are figures by year (FR-025): Up is their scale and Across that of the years. Last is the last
// year of them all and Newest, where that is not known, the last figure there is, both with the word
// for their flag. Short is the last figure there is without it. Every says that all of them are
// official.
type Bars struct {
	Kind         Kind
	Title, Unit  string
	Last, Newest string
	Short        string
	Up, Across   atlas.Scale
	Years        []Bar
	Every        bool
}

// kept is a kind of a country's figures.
type kept struct {
	Kind
	of harvests.Series
}

func harvestOf(c *growers.Country) kept { return kept{Harvested, c.Harvest} }

// FiguresPage is all of them (FR-025). A kind of which nothing is known has no bars and says so.
type FiguresPage struct{ Panels []Bars }

// TheFigures is the page of the country showing.
func (d *Desk) TheFigures() (page FiguresPage) {
	c := d.Growers.One(d.page.World.Country)
	for _, k := range []kept{harvestOf(c), {Planted, c.Area}, {Yielded, c.Yield}, {Exported, c.Exports}} {
		page.Panels = append(page.Panels, d.bars(k))
	}
	return page
}

// upSteps are how many marks a scale of figures has over its foot.
const upSteps = 4

// bars are the figures of one kind over all the years there are.
func (d *Desk) bars(k kept) Bars {
	first, last := d.Growers.First(), d.Growers.Last()
	b := Bars{Kind: k.Kind, Title: kinds[k.Kind].title, Unit: kinds[k.Kind].unit, Every: len(k.of.Years) > 0}
	most := 0.0
	for i, year := range k.of.Years {
		official := harvests.Flag(k.of.Flags[i]) == harvests.Official
		b.Years = append(b.Years, Bar{Year: year, Value: k.of.Values[i], Official: official})
		b.Every, most = b.Every && official, max(most, k.of.Values[i])
	}
	b.Up, b.Across = scaleUp(most), years(first, last)
	b.Last = d.figureOf(k, last)
	b.Short = b.Last
	if n := len(k.of.Years); n > 0 {
		newest := d.figureOf(k, k.of.Years[n-1])
		if k.of.Years[n-1] < last {
			b.Newest = newest
		}
		b.Short = strings.TrimSuffix(newest, ", "+harvests.Flag(k.of.Flags[n-1]).Said())
	}
	return b
}

// figureOf is the figure of a year with its unit and the word for its flag.
func (d *Desk) figureOf(k kept, year int) string {
	f, known := k.of.In(year)
	if !known {
		return fmt.Sprintf("%d: %s", year, NotKnown)
	}
	return fmt.Sprintf("%d: %s %s, %s", year, amount(f.Value), kinds[k.Kind].unit, f.Flag.Said())
}

// scaleUp is a scale from 0 that a figure stands on.
func scaleUp(most float64) atlas.Scale {
	s := atlas.Scale{To: atlas.Reaching(most, upSteps)}
	for i := range upSteps + 1 {
		at := s.To * float64(i) / upSteps
		s.Marks = append(s.Marks, atlas.Mark{At: at, Label: amount(at)})
	}
	return s
}

// years is a scale with its first and last year and those between that end a stretch of twenty.
func years(first, last int) atlas.Scale {
	const every, clear = 20, 10 // years
	s := atlas.Scale{From: float64(first), To: float64(last)}
	mark := func(year int) {
		s.Marks = append(s.Marks, atlas.Mark{At: float64(year), Label: strconv.Itoa(year)})
	}
	mark(first)
	for year := first; year <= last-clear; year++ {
		if year%every == 0 && year >= first+clear {
			mark(year)
		}
	}
	mark(last)
	return s
}

// FitRow is a year in the table of what does not fit together.
type FitRow struct {
	Year             string
	Harvest, Exports Cell
}

// FitPage is a large harvest with hardly any exports (FR-026): both figures of the year, with a chart
// and a table of the years round it. Nothing says why.
type FitPage struct {
	Year             string
	Harvest, Exports Cell
	Says             string
	Crop, Out        Bars
	Rows             []FitRow
}

// fitYear is the last year a country's figures do not fit together; 0 for none.
func (d *Desk) fitYear(c *growers.Country) (last int) {
	for _, year := range c.Harvest.Years {
		if c.FewExports(year) {
			last = year
		}
	}
	return last
}

// mostFitRows is how many years the table has.
const mostFitRows = 11

// TheFit is that page of the country showing. One whose figures all fit shows its last year and has
// nothing to say of it.
func (d *Desk) TheFit() FitPage {
	c := d.Growers.One(d.page.World.Country)
	year := d.fitYear(c)
	page := FitPage{Crop: d.bars(harvestOf(c)), Out: d.bars(kept{Exported, c.Exports})}
	if year == 0 {
		year = d.Growers.Last()
	} else {
		page.Says = fmt.Sprintf("For the same year FAO gives exports of only %s of green coffee.", worded(c.Exports, year))
	}
	page.Year = strconv.Itoa(year)
	unit := func(of Cell) Cell {
		if of.Value != NotKnown {
			of.Value += tonnes
		}
		return of
	}
	page.Harvest, page.Exports = unit(cell(c.Harvest, year)), unit(cell(c.Exports, year))
	const after = 5 // years of the table after that one
	newest := min(year+after, d.Growers.Last())
	for y := newest; y > newest-mostFitRows && y >= d.Growers.First(); y-- {
		page.Rows = append(page.Rows, FitRow{Year: strconv.Itoa(y), Harvest: cell(c.Harvest, y), Exports: cell(c.Exports, y)})
	}
	return page
}

// SeeFigures shows the figures of the country showing: those that do not fit together first, from
// where the others are a button away. SeeAllFigures shows the others and SeeMap its map.
func (d *Desk) SeeFigures() {
	d.page.World.View = CountryFigures
	if d.fitYear(d.onCountry()) != 0 {
		d.page.World.View = CountryFit
	}
}

func (d *Desk) SeeAllFigures() { d.page.World.View = CountryFigures }
func (d *Desk) SeeMap()        { d.page.World.View = OneCountry }
