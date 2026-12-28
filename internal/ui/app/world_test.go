package app

import (
	"fmt"
	"image"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/paint"
	"inkbrew/testkit"
)

// seen says what part of a map shows.
func seen(of worded.MapChart) string {
	return fmt.Sprintf("step %d at %.0f, %.0f", of.Zoom, of.Middle.Lon, of.Middle.Lat)
}

func (p drawn) World(h worded.Head, of application.WorldPage) atlas.Drawn {
	return p.Said(p.Painter.World(h, of), "world %s: %s", of.Year.Value, seen(of.Map))
}

func (p drawn) Countries(h worded.Head, of application.CountriesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Countries(h, of, page), "countries %s: %s first, page %d", of.Year.Value, of.Rows[0].Name, page)
}

func (p drawn) Country(h worded.Head, of application.CountryPage, page int, article bool, says string) atlas.Drawn {
	where := of.NoMap
	if of.Map != nil {
		where = seen(*of.Map)
	}
	on := 0
	for _, row := range of.Places {
		if row.On {
			on = row.Number
		}
	}
	return p.Said(p.Painter.Country(h, of, page, article, says), "country %s: %s; place %d; page %d", h.Title, where, on, page)
}

func (p drawn) Figures(h worded.Head, of application.FiguresPage, article bool, says string) atlas.Drawn {
	return p.Said(p.Painter.Figures(h, of, article, says), "figures of %s", h.Title)
}

func (p drawn) Fit(h worded.Head, of application.FitPage) atlas.Drawn {
	return p.Said(p.Painter.Fit(h, of), "harvest and exports of %s", h.Title)
}

// wide opens the world on its side, where one map shows all of it.
func wide(t *testing.T) *rig {
	r := opened(t, application.World)
	r.Sees("world 2024: step 3")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("world 2024: step 0")
	return r
}

// beside is a desk of the test's own over the same data.
func beside(r *rig) *application.Desk {
	return application.Open(testkit.Sources(), testkit.NewOwn().Kept(), &commonkit.Kept[worded.State[application.Page]]{}, &commonkit.Notebooks[string]{}, r.Log)
}

// on is where a place is on the screen when a map is drawn in a box.
func on(m worded.MapChart, box image.Rectangle, lon, lat float64) image.Point {
	x, y := m.Pixel(geography.Place{Lon: lon, Lat: lat})
	return box.Min.Add(image.Pt(int(x), int(y)))
}

