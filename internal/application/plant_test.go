package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/letters"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
)

// growing is a desk with these species, these subjects and one photograph beside what is built in.
func growing(some []species.Species, of []subjects.Subject) *Desk {
	d := opened()
	d.Species, d.Subjects = species.New(some), subjects.New(of)
	d.Gallery = gallery.New([]gallery.Photograph{{ID: "pot", Shows: "A pot"}, {ID: "pan", Shows: "A pan"}})
	return d.Desk
}

// ofSort is whether each of some links leads to a subject of a sort.
func ofSort(d *Desk, some []PlantLink, sort subjects.Sort) bool {
	return !slices.ContainsFunc(some, func(l PlantLink) bool {
		_, id := l.To.Of()
		s := d.Subjects.One(id)
		return s == nil || s.Sort != sort
	})
}

// labels are the names of some links in a line.
func labels(some []PlantLink) string {
	var out []string
	for _, l := range some {
		out = append(out, l.Name)
	}
	return strings.Join(out, "; ")
}

// FR-030: the subject opens on five groups, each with a photograph and as many as the data have; each
// opens a page of its own.
func TestThePlant(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Plant)
	of := d.ThePlantPage()
	want := []struct {
		name, count string
		many        int
		view        PlantView
	}{
		{"Species", "134 that Kew accepts", len(d.Species.All()), AllSpecies}, {"Varieties", "28 named kinds and crosses", len(d.Subjects.Of(subjects.Variety)), AllVarieties},
		{"Parts of the plant", "9, from flower to seed", len(d.Subjects.Of(subjects.Part)), TheCherry}, {"How it is grown", "4 subjects", len(d.Subjects.Of(subjects.Growing)), AllGrowing},
		{"Pests and diseases", "17 of them", len(d.Subjects.Of(subjects.Pest)), AllPests},
	}
	same(t, "how many", len(of.Groups), len(want))
	for i, g := range of.Groups {
		same(t, "its name", g.Name, want[i].name)
		same(t, "its number", g.Count, want[i].count)
		same(t, "as many as there are", strings.HasPrefix(strings.ReplaceAll(g.Count, ",", " "), fmt.Sprint(want[i].many)+" "), true)
		same(t, "where it leads", g.View, want[i].view)
		same(t, "its photograph", d.Gallery.One(g.Shown) != nil, true)
	}
	same(t, "that of the species", of.Groups[0].Shown, "canephora-358")
	same(t, "the genus", of.Genus, PlantLink{Name: "Coffea", To: "subject/coffea"})
	same(t, "what is told of it", of.Told[0], "Coffea species are shrubs or small trees native to tropical and southern Africa and tropical Asia.")

	bare := growing(nil, nil)
	bare.Show(Plant)
	none := bare.ThePlantPage()
	same(t, "no photograph and no genus", none.Groups[0].Shown+none.Groups[1].Shown+none.Genus.Name, "")
	same(t, "its credit", bare.Head().Credit, "Species: Kew, CC BY 3.0. Photographs: credited on their own pages.")
}

// FR-031: the list has every species by name with where it is from, says how many Kew accepts and marks
// those with more words; the one last looked at is chosen.
func TestTheListOfSpecies(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSpecies("canephora")
	d.SeePlant(AllSpecies)
	of := d.AllTheSpecies()
	same(t, "the number", of.Title, "Kew accepts 134 species, one of them a natural hybrid")
	same(t, "the foot", of.Foot, "13 species have words besides Kew's facts; a black label holds the trade name")
	same(t, "every one", len(of.Rows), len(d.Species.All()))
	at := of.Rows[of.Chosen]
	same(t, "the one chosen", at, SpeciesRow{PlantLink: PlantLink{Name: "Coffea canephora", To: "species/canephora"}, Trade: "Robusta", Home: "West Tropical Africa to South Sudan and North Angola", HasWords: true})
	same(t, "by name", slices.IsSortedFunc(of.Rows, func(a, b SpeciesRow) int {
		return strings.Compare(strings.ReplaceAll(letters.Fold(a.Name), "× ", ""), strings.ReplaceAll(letters.Fold(b.Name), "× ", ""))
	}), true)
	for _, r := range of.Rows {
		same(t, "a home for "+r.Name, r.Home != "", true)
	}
	two := growing([]species.Species{{ID: "a", Name: "Coffea × a"}, {ID: "b", Name: "Coffea × b"}}, nil)
	same(t, "two hybrids", two.AllTheSpecies().Title, "Kew accepts 2 species, 2 of them natural hybrids")
	one := growing([]species.Species{{ID: "a", Name: "Coffea a"}}, nil)
	same(t, "none", one.AllTheSpecies().Title, "Kew accepts 1 species")
}

