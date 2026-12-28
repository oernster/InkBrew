package application

import (
	"slices"

	"inkbrew/internal/domain/subjects"
)

// PlantView is a page of this subject. What is kept has its number, so a new one goes at the end.
type PlantView int

const (
	ThePlant PlantView = iota
	AllSpecies
	OneSpecies
	OtherNames // those Kew has besides, of one species, with every place it has it in
	AllVarieties
	TheCherry
	OneOfThePlant // a variety, a part, a pest or how it grows
	AllGrowing
	AllPests
	plantViews
)

// PlantAt is where the reader is about the plant. Species is the ID of the one last looked at;
// Told that of the subject of one of ofThePlant. Layer is the one of the cherry that was tapped,
// from 0 on the outside (FR-034).
type PlantAt struct {
	View          PlantView
	Species, Told string
	Layer         int
}

// ofThePlant are the sorts of subject that have a page here.
var ofThePlant = []subjects.Sort{subjects.Plant, subjects.Variety, subjects.Part, subjects.Growing, subjects.Pest}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at PlantAt) with(from PlantAt) PlantAt {
	at.View = from.View
	switch from.View {
	case OneSpecies, OtherNames:
		at.Species = from.Species
	case TheCherry:
		at.Layer = from.Layer
	case OneOfThePlant:
		at.Told = from.Told
	}
	return at
}

// plantTopic is the desk as this subject uses it.
type plantTopic struct{ ofOne }

func (t plantTopic) at() *PlantAt { return &t.page.Plant }

func (t plantTopic) Mend(p *Page) {
	at := &p.Plant
	if t.Species.One(at.Species) == nil {
		at.Species = ""
	}
	at.Told = t.subjectOf(at.Told, ofThePlant)
	if at.Layer < 0 || at.Layer >= len(layers) {
		at.Layer = 0
	}
	if at.View < 0 || at.View >= plantViews || (at.View == OneSpecies || at.View == OtherNames) && at.Species == "" || at.View == OneOfThePlant && at.Told == "" {
		at.View = ThePlant
	}
}

func (t plantTopic) Enter() { t.at().View = ThePlant }

// leads are the pages that lead to the one of a subject, by its sort.
var leads = map[subjects.Sort]PlantView{subjects.Variety: AllVarieties, subjects.Part: TheCherry, subjects.Growing: AllGrowing, subjects.Pest: AllPests}

func (t plantTopic) Lead() {
	at := t.at()
	switch at.View {
	case OneSpecies:
		at.View = AllSpecies
	case OtherNames:
		at.View = OneSpecies
	case OneOfThePlant:
		at.View = leads[t.Subjects.One(at.Told).Sort] // that of the genus is led to by the first page
	default:
		at.View = ThePlant
	}
}

// Step goes among the species or among the subjects of one sort. The cherry cut through stands
// among the parts, before the cherry whole.
func (t plantTopic) Step(n int) {
	switch at := t.at(); at.View {
	case OneSpecies, OtherNames:
		if to := t.nextSpecies(n); to != "" {
			at.Species = to
		}
	case TheCherry, OneOfThePlant:
		switch to := t.nextOfThePlant(n); to {
		case "":
		case cutThrough:
			at.View = TheCherry
		default:
			at.View, at.Told = OneOfThePlant, to
		}
	}
}

// nextSpecies is the ID of the species n places on; empty where the list has ended or for the other
// names of one that has none.
func (d *Desk) nextSpecies(n int) string {
	all := d.Species.All()
	for i := d.Species.Place(d.page.Plant.Species) + n; i >= 0 && i < len(all); i += n {
		if d.page.Plant.View == OneSpecies || len(all[i].Others) > 0 {
			return all[i].ID
		}
	}
	return ""
}

// The cherry cut through among the parts of the plant: its own name there (no subject has it) and
// the part it stands before.
const (
	cutThrough = "/cut"
	theCherry  = "cherry"
)

// nextOfThePlant is that of the subject beside the one showing in its sort.
func (d *Desk) nextOfThePlant(n int) string {
	sort, here := subjects.Part, cutThrough
	if d.page.Plant.View == OneOfThePlant {
		of := d.Subjects.One(d.page.Plant.Told)
		sort, here = of.Sort, of.ID
	}
	var all []string
	for _, v := range d.Subjects.Of(sort) {
		if v.ID == theCherry && sort == subjects.Part {
			all = append(all, cutThrough)
		}
		all = append(all, v.ID)
	}
	if at := slices.Index(all, here) + n; at >= 0 && at < len(all) {
		return all[at]
	}
	return ""
}

// subjectOf is the ID of a subject of one of some sorts; empty where there is no such one.
func (d *Desk) subjectOf(id string, sorts []subjects.Sort) string {
	if s := d.Subjects.One(id); s != nil && slices.Contains(sorts, s.Sort) {
		return id
	}
	return ""
}
