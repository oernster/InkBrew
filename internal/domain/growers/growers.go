// Package growers is the countries that grow coffee: what each harvested in each year as FAO gives
// it, the places in it where coffee is grown and the names that are protected.
package growers

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/keyed"
)

// Flag is the letter FAO gives a figure.
type Flag byte

// The letters there are.
const (
	Official  Flag = 'A'
	Estimated Flag = 'E'
	WorkedOut Flag = 'I' // by FAO
	Elsewhere Flag = 'X' // from another body
)

// Said is the flag in words.
func (f Flag) Said() string {
	switch f {
	case Official:
		return "official"
	case Estimated:
		return "estimated"
	case WorkedOut:
		return "worked out by FAO"
	case Elsewhere:
		return "from another body"
	}
	return ""
}

// Figure is one of a year.
type Figure struct {
	Value float64
	Flag  Flag
}

// Series are the figures of one kind by year. A year that is not there is not known. Flags has a
// letter for each.
type Series struct {
	Years  []int
	Values []float64
	Flags  string
}

// In is the figure of a year; false where it is not known.
func (s Series) In(year int) (Figure, bool) {
	i, there := slices.BinarySearch(s.Years, year)
	if !there {
		return Figure{}, false
	}
	return Figure{Value: s.Values[i], Flag: Flag(s.Flags[i])}, true
}

// Holds says that a series is whole: its years in order, a value and a known letter for each.
func (s Series) Holds() bool {
	return len(s.Years) == len(s.Values) && len(s.Years) == len(s.Flags) && slices.IsSortedFunc(s.Years, func(a, b int) int { return cmp.Compare(a, b) }) &&
		!slices.ContainsFunc([]byte(s.Flags), func(f byte) bool { return Flag(f).Said() == "" })
}

// Country is one of them, else the world. Its ID is its two letters, for the few with no outline of
// their own a word. Full is the name FAO has for it where another is shown. Harvest and Exports are in
// tonnes, Area in hectares, Yield in kilograms from a hectare.
type Country struct {
	ID, Name, Full, M49           string
	Outline                       bool
	Harvest, Area, Yield, Exports Series
}

// A harvest is large from so many tonnes on; its exports are few under this share of it (FR-026).
const (
	large = 10_000
	few   = 1.0 / 100
)

// FewExports says that hardly any of a large harvest of a year was exported by FAO's own figures.
// Nothing says why.
func (c *Country) FewExports(year int) bool {
	crop, grown := c.Harvest.In(year)
	out, sold := c.Exports.In(year)
	return grown && sold && crop.Value > large && out.Value < crop.Value*few
}

// Steps are the least harvest of each step of the map's key, in tonnes (FR-022).
var Steps = []float64{0, 1_000, 10_000, 100_000, 1_000_000}

// Step is that of a harvest, from 0.
func Step(tonnes float64) int {
	for i := len(Steps) - 1; i > 0; i-- {
		if tonnes >= Steps[i] {
			return i
		}
	}
	return 0
}

// Place is where coffee is grown within a country. Past says that its source tells of it only in the
// past. Label stands over words that need one.
type Place struct {
	ID, Country, Name, Province string
	Lon, Lat                    float64
	Past                        bool
	Label                       string
	Words                       cited.Words
}

// At is where it lies.
func (p *Place) At() geography.Place { return geography.Place{Lon: p.Lon, Lat: p.Lat} }

// Protected is a name that only the coffee of a place may bear. Sort is PDO or PGI in the European
// register; Applied says that it is asked for and not registered yet, when Date is that of the asking.
type Protected struct {
	ID, Name, Country, Register, Sort, File, Date, Address string
	Applied                                                bool
}

// List is the countries with their places and names, then the world by FAO's own sum.
type List struct {
	*keyed.List[Country]
	Places *keyed.List[Place]
	Names  *keyed.List[Protected]
	World  Country
}

// New is a list of countries. world holds that of all alone, else nothing is known of it.
func New(all []Country, places []Place, names []Protected, world []Country) *List {
	l := &List{
		List: keyed.New(all, func(c *Country) string { return c.ID }), Places: keyed.New(places, func(p *Place) string { return p.ID }),
		Names: keyed.New(names, func(n *Protected) string { return n.ID }),
	}
	if len(world) > 0 {
		l.World = world[0]
	}
	return l
}

// Of are the places of a country; Bearing the names protected in it.
func (l *List) Of(country string) []*Place {
	return l.Places.Where(func(p *Place) bool { return p.Country == country })
}

func (l *List) Bearing(country string) []*Protected {
	return l.Names.Where(func(n *Protected) bool { return n.Country == country })
}

// First and Last are the years the world's harvest is known from and to; 0 where it is not.
func (l *List) First() int { return at(l.World.Harvest.Years, 0) }
func (l *List) Last() int  { return at(l.World.Harvest.Years, len(l.World.Harvest.Years)-1) }

func at(years []int, i int) int {
	if len(years) == 0 {
		return 0
	}
	return years[i]
}

// Growing are the countries that harvested any in a year.
func (l *List) Growing(year int) []*Country {
	return l.Where(func(c *Country) bool {
		f, known := c.Harvest.In(year)
		return known && f.Value > 0
	})
}

// Missing are those with a harvest the year before and none given for this one: not known, never 0.
func (l *List) Missing(year int) []*Country {
	return l.Where(func(c *Country) bool {
		_, known := c.Harvest.In(year)
		_, before := c.Harvest.In(year - 1)
		return !known && before
	})
}