// FR-032: the varieties, the ways it is grown and the pests are each there once: some with a photograph, the
// rest by name whatever the marks on their letters. An unknown parent is said to be not known.
func TestTheListsOfThePlant(t *testing.T) {
	t.Parallel()
	d := opened()
	for v, want := range map[PlantView]struct {
		sort        subjects.Sort
		cards, bar  string
		first, last string
	}{
		AllVarieties: {subjects.Variety, "Typica; Bourbon; Caturra; S795; Mocha", "23 more, by name; × stands between two parents", "Catimor", "Timor Hybrid"},
		AllGrowing:   {subjects.Growing, "Flowering, ripening and picking; Shade", "2 more, by name", "Climate and height", "Who picks it"},
		AllPests:     {subjects.Pest, "Coffee leaf rust; Cercospora leaf spot; American leaf spot; Coffee berry borer; Coffee leaf miner", "12 more, by name", "African white stem borer", "Root-knot nematodes"},
	} {
		d.SeePlant(v)
		of := d.TheListOfThePlant()
		var cards, rows []PlantLink
		for _, c := range of.Cards {
			cards = append(cards, c.PlantLink)
			same(t, "a photograph of "+c.Name, d.Gallery.One(c.Shown) != nil, true)
		}
		for _, r := range of.Rows {
			rows = append(rows, r.PlantLink)
			same(t, "what stands under "+r.Name, r.Under != "", want.sort == subjects.Variety)
		}
		same(t, "each once", len(cards)+len(rows), len(d.Subjects.Of(want.sort)))
		same(t, "of its sort", ofSort(d.Desk, append(cards, rows...), want.sort), true)
		same(t, "the bar", of.Bar, want.bar)
		same(t, "those shown", labels(cards), want.cards)
		same(t, "the first and the last by name", rows[0].Name+"; "+rows[len(rows)-1].Name, want.first+"; "+want.last)
		same(t, "by name", slices.IsSortedFunc(rows, func(a, b PlantLink) int { return strings.Compare(letters.Fold(a.Name), letters.Fold(b.Name)) }), true)
		same(t, "ways on", len(of.Ways), 3)
		for _, w := range of.Ways {
			same(t, "none to itself", w.View != v && w.Name != "", true)
		}
	}
	d.SeePlant(AllVarieties)
	for _, r := range append(d.TheListOfThePlant().Rows, d.TheListOfThePlant().Cards...) {
		if r.Name == "Mocha" || r.Name == "Ruiru 11" {
			same(t, r.Name, r.Under, "parents not known")
		}
	}
	d.SeePlant(ThePlant)
	same(t, "no list on another page", len(d.TheListOfThePlant().Cards), 0)
	few := growing(nil, []subjects.Subject{{ID: "a", Sort: subjects.Pest, Title: "A", Photographs: []string{"pot"}}})
	few.SeePlant(AllPests)
	same(t, "no bar over nothing", few.TheListOfThePlant().Bar, "")
}

// FR-021, FR-030: each page leads back to its list, the arrows stop at the ends of the list and leave out
// what has no such page.
func TestTheWaysThroughThePlant(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, list := range map[string]PlantView{"typica": AllVarieties, "rust": AllPests, "shade": AllGrowing, "bean": TheCherry, "coffea": ThePlant} {
		d.SeeSubject(id)
		d.First()
		same(t, "the list of "+id, d.Page().Plant.View, list)
	}
	d.SeePlant(AllPests)
	d.First()
	same(t, "from a list", d.Page().Plant.View, ThePlant)
	d.SeeSpecies("canephora")
	d.SeePlant(OtherNames)
	d.First()
	same(t, "from the other names", d.Page().Plant.View, OneSpecies)
	d.First()
	same(t, "from the species", d.Page().Plant.View, AllSpecies)

	d.SeeSpecies("canephora")
	d.Move(1)
	same(t, "the next species", d.Page().Plant.Species, "carrissoi")
	d.SeeSpecies(d.Species.All()[0].ID)
	before := d.Page()
	d.Move(-1)
	same(t, "none before the first", d.Page(), before)
	same(t, "its arrows", !d.TheSpecies().Before && d.TheSpecies().After, true)
	d.SeeSpecies("canephora")
	d.SeePlant(OtherNames)
	for range len(d.Species.All()) {
		d.Move(1)
		same(t, "a species with other names", len(d.TheOtherNames().Names) > 0, true)
	}
	same(t, "the last with any", d.TheOtherNames().After, false)

	d.SeeSubject("flower")
	d.Move(-1)
	same(t, "none before the flower", d.Page().Plant.Told, "flower")
	var seen []string
	for range len(d.Subjects.Of(subjects.Part)) + 1 {
		at := d.Page().Plant
		if at.View == TheCherry {
			at.Told = "the cut"
			same(t, "the arrows of the cherry", d.TheCherryPage().Before && d.TheCherryPage().After, true)
		}
		seen = append(seen, at.Told)
		d.Move(1)
	}
	same(t, "from flower to seed", strings.Join(seen, " "), "flower the cut cherry skin mucilage parchment silverskin bean peaberry leaf")
	same(t, "the last arrow", d.OneOfThePlantPage().After, false)
}

