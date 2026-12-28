package application

import (
	"cmp"
	"image"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/growers"
)

// PlaceMark is a growing place on the map of its country, in pixels from the corner of that map.
// Dot is where it lies and At where its number stands: beside the dot at the end of a line where
// others are close, else on it.
type PlaceMark struct {
	PlaceRow
	Dot, At image.Point
}

// Led says that a line leads from the place to its number.
func (m PlaceMark) Led() bool { return m.Dot != m.At }

// PlaceRow is a place in the key. Past says that its source tells of it only in the past; On that its
// words are those shown.
type PlaceRow struct {
	Number   int
	ID, Name string
	Past, On bool
}

// Way leads to the page of a moment or a custom.
type Way struct {
	Words string
	Ref   told.Ref
}

// CountryPage is a country (FR-025). Map is nil for one with no outline, which NoMap then says. Told
// are the words of the place in the key that is chosen, else some that stand alone; Label stands over
// words that need one. Fit says that its figures have a year that does not fit together, whose page
// comes first (FR-026).
type CountryPage struct {
	Map           *atlas.MapChart
	NoMap         string
	Marks         []PlaceMark
	Places        []PlaceRow
	Label, Told   string
	Chosen        bool
	Harvest       Bars
	Ways          []Way
	Closer, Wider bool
	Fit           bool
}

const (
	noOutline = "There is no map: Natural Earth has no outline for it."
	inThePast = ", in the past"
	aLegend   = "A legend: "
)

// TheCountry is that page.
func (d *Desk) TheCountry(room MapRoom) CountryPage {
	c := d.Growers.One(d.page.World.Country)
	page := CountryPage{NoMap: noOutline, Harvest: d.bars(harvestOf(c)), Ways: d.waysOf(c.ID), Fit: d.fitYear(c) != 0}
	placed := d.numbered(c.ID)
	for i, p := range placed {
		row := PlaceRow{Number: i + 1, ID: p.ID, Name: p.Name, Past: p.Past, On: p.ID == d.page.World.Place}
		if p.Past {
			row.Name += inThePast
		}
		page.Places = append(page.Places, row)
	}
	if of, chosen := d.toldOfPlace(placed); of != nil {
		page.Chosen, page.Label, page.Told = chosen, of.Label, strings.Join(of.Words.Sentences, " ")
	}
	if c.Outline {
		e, f, _, _ := d.mapShowing(room)
		page.NoMap = ""
		page.Map = &atlas.MapChart{Frame: f, Outlines: d.Outlines, Counts: d.opening(), Here: c.ID}
		page.Closer, page.Wider = f.Zoom < e.MostZoom, f.Zoom > 0
		page.Marks = placeMarks(f, placed, page.Places)
	}
	return page
}

// numbered are the places of a country as they are numbered: from the west.
func (d *Desk) numbered(country string) []*growers.Place {
	of := d.Growers.Of(country)
	slices.SortStableFunc(of, func(a, b *growers.Place) int { return cmp.Compare(a.Lon, b.Lon) })
	return of
}

// toldOfPlace is the place whose words are shown: the one chosen, else that of the fewest words among
// those told of as they are now and not out of a longer passage; nil where there is none.
func (d *Desk) toldOfPlace(some []*growers.Place) (of *growers.Place, chosen bool) {
	if p := d.Growers.Places.One(d.page.World.Place); p != nil && slices.Contains(some, p) {
		return p, true
	}
	long := func(p *growers.Place) int { return utf8.RuneCountInString(strings.Join(p.Words.Sentences, " ")) }
	for _, p := range some {
		if p.Label == "" && !p.Past && !leansOn(p.Words.Sentences[0]) && (of == nil || long(p) < long(of)) {
			of = p
		}
	}
	return of, false
}

// pointing are words inside a sentence that point at another place or thing told of before it.
var pointing = []string{"neighbouring", "this type"}

// leansOn says that a sentence makes no sense without the one before it.
func leansOn(s string) bool {
	return slices.ContainsFunc(leaning, func(w string) bool { return strings.HasPrefix(s, w) }) ||
		slices.ContainsFunc(pointing, func(w string) bool { return strings.Contains(s, w) })
}

// waysOf are the moments of a country by date, then its customs.
func (d *Desk) waysOf(country string) (out []Way) {
	for _, m := range d.Moments.In(country) {
		words := m.Date + ": " + m.Title
		if m.Legend {
			words = aLegend + m.Title
		}
		out = append(out, Way{Words: words, Ref: told.Ref("moment/" + m.ID)})
	}
	for _, c := range d.Customs.In(country) {
		out = append(out, Way{Words: c.Name, Ref: told.Ref("custom/" + c.ID)})
	}
	return out
}

// SeePlace shows the words of a place in the country showing; those it opened with where they are
// shown already.
func (d *Desk) SeePlace(id string) {
	at := &d.page.World
	if at.Place == id {
		id = ""
	}
	at.Place = id
}

const (
	// countryOpensAt is how many times a country's map can go wider than it opens;
	// countryClosest how close it goes.
	countryOpensAt, countryClosest = 2, 5
	// leastCountrySpan is the least a country's map shows, in degrees; mapMargin what it
	// leaves free round the country, as a share of it.
	leastCountrySpan, mapMargin = 0.2, 0.12
)

// countryExtent is what the map of the country showing may show: it opens on the country's main
// part with its places and goes out to several times that.
func (d *Desk) countryExtent() geography.Extent {
	const unit, half, halfTurn = geography.UnitsPerDegree, 2, 180
	id := d.page.World.Country
	b := d.Outlines.Main(d.Outlines.Land(id))
	for _, p := range d.Growers.Of(id) {
		x, y := p.At().Units()
		b = b.Join(geography.Box{West: x, South: y, East: x, North: y})
	}
	middle := geography.Place{Lon: (b.West + b.East) / half / unit, Lat: (b.South + b.North) / half / unit}
	reach := func(span float64) float64 {
		return max(leastCountrySpan, span/unit*(1+mapMargin)) * math.Exp2(countryOpensAt) / half
	}
	lon, lat := reach(b.East-b.West), reach(b.North-b.South)
	return geography.Extent{
		West: middle.Lon - lon, East: middle.Lon + lon, South: middle.Lat - lat, North: middle.Lat + lat,
		Squeeze: math.Cos(middle.Lat * math.Pi / halfTurn), MostZoom: countryClosest,
	}
}

// countryView is the part of the country's map showing.
func (d *Desk) countryView(e geography.Extent) geography.View {
	if v := d.page.World.Near; v != (geography.View{}) {
		return v
	}
	v := e.Whole()
	v.Zoom = countryOpensAt
	return v
}

// markReach is how far from the middle of a number a tap finds it: a finger is wider than it.
const markReach = 40

// TapCountry answers a tap at a pixel of a country's map: the words of the place whose number is
// nearest, else the neighbour that is there.
func (d *Desk) TapCountry(at image.Point, of CountryPage) {
	nearest, reach := "", markReach*markReach
	for _, m := range of.Marks {
		if off := m.At.Sub(at); off.X*off.X+off.Y*off.Y < reach {
			nearest, reach = m.ID, off.X*off.X+off.Y*off.Y
		}
	}
	if nearest == "" {
		d.OpenAt(at, *of.Map)
		return
	}
	d.SeePlace(nearest)
}
