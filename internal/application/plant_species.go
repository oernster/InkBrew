package application

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
)

// The places of a species on its map: each is a country that counts as one of these.
const (
	Native = iota + 1
	Introduced
)

// SpeciesPage is that of one (FR-031). Shown is the ID of its photograph, empty for none; HomeLabel stands
// over Home, where it is from in Kew's words.
type SpeciesPage struct {
	Shown           string
	Facts           []atlas.Row
	HomeLabel, Home string
	Told            []PlantWords
	Kin             []PlantLink
	Map             SpeciesMap
	// HasNames says that Kew has it under other names too, HasArticle that there is one to read.
	HasNames, HasArticle bool
	Before, After        bool
}

// SpeciesMap is where Kew says that a species grows: the countries that are filled, how many of its
// areas are of each kind and those that are no whole country.
type SpeciesMap struct {
	of                 atlas.MapChart
	extent             geography.Extent
	Native, Introduced string // what the key says of each; empty where there is none
	Off                OffTheMap
}

// On is the map as it lies on room.
func (m SpeciesMap) On(room image.Point) atlas.MapChart {
	m.of.Frame = m.extent.On(m.extent.Whole(), room.X, room.Y)
	return m.of
}

// OffTheMap are the areas that a map of whole countries cannot fill, kind by kind.
type OffTheMap []kindOfArea

type kindOfArea struct {
	name  string
	areas []string
}

// OffHeading stands over them.
const OffHeading = "No whole countries, so not on the map:"

// Many is how many there are.
func (o OffTheMap) Many() (n int) {
	for _, k := range o {
		n += len(k.areas)
	}
	return n
}

// Says names the first n of them, then how many more there are.
func (o OffTheMap) Says(n int) string {
	var out []string
	more := o.Many() - n
	for _, k := range o {
		if some := k.areas[:min(n, len(k.areas))]; len(some) > 0 {
			out = append(out, k.name+": "+strings.Join(some, ", "))
			n -= len(some)
		}
	}
	if more > 0 {
		out = append(out, fmt.Sprintf("%d more", more))
	}
	return strings.Join(out, "; ") + "."
}

// kindsOfArea are what an area may be of a species, as a page words it; kindOf is its place among them.
var kindsOfArea = []string{"Native", "Introduced", "Doubtful", "No longer there"}

func kindOf(a species.Area) int {
	switch {
	case a.Extinct:
		return 3
	case a.Doubtful:
		return 2
	case a.Introduced:
		return 1
	}
	return 0
}

// The parts of the world the maps show, from the nearest: Africa with Madagascar, the lands coffee
// grows in, then all round.
var extents = []geography.Extent{
	{West: -22, East: 66, South: -36, North: 24, Squeeze: 1},
	{West: -112, East: 180, South: -30, North: 30, Squeeze: 1},
	{West: -180, East: 180, South: -40, North: 40, Squeeze: 1},
}

// mapOf is where a species grows, on the nearest map that has the middle of every country of it.
func (d *Desk) mapOf(s *species.Species) SpeciesMap {
	m := SpeciesMap{of: atlas.MapChart{Outlines: d.Outlines, Counts: map[string]int{}}}
	kinds := make([]kindOfArea, len(kindsOfArea))
	for i, k := range kindsOfArea {
		kinds[i].name = strings.ToLower(k)
	}
	many := [Introduced + 1]int{}
	named := d.landsByName()
	for _, a := range s.Areas {
		at := kindOf(a)
		code := a.Country
		if code == "" {
			code = named[letters.Fold(a.Name)]
		}
		if kind := at + 1; kind <= Introduced {
			many[kind]++
			if d.Outlines.Land(code) != nil {
				if m.of.Counts[code] != Native {
					m.of.Counts[code] = kind
				}
				continue
			}
		}
		kinds[at].areas = append(kinds[at].areas, a.Name)
	}
	for _, k := range kinds {
		if len(k.areas) > 0 {
			m.Off = append(m.Off, k)
		}
	}
	if n := many[Native]; n > 0 {
		m.Native = "native: " + countOf(n, "area", "areas") + " of Kew's"
	}
	if n := many[Introduced]; n > 0 {
		m.Introduced = "introduced: " + countOf(n, "area", "areas")
	}
	m.extent = d.nearest(m.of.Counts)
	return m
}