// FR-014, FR-031: a species is found by its trade name and by another that Kew has; so is every subject
// of the plant and the cut cherry, each with its page.
func TestThePlantIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, want := range map[string]PlantAt{
		"robusta": {View: OneSpecies, Species: "canephora"}, "excelsa": {View: OneSpecies, Species: "dewevrei"}, "catuai": {View: OneOfThePlant, Told: "catuai"}, "coffee leaf rust": {View: OneOfThePlant, Told: "rust"},
		"a cherry cut": {View: TheCherry},
	} {
		found := false
		for _, r := range d.Find(typed).Rows {
			d.Look(r.At)
			at := d.Page().Plant
			found = found || at.View == want.View && (at.Species == want.Species || want.Species == "") && (at.Told == want.Told || want.Told == "")
		}
		same(t, typed, found, true)
	}
}

// FR-002 to FR-004, FR-016: every page has its title, a word for its kind, a credit and (about one thing)
// notes of its own; the sources of every word are named.
func TestWhatStandsRoundThePlant(t *testing.T) {
	t.Parallel()
	d := opened()
	seen := map[string]bool{}
	for _, v := range d.Species.All() {
		d.SeeSpecies(v.ID)
		h := d.Head()
		same(t, "its title", h.Title, v.Name)
		same(t, "its credit names Kew", strings.HasPrefix(h.Credit, "Facts: Kew, World Checklist of Vascular Plants, CC BY 3.0."), true)
		same(t, "its notes", h.Notes != "" && !seen[h.Title], true)
		same(t, "an article where it says so", d.Article() != "", d.TheSpecies().HasArticle)
		seen[h.Title] = true
	}
	for _, s := range d.Subjects.All() {
		if !slices.Contains([]subjects.Sort{subjects.Plant, subjects.Variety, subjects.Part, subjects.Growing, subjects.Pest}, s.Sort) {
			continue
		}
		d.SeeSubject(s.ID)
		h := d.Head()
		same(t, "its title", h.Title, s.Title)
		same(t, "its credit is said", h.Credit != "", true)
		same(t, "its notes", h.Notes != "", true)
		same(t, "an article where it says so", d.Article() != "", d.OneOfThePlantPage().HasArticle)
		if p := d.Gallery.One(d.OneOfThePlantPage().Shown); p != nil {
			same(t, "the maker of its photograph", strings.Contains(h.Credit, p.Picture.Maker+", "+p.Picture.Licence), true)
		}
	}
	for v, title := range map[PlantView]string{AllSpecies: "Species", AllVarieties: "Varieties", AllGrowing: "How it is grown", AllPests: "Pests and diseases"} {
		d.SeePlant(v)
		same(t, "the title of a list", d.Head().Title, title)
		same(t, "its credit", d.Head().Credit != "", true)
		same(t, "no notes on it", d.Head().Notes, "")
		same(t, "no article", d.Article(), "")
	}
	d.SeeSubject("mucilage")
	same(t, "a part that is drawn", d.Head().Kind == "Schematic" && strings.HasPrefix(d.Head().Credit, "Drawing: InkBrew. Words: "), true)
	d.SeeSpecies("canephora")
	d.SeePlant(OtherNames)
	same(t, "the credit of its other names", d.Head().Credit, "Names and places: Kew, World Checklist of Vascular Plants, CC BY 3.0.")
	same(t, "a bookmark of the other names", d.Keep() != "" && d.kept.State.Bookmarks[0].Plant.View == OtherNames, true)
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Coffea canephora: its other names")

	d.Show(Plant)
	var all []string
	for _, p := range d.Figures().Body {
		all = append(all, p.Text)
	}
	said := strings.Join(all, " ")
	for _, s := range d.Subjects.Of(subjects.Pest) {
		for _, w := range s.Words {
			same(t, "the source "+w.From.Name, strings.Contains(said, strings.TrimSuffix(strings.TrimPrefix(w.From.Name, cited.FromWiki), ".")), true)
		}
	}
	same(t, "the version of Kew's list with the day", strings.Contains(said, "version 16, of the Royal Botanic Gardens, Kew, CC BY 3.0. It was read on "+d.Readings.On("kew")+"."), true)
	same(t, "the day of the rest", strings.Contains(said, "The articles and the papers were read on "+d.Readings.On("plant")+"."), true)
}
