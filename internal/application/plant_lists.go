package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/subjects"
)

// PlantLink is a way on from a page: what it says and the page it leads to.
type PlantLink struct {
	Name string
	To   told.Ref
}

// PlantWay is a way to one of the pages about the plant that is of no one thing.
type PlantWay struct {
	Name string
	View PlantView
}

// What those pages are called where something leads to them.
const (
	speciesName   = "Species"
	varietiesName = "Varieties"
	partsName     = "Parts of the plant"
	growingName   = "How it is grown"
	pestsName     = "Pests and diseases"
	flowerToSeed  = "From flower to seed"
)

// PlantGroup is one of the five the subject opens on, with how many it has and the ID of a photograph,
// empty where none is held (FR-030).
type PlantGroup struct {
	PlantWay
	Count, Shown string
}

// PlantPage is the page the subject opens on: the groups, then the genus with the first sentences told
// of it.
type PlantPage struct {
	Groups []PlantGroup
	Genus  PlantLink // empty where nothing is told of one
	Told   []string
}

// faces are the photographs that stand for a thing where it has several; for the rest it is the first
// that is held.
var faces = map[string]string{"canephora": "canephora-358"}

// face is the ID of the photograph of a thing; empty where none is held.
func (d *Desk) face(id string, some []string) string {
	held := d.Gallery.Held(some)
	for _, p := range held {
		if p.ID == faces[id] {
			return p.ID
		}
	}
	if len(held) == 0 {
		return ""
	}
	return held[0].ID
}

// ThePlantPage is that page.
func (d *Desk) ThePlantPage() (of PlantPage) {
	group := func(name string, v PlantView, count, shown string) {
		of.Groups = append(of.Groups, PlantGroup{PlantWay{name, v}, count, shown})
	}
	sort := func(name string, v PlantView, of subjects.Sort, count, first string) {
		all := d.Subjects.Of(of)
		group(name, v, fmt.Sprintf(count, len(all)), d.faceAmong(len(all), first, func(i int) (string, []string) { return all[i].ID, all[i].Photographs }))
	}
	group(speciesName, AllSpecies, fmt.Sprintf("%d that Kew accepts", len(d.Species.All())), d.faceAmong(len(d.Species.All()), "canephora", func(i int) (string, []string) {
		s := d.Species.All()[i]
		return s.ID, s.Photographs
	}))
	sort(varietiesName, AllVarieties, subjects.Variety, "%d named kinds and crosses", "bourbon")
	sort(partsName, TheCherry, subjects.Part, "%d, from flower to seed", "flower")
	sort(growingName, AllGrowing, subjects.Growing, "%d subjects", "shade")
	sort(pestsName, AllPests, subjects.Pest, "%d of them", "rust")
	if all := d.Subjects.Of(subjects.Plant); len(all) > 0 {
		of.Genus = PlantLink{all[0].Title, plantRef(all[0])}
		of.Told = sentencesOf(all[0].Words)
	}
	return of
}

// faceAmong is the photograph of the first of n things, else that of the first with any; at tells the ID and
// the photographs of one.
func (d *Desk) faceAmong(n int, first string, at func(i int) (id string, photographs []string)) (shown string) {
	for i := range n {
		id, some := at(i)
		if f := d.face(id, some); f != "" && (shown == "" || id == first) {
			shown = f
		}
	}
	return shown
}

// SpeciesRow is a line of the list of species. Trade is what its beans are sold as; HasWords says that
// a source has more of it than Kew.
type SpeciesRow struct {
	PlantLink
	Trade, Home string
	HasWords    bool
}

// SpeciesList is all of them by name (FR-031). Chosen is the place of the one last looked at.
type SpeciesList struct {
	Title, Foot string
	Rows        []SpeciesRow
	Chosen      int
}

// hybrid is the sign in the name of a species that is a natural hybrid.
const hybrid = "×"

