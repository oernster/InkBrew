package application_test

import (
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
)

// said are some rows in a line.
// FR-031: a species has its name with its authors, its home in Kew's words, its other names, its areas on
// a map and the varieties that come from it.
func TestASpecies(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSpecies("canephora")
	of := d.TheSpecies()
	same(t, "its facts", rowed(of.Facts), "Authors Pierre ex A.Froehner; Published 1897; Trade name Robusta; Form Tree; Climate Wet tropical; Other names 28")
	same(t, "its home", of.Home, "West Tropical Africa to South Sudan and North Angola")
	same(t, "its photograph", of.Shown, "canephora-358")
	same(t, "the varieties", labels(of.Kin), "Kahawa Sūg, a variety; Timor Hybrid, a cross")
	same(t, "the key", of.Map.Native+"; "+of.Map.Introduced, "native: 18 areas of Kew's; introduced: 21 areas")
	same(t, "a country that it is native to", of.Map.On(image.Pt(1500, 310)).Counts["UG"], Native)
	same(t, "one where it was taken", of.Map.On(image.Pt(1500, 310)).Counts["TH"], Introduced)
	same(t, "every area is on the map or named", len(of.Map.On(image.Pt(1, 1)).Counts)+of.Map.Off.Many(), len(d.Species.One("canephora").Areas))
	same(t, "what is told", of.Told[0].Sentences[0] != "" && of.HasNames && of.HasArticle, true)

	for _, s := range d.Species.All() {
		d.SeeSpecies(s.ID)
		m := d.TheSpecies().Map
		same(t, "a place for "+s.ID, len(m.On(image.Pt(1500, 310)).Counts)+m.Off.Many() > 0, true)
		same(t, "each of its lands has an outline", !slices.Contains(d.withoutOutline(m), true), true)
	}
}

// withoutOutline is, of each country a map counts, whether it lacks an outline.
func (d desk) withoutOutline(m SpeciesMap) (out []bool) {
	for code := range m.On(image.Pt(1, 1)).Counts {
		out = append(out, d.Outlines.Land(code) == nil)
	}
	return out
}

// FR-005, FR-031: areas that are no whole countries are named beside the map, as many as there is room
// for; one that a source doubts or has lost is never filled; what is not known is said to be so.
func TestWhereASpeciesIsOffTheMap(t *testing.T) {
	t.Parallel()
	d := growing([]species.Species{
		{ID: "a", Name: "Coffea a", Areas: []species.Area{
			{Name: "Uganda"}, {Name: "Uganda", Country: "UG", Introduced: true}, {Name: "Kenya", Doubtful: true}, {Name: "Isle"}, {Name: "Islet"}, {Name: "Reef", Introduced: true}, {Name: "Ghana", Extinct: true},
		}},
		{ID: "b", Name: "Coffea b", Areas: []species.Area{{Name: "Fiji"}, {Name: "Mexico"}, {Name: "Atoll"}}},
	}, nil)
	d.SeeSpecies("a")
	m := d.TheSpecies().Map
	off := m.Off
	same(t, "native is not hidden by introduced", m.On(image.Pt(1, 1)).Counts["UG"], Native)
	same(t, "one that is in doubt is not on the map", m.On(image.Pt(1, 1)).Counts["KE"], 0)
	same(t, "how many are off it", off.Many(), 5)
	same(t, "all of them", off.Says(5), "native: Isle, Islet; introduced: Reef; doubtful: Kenya; no longer there: Ghana.")
	same(t, "two of them", off.Says(2), "native: Isle, Islet; 3 more.")
	same(t, "none of them", off.Says(0), "5 more.")
	same(t, "what is not known", rowed(d.TheSpecies().Facts), "Authors not known; Published not known; Form not known; Climate not known")
	same(t, "the arrows", !d.TheSpecies().Before && d.TheSpecies().After, true)
	same(t, "no kin without a trade name", len(d.TheSpecies().Kin), 0)
	d.SeePlant(OtherNames)
	names := d.TheOtherNames()
	same(t, "how many areas", names.Places, "Where Kew has it: 7 areas")
	same(t, "kind by kind", names.Areas[1].Label+": "+names.Areas[1].Sentences[0], "Introduced: Uganda, Reef.")
	d.SeeSpecies("b")
	of := d.TheSpecies().Map
	same(t, "the whole world where no nearer map has all", of.On(image.Pt(3600, 800)).Frame.Box().West < -179, true)
	same(t, "one area", of.Off.Says(1), "native: Atoll.")
}

