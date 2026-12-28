package application_test

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	. "inkbrew/internal/application"
)

func from(a, b image.Point) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}

// FR-025: a country's places are numbered from the west, on its map as in the key; one that its
// source tells of only in the past says so. Its harvest and its moments stand beside them.
func TestACountry(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("ID")
	of := d.TheCountry(aCorner)
	same(t, "all places are in the key", len(of.Places), 14)
	same(t, "all are on the map", len(of.Marks), 14)
	same(t, "the first", of.Places[0].Name, "Lake Laut Tawar, in the past")
	same(t, "the second", of.Places[1].Name, "Sidikalang")
	for i, m := range of.Marks {
		same(t, "the number", m.Number, i+1)
		same(t, "the same as in the key", m.PlaceRow, of.Places[i])
	}
	same(t, "the harvest", of.Harvest.Short, "2024: 807,578 t")
	same(t, "all official", of.Harvest.Every, true)
	same(t, "a moment", of.Ways[0].Words, "1696: Coffee seedlings reach Java")
	same(t, "a tap opens it", d.SeeRef(of.Ways[0].Ref), true)
	same(t, "the moment's page", d.Page().Subject, History)
	d.SeeCountry("ET")
	ways := d.TheCountry(aCorner).Ways
	same(t, "a legend is called one", slices.ContainsFunc(ways, func(w Way) bool { return strings.HasPrefix(w.Words, "A legend: ") }), true)
	same(t, "a custom of its own", slices.ContainsFunc(ways, func(w Way) bool { return strings.HasPrefix(string(w.Ref), "custom/") }), true)
}

// FR-025: no number hides another and none hides the place of one, in any country.
func TestTheNumbersStandApart(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, c := range d.Growers.All() {
		d.SeeCountry(c.ID)
		marks := d.TheCountry(aCorner).Marks
		for i, a := range marks {
			for _, b := range marks[:i] {
				if from(a.At, b.At) < 2*MarkRound {
					t.Errorf("%s: %s and %s stand on each other", c.ID, a.Name, b.Name)
				}
				if from(a.At, b.Dot) < MarkRound && a.Dot != b.Dot || from(b.At, a.Dot) < MarkRound && a.Dot != b.Dot {
					t.Errorf("%s: %s and %s: a number hides a place", c.ID, a.Name, b.Name)
				}
			}
		}
	}
	d.SeeCountry("NI")
	same(t, "a line leads to one with no room", slices.ContainsFunc(d.TheCountry(aCorner).Marks, PlaceMark.Led), true)
	const narrow = 100 // too small for ten numbers beside each other
	same(t, "with no room anywhere all are there", len(d.TheCountry(MapRoom{Map: image.Pt(narrow, narrow)}).Marks), 10)
}

// FR-025: a tap on a number or its line in the key has the words of that place; another tap has those
// the page opened with. A tap beside the country opens its neighbour.
func TestTheWordsOfAPlace(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("BR")
	of := d.TheCountry(aCorner)
	same(t, "words before any tap", !of.Chosen && of.Told != "", true)
	first := of.Marks[0]
	d.TapCountry(first.At.Add(image.Pt(10, 0)), of)
	now := d.TheCountry(aCorner)
	same(t, "chosen", now.Chosen && now.Places[0].On, true)
	same(t, "its words", now.Told, strings.Join(d.Growers.Places.One(first.ID).Words.Sentences, " "))
	d.SeePlace(first.ID)
	same(t, "back to the others", d.TheCountry(aCorner).Told, of.Told)
	x, y := of.Map.Pixel(d.Growers.Of("PE")[0].At())
	d.TapCountry(image.Pt(int(x), int(y)), of)
	same(t, "the neighbour", d.Head().Title, "Peru")
	d.SeeCountry("PG")
	same(t, "no words that lean on others", d.TheCountry(aCorner).Told, "")
	d.SeeCountry("ID")
	same(t, "nor words of a neighbouring one", strings.Contains(d.TheCountry(aCorner).Told, "neighbouring"), false)
}

// FR-025: a country's map goes closer and wider; what is off it has no number. The next country opens
// at its own part.
func TestTheMapOfACountry(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("ID")
	before := len(d.TheCountry(aCorner).Marks)
	for range 9 {
		d.ZoomMap(1, aCorner)
	}
	of := d.TheCountry(aCorner)
	same(t, "as close as it goes", !of.Closer && of.Wider, true)
	same(t, "fewer numbers on it", len(of.Marks) < before, true)
	same(t, "all in the key", len(of.Places), before)
	d.DragMap(image.Pt(100, 0), aCorner)
	same(t, "it was pulled", d.TheCountry(aCorner).Map.Middle != of.Map.Middle, true)
	d.Move(1)
	d.Move(-1)
	same(t, "it opens as before", len(d.TheCountry(aCorner).Marks), before)
	d.SeeCountry("martinique")
	none := d.TheCountry(aCorner)
	same(t, "one with no outline says so", none.Map == nil && none.NoMap == "There is no map: Natural Earth has no outline for it.", true)
	same(t, "its credit names no outlines", strings.Contains(d.Head().Credit, "Outlines"), false)
}