// landsByName are the codes of the lands of the map by each name their source has for them.
func (d *Desk) landsByName() map[string]string {
	out := map[string]string{}
	for _, l := range d.Outlines.Lands {
		for _, n := range l.Names {
			out[letters.Fold(n)] = l.Code
		}
	}
	return out
}

// nearest is the first of the extents that has the middle of every land counted, else the widest.
func (d *Desk) nearest(counts map[string]int) geography.Extent {
	widest := len(extents) - 1
	for _, e := range extents[:widest] {
		all := true
		for code := range counts {
			all = all && e.Has(d.Outlines.Main(d.Outlines.Land(code)).Middle())
		}
		if all {
			return e
		}
	}
	return extents[widest]
}

// TheSpecies is the page of the species showing.
func (d *Desk) TheSpecies() SpeciesPage {
	s := d.Species.One(d.page.Plant.Species)
	of := SpeciesPage{
		Shown: d.face(s.ID, s.Photographs), HomeLabel: "Native range, from Kew", Home: s.Home, Told: toldWords(s.Words, nil, s.Differ), Map: d.mapOf(s), Kin: d.kinOf(s),
		HasNames: len(s.Others) > 0, HasArticle: d.Article() != "", Before: d.nextSpecies(-1) != "", After: d.nextSpecies(1) != "",
	}
	for _, r := range []atlas.Row{
		atlas.Plain("Authors", s.Authors), atlas.Plain("Published", s.Published), atlas.Plain("Trade name", s.Trade),
		atlas.Plain("Form", text.Capital(s.Form)), atlas.Plain("Climate", text.Capital(s.Climate)),
	} {
		if r.Value == "" && r.Label == "Trade name" { // a species that is not sold has none
			continue
		}
		if r.Value == "" {
			r = atlas.Plain(r.Label, NotKnown)
		}
		of.Facts = append(of.Facts, r)
	}
	if n := len(s.Others); n > 0 {
		names := atlas.Plain("Other names", fmt.Sprint(n))
		names.Note = "in Kew's list"
		of.Facts = append(of.Facts, names)
	}
	return of
}

// kinOf are the varieties that come from a species alone and those it has a part in, as their records
// name it.
func (d *Desk) kinOf(s *species.Species) (out []PlantLink) {
	if s.Trade == "" {
		return nil
	}
	for _, v := range d.Subjects.Of(subjects.Variety) {
		what := "a variety"
		parents := parentsOf(v)
		if len(parents) > 1 {
			what = "a cross"
		}
		for _, p := range parents {
			if p == s.Trade {
				out = append(out, PlantLink{v.Title + ", " + what, plantRef(v)})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b PlantLink) int { return cmp.Compare(letters.Fold(a.Name), letters.Fold(b.Name)) })
	return out
}

// parentsOf are the names a variety's parents go by in its record.
func parentsOf(v *subjects.Subject) (out []string) {
	for _, p := range strings.Split(strings.TrimPrefix(v.Parents, "from "), hybrid) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// OtherNamesPage is every name that Kew has besides for a species, then every area it has it in, kind by
// kind.
type OtherNamesPage struct {
	Title, Places string
	Names         []string
	Areas         []PlantWords
	Before, After bool
}

// TheOtherNames is that of the species showing.
func (d *Desk) TheOtherNames() OtherNamesPage {
	s := d.Species.One(d.page.Plant.Species)
	of := OtherNamesPage{
		Title: fmt.Sprintf("Other names in Kew's list: %d", len(s.Others)), Names: s.Others,
		Places: fmt.Sprintf("Where Kew has it: %s", countOf(len(s.Areas), "area", "areas")), Before: d.nextSpecies(-1) != "", After: d.nextSpecies(1) != "",
	}
	for i, k := range kindsOfArea {
		var some []string
		for _, a := range s.Areas {
			if kindOf(a) == i {
				some = append(some, a.Name)
			}
		}
		if len(some) > 0 {
			of.Areas = append(of.Areas, PlantWords{Label: k, Sentences: []string{strings.Join(some, ", ") + "."}, Must: true})
		}
	}
	return of
}