// FR-032: a variety has its species or its parents, the varieties that come from it and the ways to those it
// comes from; one of which nothing is known says so.
func TestAVariety(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]struct{ facts, species, kin, see string }{
		"catimor": {"Parents Timor × Caturra", "", "", "Caturra; Timor Hybrid"},
		"typica":  {"Species Coffea arabica", "Coffea arabica", "Mundo Novo; Maragogipe; Pache Comum", ""},
		"mocha":   {"Parents not known", "", "", ""},
		"caturra": {"Parents Bourbon", "", "Catuaí; Pache Colis; Catimor; Colombia and Castillo", "Bourbon"},
	} {
		d.SeeSubject(id)
		of := d.OneOfThePlantPage()
		same(t, id+": its species", of.Species.Name, want.species)
		same(t, id+": where it comes from", rowed(of.Facts[:1]), want.facts)
		same(t, id+": what comes from it", labels(of.Kin), want.kin)
		same(t, id+": what it leads to", labels(of.See), want.see)
	}
	d.SeeSubject("bourbon")
	of := d.OneOfThePlantPage()
	same(t, "its species", of.Species.Name, "Coffea arabica")
	same(t, "its children", len(of.Kin) > 0 && ofSort(d.Desk, of.Kin, subjects.Variety), true)
	same(t, "a moment is said once", len(of.Story), 0)
	same(t, "with its date", strings.Contains(labels(of.See), "1715 to 1717: "), true)
	same(t, "a photograph whose fact says what it shows has no caption", of.Caption, "")
	d.SeeSubject("typica")
	shown := d.OneOfThePlantPage()
	same(t, "Typica shows its cherries", strings.HasPrefix(shown.Caption, "Typica in fruit"), true)
}

// FR-033: where two sources differ both stand, each with its source.
func TestWhereSourcesDiffer(t *testing.T) {
	t.Parallel()
	d := opened()
	differ := func(some []PlantWords) (out []PlantWords) {
		for _, w := range some {
			if w.Must {
				out = append(out, w)
			}
		}
		return out
	}
	d.SeeSpecies("arabica")
	arabica := d.TheSpecies()
	home := differ(arabica.Told)
	same(t, "the home of Arabica from Kew", arabica.Home != "" && strings.HasSuffix(arabica.HomeLabel, "Kew"), true)
	same(t, "and from an article", len(home) == 1 && home[0].From == "From the article Coffea arabica, Wikipedia." && home[0].Label != "", true)
	d.SeeSubject("peaberry")
	share := differ(d.OneOfThePlantPage().Told)
	same(t, "the share of peaberries", len(share) == 2 && share[0].From != "" && share[1].From != "" && share[0].From != share[1].From && share[0].Label != "" && share[1].Label == "", true)
}

// FR-034: the cherry has its layers by number, each of which opens what is told of it; a layer without
// a photograph is drawn.
func TestTheCherryCutThrough(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePlant(TheCherry)
	of := d.TheCherryPage()
	same(t, "its kind", d.Head().Kind, "Schematic")
	same(t, "its layers", len(of.Layers), 6)
	same(t, "the other parts", labels(of.Others), "The flower; The cherry; The peaberry; The leaf")
	same(t, "its photograph", of.Shown, "bean-303")
	same(t, "with what it shows and words", of.Caption != "" && of.Under != "" && of.Beside != "", true)
	for i, name := range []string{"skin", "skin", "mucilage", "parchment", "silverskin", "bean"} {
		d.SeePlant(TheCherry)
		d.SeeLayer(i)
		same(t, "a layer", d.Page().Plant, PlantAt{View: OneOfThePlant, Told: name, Layer: i})
		part := d.OneOfThePlantPage()
		same(t, "its number", part.Layer, i+1)
		same(t, "drawn where there is no photograph", d.Head().Kind == "Schematic", part.Shown == "")
		same(t, "something is told", len(part.Told) > 0, true)
	}
	d.SeeSubject("skin")
	same(t, "both layers of the skin", rowed(d.OneOfThePlantPage().Facts), "Layer 1 of 6 Skin, exocarp; Layer 2 of 6 Pulp, mesocarp")
	bare := growing(nil, []subjects.Subject{{ID: "skin", Sort: subjects.Part, Title: "Skin"}})
	bare.SeePlant(TheCherry)
	none := bare.TheCherryPage()
	same(t, "nothing where nothing is held", none.Shown+none.Under+none.Beside+none.Caption, "")
	same(t, "its credit", bare.Head().Credit, "Drawing: InkBrew.")
}

// FR-009, FR-021: what a record leads to stands as it is named; what is not there is left out.
func TestWhereASubjectLeads(t *testing.T) {
	t.Parallel()
	paper := cited.Words{Sentences: []string{"One."}, From: cited.Source{Name: "A Writer and others, On coffee, Journal 2020", Licence: "CC BY 4.0"}}
	other := cited.Words{Sentences: []string{"Two."}, From: cited.Source{Name: "A Writer and others, On coffee", Licence: "CC BY 4.0"}}
	d := growing(nil, []subjects.Subject{
		{ID: "a", Sort: subjects.Pest, Title: "A", Moments: []string{"goats", "none"}, See: []told.Ref{"subject/b", "subject/none"}, Words: []cited.Words{paper, other}, Also: []told.Aside{{Label: "Also", Words: paper}}},
		{ID: "b", Sort: subjects.Pest, Title: "B"},
	})
	d.SeeSubject("a")
	of := d.OneOfThePlantPage()
	same(t, "one way on", labels(of.See), "B")
	same(t, "what stands under a label", of.Told[1].Label, "Also")
	same(t, "its credit", d.Head().Credit, "Words: Journal 2020, A Writer and others, CC BY 4.0.")
}
