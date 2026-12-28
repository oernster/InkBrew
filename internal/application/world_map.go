package application

import (
	"cmp"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"

	"inkbrew/internal/domain/growers"
)

// The map of the world reaches as far as any country that grows coffee: the smallest lie on both
// sides of the Pacific. The one under it that moves goes further out, so that it opens as wide as
// middle America; past the ends of the world there is nothing on it.
var (
	worldExtent   = geography.Extent{West: -178, East: 180, South: -47, North: 66, Squeeze: 1, MostZoom: 6}
	closerExtent  = geography.Extent{West: -191, East: 201, South: -60, North: 80, Squeeze: 1, MostZoom: 6}
	middleAmerica = geography.View{Middle: geography.Place{Lon: -82.5, Lat: 14.35}, Zoom: 3}
)

// What is written over the map that moves: its name as it opens, else that it is the part marked.
const (
	middleName = "Middle America, closer"
	markedName = "The part in the dashed line, closer"
)

// MapRoom is how large a page's map is drawn in pixels. Above is the size of the map of the whole
// world over it; a layout with no room for that has none.
type MapRoom struct{ Map, Above image.Point }

func (r MapRoom) two() bool { return r.Above != image.Point{} }

// on is the map that moves with the least it goes in: under one of the whole world only a part is
// worth showing.
func (r MapRoom) on() (e geography.Extent, least int) {
	if r.two() {
		return closerExtent, 1
	}
	return worldExtent, 0
}

// What a country has on the map in the place of a step of its harvest.
const (
	NoHarvest  = -1 // none that year or none given
	NotKnownAt = -2 // it had one the year before and FAO gives none for this one
)

// KeyRow is a line of the map's key: a step of the harvest or one of the two above. Count is how
// many countries it is of; empty where that is not told.
type KeyRow struct {
	Step         int
	Words, Count string
}

// HarvestRow is a country beside its harvest.
type HarvestRow struct{ ID, Name, Harvest string }

// WorldPage is the map of a year's harvests (FR-022). Above is the whole world over it where there is
// room, with Part marked on it and Named written on the other. Steps are what each country is filled
// with by its code; one that is not there has NoHarvest. Apart are those with a harvest and no
// outline.
type WorldPage struct {
	Map           atlas.MapChart
	Above         *atlas.MapChart
	Part          *atlas.MapPart
	Named         string
	Steps         map[string]int
	Year          atlas.Stepper
	Harvest       string // the world's
	Key           []KeyRow
	Largest       []HarvestRow
	Apart         string
	Closer, Wider bool
}

// mostLargest is how many of the largest harvests a page may name.
const mostLargest = 6

// tonnes is the unit of a harvest and of exports.
const tonnes = " t"

// amount is a figure of FAO's as the pages write it: whole, the smallest with two digits.
func amount(v float64) string {
	const small, digits, bits = 10, 2, 64
	if v < small {
		return strconv.FormatFloat(v, 'g', digits, bits)
	}
	return atlas.Count(int(math.Round(v)))
}

// TheWorld is that page.
func (d *Desk) TheWorld(room MapRoom) WorldPage {
	year, view := d.Year(), d.worldView(room)
	e, least := room.on()
	page := WorldPage{
		Map: d.worldMap(e, view, room.Map), Steps: d.stepsIn(year), Closer: view.Zoom < e.MostZoom, Wider: view.Zoom > least,
		Year:    d.yearStepper(),
		Harvest: worded(d.Growers.World.Harvest, year), Largest: d.largest(year), Apart: d.undrawn(year),
	}
	page.Key = d.harvestKey(year)
	if room.two() {
		whole := d.worldMap(worldExtent, worldExtent.Whole(), room.Above)
		page.Above, page.Named = &whole, markedName
		page.Part = &atlas.MapPart{NorthWest: page.Map.Place(0, 0), SouthEast: page.Map.Place(float64(room.Map.X), float64(room.Map.Y))}
		if view == middleAmerica {
			page.Named = middleName
		}
	}
	return page
}

// worded is the figure of a year with its unit; not known where there is none (FR-005).
func worded(of harvests.Series, year int) string {
	f, known := of.In(year)
	if !known {
		return NotKnown
	}
	return amount(f.Value) + tonnes
}

// worldMap is a view of the world, on which each country that has a page opens it.
func (d *Desk) worldMap(e geography.Extent, v geography.View, room image.Point) atlas.MapChart {
	return atlas.MapChart{Frame: e.On(v, room.X, room.Y), Outlines: d.Outlines, Counts: d.opening()}
}