// country is the place in the list by harvest of a country.
func country(t *testing.T, d *application.Desk, id string) int {
	t.Helper()
	i := slices.IndexFunc(d.TheCountries().Rows, func(r application.CountryRow) bool { return r.ID == id })
	if i < 0 {
		t.Fatalf("no line of %s", id)
	}
	return i
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestWorldOpens(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-022, FR-023: the arrows step the year; a tap on a country opens it, in portrait on the map of
// the whole world too, as does the name of one of the largest harvests.
func TestTheMapOfTheWorld(t *testing.T) {
	t.Parallel()
	r := wide(t)
	d := beside(r)
	r.Does(paint.StepYear, -1)
	r.Sees("world 2023: ")
	r.Does(paint.StepYear, 1)
	r.Sees("world 2024: ")
	box := layout.Landscape.World.Harvests.Map
	r.Screen.Tap(on(d.TheWorld(application.MapRoom{Map: box.Size()}).Map, box, -50, -10))
	r.Sees("country Brazil: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("countries 2024: Brazil first")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("world 2024: ")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("world 2024: step 3")
	tall := layout.Portrait.World.Harvests
	of := d.TheWorld(application.MapRoom{Map: tall.Map.Size(), Above: tall.Above.Size()})
	r.Screen.Tap(on(*of.Above, tall.Above, 40, 8))
	r.Sees("country Ethiopia: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("countries")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("world")
	r.Does(paint.SeeLargest, 1)
	r.Sees("country Vietnam: ")
}

// FR-022: the buttons and the finger move the map; a drag anywhere else is a tap where it ends.
func TestTheMapMoves(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(paint.ZoomMap, 1)
	r.Sees("world 2024: step 1 at 1, 10")
	middle := layout.Landscape.World.Harvests.Map.Min.Add(image.Pt(900, 300))
	r.Screen.Drag(surface.Drag{From: middle, To: middle.Add(image.Pt(200, 0))})
	r.Sees("world 2024: step 1 at -16, 10")
	list := r.Box(paint.SeeCountries, 0)
	r.Screen.Drag(surface.Drag{From: list.Min.Add(image.Pt(5, 5)), To: list.Max.Sub(image.Pt(5, 5))})
	r.Sees("countries 2024")
	first := r.Box(paint.SeeCountry, 0)
	r.Screen.Drag(surface.Drag{From: middle, To: first.Min.Add(image.Pt(5, 5))})
	r.Sees("country Brazil")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Screen.Drag(surface.Drag{From: middle, To: r.Box(atlas.Open, 0).Min.Add(image.Pt(5, 5))})
	r.Sees("world 2024: ")
}

// FR-024: the list turns, is sorted another way from its first page on and opens a country.
func TestTheListOfCountries(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(paint.SeeCountries, 0)
	r.Sees("countries 2024: Brazil first, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("countries 2024: Brazil first, page 1")
	r.Does(paint.SortCountries, int(application.ByName))
	r.Sees("countries 2024: Angola first, page 0")
	r.Does(paint.StepYear, -1)
	r.Sees("countries 2023: Angola first")
	r.Does(paint.SeeCountry, 0)
	r.Sees("country Angola: ")
}

// FR-025: a tap on a number and one on its line in the key have the words of that place; the map
// moves, the figures and a moment open.
func TestACountrysPage(t *testing.T) {
	t.Parallel()
	r := wide(t)
	d := beside(r)
	r.Does(paint.SeeCountries, 0)
	r.Sees("countries")
	r.Does(paint.SeeCountry, country(t, d, "BR"))
	r.Sees("country Brazil: step 2", "place 0")
	d.SeeCountry("BR")
	box := layout.Landscape.World.Country.Map
	of := d.TheCountry(application.MapRoom{Map: box.Size()})
	r.Screen.Tap(box.Min.Add(of.Marks[1].At))
	r.Sees("country Brazil: step 2", fmt.Sprintf("place %d", of.Marks[1].Number))
	r.Does(paint.SeePlace, 0)
	r.Sees("place 1")
	r.Does(paint.ZoomMap, 1)
	r.Sees("country Brazil: step 3")
	middle := box.Min.Add(box.Size().Div(2))
	r.Screen.Drag(surface.Drag{From: middle, To: middle.Add(image.Pt(0, 90))})
	r.Sees("country Brazil: step 3")
	r.Does(paint.SeeFigures, 0)
	r.Sees("figures of Brazil")
	r.Does(paint.SeeMap, 0)
	r.Sees("country Brazil: ")
	r.Does(paint.SeeStory, 0)
	r.Sees("history: ")
}

// FR-025: a country with no outline has no map to move.
func TestACountryWithNoMap(t *testing.T) {
	t.Parallel()
	r := wide(t)
	for range 2024 - 1990 {
		r.Does(paint.StepYear, -1)
		r.Sees("world")
	}
	r.Does(paint.SeeCountries, 0)
	r.Sees("countries 1990")
	r.Does(paint.SortCountries, int(application.ByName))
	r.Sees("countries 1990: Angola first")
	d := beside(r)
	d.SortCountries(application.ByName)
	d.StepYear(1990 - 2024)
	at := country(t, d, "ethiopia-pdr")
	for page := range at / layout.Landscape.World.Countries.Rows {
		r.Does(atlas.Turn, page+1)
		r.Sees("countries 1990")
	}
	r.Does(paint.SeeCountry, at)
	r.Sees("country Ethiopia PDR: There is no map")
	box := layout.Landscape.World.Country.Map
	r.Screen.Drag(surface.Drag{From: box.Min.Add(image.Pt(9, 9)), To: r.Box(paint.SeeFigures, 0).Min.Add(image.Pt(9, 9))})
	r.Sees("figures of Ethiopia PDR")
}

// FR-026: the figures of a country whose harvest and exports do not fit together open on those; its
// area and its yield are a tap on.
func TestTheFiguresOfACountry(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(paint.SeeCountries, 0)
	r.Sees("countries")
	r.Does(paint.SeeCountry, country(t, beside(r), "CF"))
	r.Sees("country Central African Republic: ")
	r.Does(paint.SeeFigures, 0)
	r.Sees("harvest and exports of Central African Republic")
	r.Does(paint.SeeAllFigures, 0)
	r.Sees("figures of Central African Republic")
}