// AllTheSpecies is that list.
func (d *Desk) AllTheSpecies() SpeciesList {
	all := d.Species.All()
	of := SpeciesList{Chosen: max(0, d.Species.Place(d.page.Plant.Species))}
	crosses, more := 0, 0
	for _, s := range all {
		row := SpeciesRow{PlantLink: PlantLink{s.Name, "species/" + told.Ref(s.ID)}, Trade: s.Trade, Home: s.Home, HasWords: len(s.Words) > 0}
		if strings.Contains(s.Name, hybrid) {
			crosses++
		}
		if row.HasWords {
			more++
		}
		of.Rows = append(of.Rows, row)
	}
	of.Title = fmt.Sprintf("Kew accepts %d species", len(all))
	switch crosses {
	case 0:
	case 1:
		of.Title += ", one of them a natural hybrid"
	default:
		of.Title += fmt.Sprintf(", %d of them natural hybrids", crosses)
	}
	of.Foot = fmt.Sprintf("%d species have words besides Kew's facts; a black label holds the trade name", more)
	return of
}

// PlantCard is a thing in a list with a line under its name; Shown is the ID of its photograph.
type PlantCard struct {
	PlantLink
	Under, Shown string
}

// PlantList is a page of things of one sort: Cards are those that stand with a photograph, Rows the
// rest by name under Bar.
type PlantList struct {
	Cards []PlantCard
	Bar   string
	Rows  []PlantCard
	Ways  []PlantWay
}

// Ways on from the page of a list and from the cherry cut through.
var (
	toTheCherry   = PlantWay{flowerToSeed, TheCherry}
	toTheSpecies  = PlantWay{speciesName, AllSpecies}
	toVarieties   = PlantWay{varietiesName, AllVarieties}
	toHowItGrows  = PlantWay{growingName, AllGrowing}
	toThePests    = PlantWay{pestsName, AllPests}
	listsOfThings = map[PlantView]struct {
		sort subjects.Sort
		bar  string
		most int // with a photograph
		ways []PlantWay
	}{
		AllVarieties: {subjects.Variety, "%d more, by name; × stands between two parents", 5, []PlantWay{toTheCherry, toTheSpecies, toThePests}},
		AllGrowing:   {subjects.Growing, "%d more, by name", 2, []PlantWay{toTheCherry, toVarieties, toThePests}},
		AllPests:     {subjects.Pest, "%d more, by name", 5, []PlantWay{toTheCherry, toVarieties, toHowItGrows}},
	}
)

// pictured are the varieties that stand with their photographs before any other, in this order: those
// that show the plant.
var pictured = []string{"typica", "bourbon", "caturra", "s795", "mocha"}

// TheListOfThePlant is the page of the varieties, of how the plant is grown or of its pests; empty on
// any other page.
func (d *Desk) TheListOfThePlant() PlantList {
	as, ok := listsOfThings[d.page.Plant.View]
	if !ok {
		return PlantList{}
	}
	of := PlantList{Ways: as.ways}
	all := d.Subjects.Of(as.sort)
	card := func(s *subjects.Subject) PlantCard {
		c := PlantCard{PlantLink: PlantLink{s.Title, plantRef(s)}, Shown: d.face(s.ID, s.Photographs)}
		if s.Sort == subjects.Variety {
			c.Under = cmp.Or(s.Parents, "parents "+NotKnown)
		}
		return c
	}
	place := func(s *subjects.Subject) int {
		return (slices.Index(pictured, s.ID) + 1 + len(pictured)) % (len(pictured) + 1)
	}
	all = slices.Clone(all)
	slices.SortStableFunc(all, func(a, b *subjects.Subject) int { return cmp.Compare(place(a), place(b)) })
	for _, s := range all {
		if c := card(s); c.Shown != "" && len(of.Cards) < as.most {
			of.Cards = append(of.Cards, c)
		} else {
			of.Rows = append(of.Rows, c)
		}
	}
	slices.SortStableFunc(of.Rows, func(a, b PlantCard) int { return cmp.Compare(letters.Fold(a.Name), letters.Fold(b.Name)) })
	if len(of.Rows) > 0 {
		of.Bar = fmt.Sprintf(as.bar, len(of.Rows))
	}
	return of
}
