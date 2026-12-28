package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/subjects"
)

// What the pages about the plant say of their sources.
const (
	kew         = "Kew, World Checklist of Vascular Plants, CC BY 3.0."
	ownPages    = "Photographs: credited on their own pages."
	ownDrawing  = "Drawing: InkBrew."
	unsourced   = "The data held here name no source for this."
	theOutlines = "Outlines: Natural Earth."
)

// Basis is of the page: one with a drawing of a cherry has a drawing of the app's own.
func (t plantTopic) Basis() string {
	if t.drawsTheCherry() {
		return schematic
	}
	return sourced
}

// plantNames are what the pages are called that are of no one thing.
var plantNames = map[PlantView]string{AllSpecies: speciesName, AllVarieties: varietiesName, TheCherry: theCut, AllGrowing: growingName, AllPests: pestsName}

func (t plantTopic) Heading() string {
	switch at := t.at(); at.View {
	case ThePlant:
		return t.of.String()
	case OneSpecies, OtherNames:
		return t.Species.One(at.Species).Name
	case OneOfThePlant:
		return t.Subjects.One(at.Told).Title
	}
	return plantNames[t.at().View]
}

func (t plantTopic) Called() string {
	if t.at().View == OtherNames {
		return t.Heading() + ": its other names"
	}
	return t.Heading()
}

// Reading is the article about the species, the subject or the cherry showing.
func (t plantTopic) Reading() string {
	switch at := t.at(); at.View {
	case OneSpecies:
		s := t.Species.One(at.Species)
		return credits.Article(s.Name, allWords(s.Words, s.Differ))
	case OneOfThePlant:
		s := t.Subjects.One(at.Told)
		return credits.Article(s.Title, ofSubject(s))
	case TheCherry:
		under, beside := t.cherryWords()
		return credits.Article(theCut, []cited.Words{under, beside})
	}
	return ""
}

func (t plantTopic) Credits() string {
	switch at := t.at(); at.View {
	case ThePlant:
		if all := t.Subjects.Of(subjects.Plant); len(all) > 0 {
			return "Words: " + credits.Line(inShort(ofSubject(all[0]))) + ". Species: Kew, CC BY 3.0. " + ownPages
		}
		return "Species: Kew, CC BY 3.0. " + ownPages
	case AllSpecies:
		return "Names and homes: " + kew
	case OtherNames:
		return "Names and places: " + kew
	case OneSpecies:
		s := t.Species.One(at.Species)
		return plantCredit("Facts: "+kew, allWords(s.Words, s.Differ), t.Gallery.One(t.face(s.ID, s.Photographs))) + " " + theOutlines
	case OneOfThePlant:
		s := t.Subjects.One(at.Told)
		before := ""
		if t.drawsTheCherry() {
			before = ownDrawing
		}
		return plantCredit(before, ofSubject(s), t.Gallery.One(t.face(s.ID, s.Photographs)))
	case TheCherry:
		under, beside := t.cherryWords()
		return plantCredit(ownDrawing, []cited.Words{beside, under}, t.Gallery.One(t.cherryShown()))
	}
	return "Words: " + credits.Wikipedia + "; open papers, CC BY 4.0. " + ownPages
}

// Matter is the species, the subject or the cut cherry showing.
func (t plantTopic) Matter() (atlas.Thing, bool) {
	switch at := t.at(); at.View {
	case OneSpecies:
		return atlas.Thing{Key: "species/" + at.Species, Name: t.Heading(), Sort: "Species"}, true
	case OneOfThePlant:
		return atlas.Thing{Key: "subject/" + at.Told, Name: t.Heading(), Sort: "Plant"}, true
	case TheCherry:
		return atlas.Thing{Key: "page/cherry", Name: theCut, Sort: "Plant"}, true
	}
	return atlas.Thing{}, false
}

// what stands under the name of a thing that was found, by its sort.
var foundAs = map[subjects.Sort]string{
	subjects.Plant: "The genus of coffee", subjects.Variety: "Variety of coffee", subjects.Part: "Part of the plant", subjects.Growing: growingName, subjects.Pest: "Pest or disease of coffee",
}

// Entries are the species, by their trade names and the others Kew has too, the subjects of the plant and
// the cherry cut through.
func (t plantTopic) Entries() (out []atlas.Findable[Page]) {
	add := func(name, under string, also []string, at PlantAt) {
		out = append(out, atlas.Findable[Page]{Name: name, Under: under, Also: also, Page: Page{Subject: Plant, Plant: at}})
	}
	for _, s := range t.Species.All() {
		also := s.Others
		if s.Trade != "" {
			also = append([]string{s.Trade}, also...)
		}
		add(s.Name, "Species of coffee", also, PlantAt{View: OneSpecies, Species: s.ID})
	}
	for _, sort := range ofThePlant {
		for _, s := range t.Subjects.Of(sort) {
			add(s.Title, foundAs[sort], nil, PlantAt{View: OneOfThePlant, Told: s.ID})
		}
	}
	add(theCut, partsName, nil, PlantAt{View: TheCherry})
	return out
}

func (t plantTopic) Behind() (heading string, words []string) {
	var all []cited.Words
	for _, s := range t.Species.All() {
		all = append(all, allWords(s.Words, s.Differ)...)
	}
	for _, sort := range ofThePlant {
		for _, s := range t.Subjects.Of(sort) {
			all = append(all, ofSubject(s)...)
		}
	}
	return t.of.String(), append([]string{
		"The names of the species, their authors, their forms and where each grows are those of the World Checklist of Vascular Plants, version 16, of the Royal Botanic Gardens, Kew, CC BY 3.0." + t.wasRead("It was", "kew"),
		"Kew counts in areas of its own. An area that is a country of the map is filled; the others are named beside it. " + countries.Told,
		"The varieties are those that a source held here tells of. There are more, so the list is not complete. Parents are as those sources name them; where they do not agree, the page says so.",
		"The cherry cut through is a drawing of InkBrew's own. It is not to scale and its hues are not the cherry's.",
		"Each photograph is credited on its own page with its maker and its licence." + t.wasRead("The articles and the papers were", "plant"),
	}, credits.Sources(all)...)
}

// wasRead says on which day one of the sources was read, after other words; nothing where that is not held.
func (d *Desk) wasRead(what, id string) string {
	if on := d.Readings.On(id); on != "" {
		return " " + what + " read on " + on + "."
	}
	return ""
}

// plantRef is a link to a subject of the plant.
func plantRef(s *subjects.Subject) told.Ref { return "subject/" + told.Ref(s.ID) }