func (d *Desk) opening() map[string]int {
	out := map[string]int{}
	for _, c := range d.Growers.All() {
		out[c.ID] = 1
	}
	return out
}

// stepsIn are what each country is filled with in a year.
func (d *Desk) stepsIn(year int) map[string]int {
	out := map[string]int{}
	for _, c := range d.Growers.Growing(year) {
		f, _ := c.Harvest.In(year)
		out[c.ID] = growers.Step(f.Value)
	}
	for _, c := range d.Growers.Missing(year) {
		out[c.ID] = NotKnownAt
	}
	return out
}

// harvestKey names the steps, the highest first, then what is not known.
func (d *Desk) harvestKey(year int) (rows []KeyRow) {
	count := map[int]int{}
	for _, step := range d.stepsIn(year) {
		count[step]++
	}
	for i := len(growers.Steps) - 1; i >= 0; i-- {
		words := "from " + amount(growers.Steps[i]) + tonnes
		if i == 0 {
			words = "under " + amount(growers.Steps[1]) + tonnes
		}
		rows = append(rows, KeyRow{Step: i, Words: words, Count: strconv.Itoa(count[i])})
	}
	none := "no harvest given"
	if len(d.Growers.Where(func(c *growers.Country) bool { f, given := c.Harvest.In(year); return given && f.Value == 0 })) > 0 {
		none = "none or none given"
	}
	return append(rows, KeyRow{Step: NotKnownAt, Words: NotKnown, Count: strconv.Itoa(count[NotKnownAt])}, KeyRow{Step: NoHarvest, Words: none})
}

// largest are the largest harvests of a year.
func (d *Desk) largest(year int) (out []HarvestRow) {
	some := d.Growers.Growing(year)
	slices.SortStableFunc(some, d.sorted(ByHarvest, year))
	for _, c := range some[:min(len(some), mostLargest)] {
		out = append(out, HarvestRow{ID: c.ID, Name: c.Name, Harvest: worded(c.Harvest, year)})
	}
	return out
}

// undrawn names the countries with a harvest in a year and no outline; empty for none.
func (d *Desk) undrawn(year int) string {
	var names []string
	for id := range d.stepsIn(year) {
		if c := d.Growers.One(id); !c.Outline {
			names = append(names, c.Name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.SortFunc(names, cmp.Compare)
	return "Not on the map: " + strings.Join(names, ", ") + "."
}

// worldView is the part of the world the map shows in a room.
func (d *Desk) worldView(room MapRoom) geography.View {
	v := d.page.World.Map
	switch {
	case room.two() && v.Zoom < 1:
		return middleAmerica
	case v == geography.View{}:
		return worldExtent.Whole()
	}
	return v
}

// mapShowing is the map showing with the least it goes in and the part of the page that keeps its view.
func (d *Desk) mapShowing(room MapRoom) (e geography.Extent, f geography.Frame, least int, kept *geography.View) {
	at := &d.page.World
	if at.View == OneCountry {
		e = d.countryExtent()
		return e, e.On(d.countryView(e), room.Map.X, room.Map.Y), 0, &at.Near
	}
	e, least = room.on()
	return e, e.On(d.worldView(room), room.Map.X, room.Map.Y), least, &at.Map
}

// ZoomMap draws the map showing by steps closer about its middle; steps below nought are wider.
func (d *Desk) ZoomMap(by int, room MapRoom) {
	e, f, least, kept := d.mapShowing(room)
	if v, ok := e.Zoomed(f.View, by, f.Middle); ok && v.Zoom >= least {
		*kept = e.On(v, room.Map.X, room.Map.Y).View
	}
}

// DragMap pulls the map showing by some pixels.
func (d *Desk) DragMap(by image.Point, room MapRoom) {
	e, f, _, kept := d.mapShowing(room)
	*kept = e.Dragged(f, by.X, by.Y)
}

// OpenAt opens the country drawn at a pixel of a map; one that never grew coffee has no page.
func (d *Desk) OpenAt(at image.Point, on atlas.MapChart) {
	if code := on.Tapped(at); code != "" {
		d.SeeCountry(code)
	}
}

// StepYear shows the year n on (FR-023); it stays between the first and the last known.
func (d *Desk) StepYear(n int) {
	year := max(d.Growers.First(), min(d.Year()+n, d.Growers.Last()))
	if year == d.Growers.Last() {
		year = 0
	}
	d.page.World.Year = year
}

// Year is the one that the map and the list show.
func (d *Desk) Year() int {
	if y := d.page.World.Year; y != 0 {
		return y
	}
	return d.Growers.Last()
}
