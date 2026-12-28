package application_test

import (
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/growers"
	"inkbrew/testkit"
)

// The rooms of the tests: wide has one map, tall two, one of them for a country.
var (
	wide    = MapRoom{Map: image.Pt(2080, 744)}
	tall    = MapRoom{Map: image.Pt(1500, 560), Above: image.Pt(1500, 552)}
	aCorner = MapRoom{Map: image.Pt(2080, 548)}
)

func same2[T any](t *testing.T, what string, got, want []T, eq func(a, b T) bool) {
	t.Helper()
	if !slices.EqualFunc(got, want, eq) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// writtenOn draws a line in the notebook of the page showing, which is kept under key; it answers
// what the list of notes then calls it.
func writtenOn(t *testing.T, d desk, key string) string {
	t.Helper()
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	kept, err := d.books.Read(key)
	same(t, key+" is kept", err == nil && kept.Written() == 1, true)
	return d.Notes()[0].Name + ", " + d.Notes()[0].Sort
}

func list[T comparable](t *testing.T, what string, got, want []T) {
	t.Helper()
	same2(t, what, got, want, func(a, b T) bool { return a == b })
}

// FR-022: the map of the last year has five steps of the harvest with how many countries each has,
// the year, the world's harvest and the largest of it.
func TestTheMapOfAYear(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	of := d.TheWorld(wide)
	same(t, "the year", of.Year.Value, "2024")
	same(t, "the world's harvest", of.Harvest, "11,284,877 t")
	list(t, "the key", of.Key, []KeyRow{
		{4, "from 1,000,000 t", "2"}, {3, "from 100,000 t", "13"}, {2, "from 10,000 t", "18"}, {1, "from 1,000 t", "17"}, {0, "under 1,000 t", "28"}, {NotKnownAt, "not known", "1"}, {NoHarvest, "no harvest given", ""},
	})
	same(t, "the largest", of.Largest[0], HarvestRow{"BR", "Brazil", "3,387,724 t"})
	same(t, "how many are named", len(of.Largest), 6)
	same(t, "Brazil's step", of.Steps["BR"], 4)
	same(t, "all have an outline", of.Apart, "")
	same(t, "it goes closer and no wider", of.Closer && !of.Wider, true)
	same(t, "one map", of.Above == nil && of.Part == nil && of.Named == "", true)
	d.StepYear(-(2024 - 1961))
	of = d.TheWorld(wide)
	same(t, "what is not drawn in 1961", of.Apart, "Not on the map: Ethiopia PDR, Guadeloupe, Martinique.")
	same(t, "a harvest of nothing is not one", of.Key[len(of.Key)-1].Words, "none or none given")
}

// FR-005: a harvest of the world that there is no figure of is said to be not known.
func TestAWorldOfWhichNothingIsKnown(t *testing.T) {
	t.Parallel()
	from := testkit.Sources()
	from.Growers = growers.New(nil, nil, nil, nil)
	d := Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
	same(t, "its harvest", d.TheWorld(wide).Harvest, "not known")
}

// FR-022: a tap on a country opens its page; one on the sea or on a country that never grew coffee
// opens nothing.
func TestATapOpensACountry(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	on := d.TheWorld(wide).Map
	tap := func(lon, lat float64) {
		x, y := on.Pixel(geography.Place{Lon: lon, Lat: lat})
		d.OpenAt(image.Pt(int(x), int(y)), on)
	}
	before := d.Page()
	tap(-30, 30)
	tap(20, 65)
	same(t, "nothing there", d.Page(), before)
	tap(-50, -10)
	same(t, "in Brazil", d.Head().Title, "Brazil")
}

// FR-023, FR-005: the year goes from the first to the last there is. 2023 shows Nicaragua filled and
// 2024 shows it as not known, never as 0.
func TestSteppingTheYear(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	last := d.TheWorld(wide)
	same(t, "Nicaragua in 2024", last.Steps["NI"], NotKnownAt)
	same(t, "nothing after the last", last.Year.More, false)
	d.StepYear(1)
	same(t, "stays at the last", d.Year(), 2024)
	d.StepYear(-1)
	same(t, "Nicaragua in 2023", d.TheWorld(wide).Steps["NI"], 3)
	same(t, "the world in 2023", d.TheWorld(wide).Harvest, "11,092,849 t")
	d.StepYear(-1000)
	first := d.TheWorld(wide).Year
	same(t, "the first", first.Value, "1961")
	same(t, "nothing before it", !first.Less && first.More, true)
	same(t, "what the page is called", d.Page().World.Year, 1961)
}

// FR-022: under a map of the whole world the other opens on middle America, where the countries are
// small; the whole says which part it is.
func TestTwoMaps(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	of := d.TheWorld(tall)
	same(t, "its name", of.Named, "Middle America, closer")
	same(t, "both are there", of.Above != nil && of.Part != nil, true)
	same(t, "Nicaragua is in it", of.Part.NorthWest.Lon < -86 && of.Part.SouthEast.Lon > -84, true)
	for range 9 {
		d.ZoomMap(-1, tall)
	}
	of = d.TheWorld(tall)
	same(t, "it goes no wider than the other", of.Wider, false)
	same(t, "a part of another name", of.Named, "The part in the dashed line, closer")
	d.ZoomMap(1, wide)
	d.DragMap(image.Pt(50, 0), wide)
	same(t, "it was pulled", d.TheWorld(wide).Map.Middle != d.TheWorld(tall).Above.Middle, true)
	for range 9 {
		d.ZoomMap(1, wide)
	}
	same(t, "it goes no closer", d.TheWorld(wide).Closer, false)
}

func names(of CountriesPage, n int) (out []string) {
	for _, r := range of.Rows[:n] {
		out = append(out, r.Name)
	}
	return out
}

// FR-024, FR-005: the list has each country's harvest, area and yield, sorted by any of them or by
// name; a figure that is not official has its flag's word and one that is not there "not known".
func TestTheList(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	d.SeeCountries()
	of := d.TheCountries()
	list(t, "by harvest", names(of, 3), []string{"Brazil", "Vietnam", "Colombia"})
	at := func(id string) CountryRow {
		return of.Rows[slices.IndexFunc(of.Rows, func(r CountryRow) bool { return r.ID == id })]
	}
	same(t, "Brazil", at("BR").Cells, [3]Cell{{Value: "3,387,724"}, {Value: "1,943,977"}, {Value: "1,743"}})
	same(t, "the Central African Republic", at("CF"), CountryRow{"CF", "Central African Republic", "exports: 50 t", [3]Cell{{"324,923", "worked out by FAO"}, {"943,748", "worked out by FAO"}, {"344", "estimated"}}})
	same(t, "Nicaragua", at("NI").Cells, [3]Cell{{Value: "not known"}, {Value: "not known"}, {Value: "not known"}})
	same(t, "the smallest", at("CK").Cells[0].Value, "0.37")
	same(t, "the last has no figure", of.Rows[len(of.Rows)-1].Name, "Nicaragua")
	for by, want := range map[CountrySort][]string{ByArea: {"Brazil", "Indonesia", "Central African Republic"}, ByName: {"Angola", "Belize", "Benin"}, ByYield: names(of, 0)} {
		d.SortCountries(by)
		sorted := d.TheCountries()
		list(t, "sorted", names(sorted, len(want)), want)
		same(t, "it says by what", sorted.Sorts[by].On, true)
	}
	d.SortCountries(ByYield)
	of = d.TheCountries()
	same(t, "the greatest yield is above", d.Growers.One(of.Rows[0].ID).Yield.Values[0] > 0, true)
}

// FR-027: China is the mainland alone and Taiwan a country of its own; no row adds any up and the
// world's harvest is FAO's own.
func TestNothingIsAddedUp(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountries()
	seen := map[string]string{}
	for _, r := range d.TheCountries().Rows {
		seen[r.Name] = r.Cells[0].Value
		same(t, r.ID+" is FAO's own row", d.Growers.One(r.ID).M49 != "", true)
	}
	same(t, "China", seen["China, mainland"] != "" && seen["Taiwan"] != "" && seen["China"] == "", true)
	total, _ := d.Growers.World.Harvest.In(d.Year())
	same(t, "the world's flag is FAO's", total.Flag == harvests.Estimated || total.Flag == harvests.WorkedOut || total.Flag == harvests.Official, true)
	same(t, "and it is no row", seen["World"], "")
}

// FR-003, FR-004, FR-008, FR-016: what a page of the countries is called, where its figures are
// from, what its notes are kept under and what lies before and after it.
func TestWhatThePagesOfTheWorldAreCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	d.StepYear(-1)
	d.Keep()
	d.SeeCountries()
	d.Keep()
	same(t, "the list has no notes", d.NotesLabel(), "")
	same(t, "the title of the list", d.Head().Title, "Countries")
	same(t, "the list's credit", d.Head().Credit, "Harvest, area, yield and exports of green coffee: FAO, FAOSTAT, CC BY 4.0.")
	d.SeeCountry("CF")
	d.Keep()
	same(t, "a country with no places", d.Head().Credit, "Harvest: FAO, FAOSTAT, CC BY 4.0. Outlines: Natural Earth, public domain.")
	same(t, "it has no article", d.Article(), "")
	d.SeeFigures()
	d.Keep()
	d.SeeAllFigures()
	d.Keep()
	same(t, "the credit of figures", d.Head().Credit, "Figures of green coffee: FAO, FAOSTAT, CC BY 4.0.")
	rows, _ := d.Bookmarks()
	var called []string
	for _, r := range rows {
		called = append(called, r.Name)
	}
	list(t, "what is kept", called, []string{"Central African Republic: its figures", "Central African Republic: harvest and exports", "Central African Republic", "Countries, 2023", "World, 2023"})
	d.SeeCountry("ID")
	same(t, "words and places", d.Head().Credit, "Harvest: FAO, FAOSTAT, CC BY 4.0. Places and words: Wikipedia, CC BY-SA 4.0. Outlines: Natural Earth, public domain.")
	same(t, "its article", d.Article() != "", true)
	same(t, "its notes", writtenOn(t, d, "country/ID"), "Indonesia, Country")
	d.Move(1)
	same(t, "the next by name", d.Head().Title, "Jamaica")
	d.Move(-1)
	d.First()
	same(t, "back to the list", d.Head().Title, "Countries")
	d.First()
	same(t, "back to the map", d.Head().Title, "World")
}

// FR-014: a country is found by its name and by the one FAO has for it, a place by its own, which
// opens its country with its words.
func TestFindingAPlace(t *testing.T) {
	t.Parallel()
	d := opened()
	found := d.Find("Kintamani")
	same(t, "what it is", found.Rows[0].Under, "Place in Indonesia")
	d.Look(found.Rows[0].At)
	of := d.TheCountry(aCorner)
	same(t, "its words", of.Chosen && strings.Contains(of.Told, "Kintamani"), true)
	same(t, "by FAO's name", d.Find("Viet Nam").Rows[0].Name, "Vietnam")
}
