// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/infrastructure/packed"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/paint"
	"inkbrew/internal/ui/shot"
	"inkbrew/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

var pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}

// afresh is p with every photograph still to be read.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures) }

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), shot.Sample(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	science := func(p *paint.Painter) atlas.Drawn {
		return p.Science(d.Head(), d.TheScience(), -1, d.Article() != "", "")
	}
	laboratory := func(p *paint.Painter) atlas.Drawn { return p.Laboratory(d.Head(), d.TheLaboratory()) }
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"front, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
		{"world", func() { d.Show(application.World) }, func(p *paint.Painter) atlas.Drawn {
			return p.World(d.Head(), d.TheWorld(p.MapRoom(application.HarvestMap)))
		}},
		{"countries", d.SeeCountries, func(p *paint.Painter) atlas.Drawn { return p.Countries(d.Head(), d.TheCountries(), 0) }},
		{"country", func() { d.SeeCountry("ID") }, func(p *paint.Painter) atlas.Drawn {
			return p.Country(d.Head(), d.TheCountry(p.MapRoom(application.OneCountry)), 0, d.Article() != "", "")
		}},
		{"country-figures", d.SeeFigures, func(p *paint.Painter) atlas.Drawn {
			return p.Figures(d.Head(), d.TheFigures(), d.Article() != "", "")
		}},
		{"country-fit", func() { d.SeeFit("CF") }, func(p *paint.Painter) atlas.Drawn { return p.Fit(d.Head(), d.TheFit()) }},
		{"plant", func() { d.Show(application.Plant) }, func(p *paint.Painter) atlas.Drawn { return p.Plant(d.Head(), d.ThePlantPage()) }},
		{"species", func() { d.SeeSpecies("arabica") }, func(p *paint.Painter) atlas.Drawn { return p.PlantOne(d.Head(), d.TheSpecies(), "") }},
		{"other names", func() { d.SeeSpecies("arabica"); d.SeePlant(application.OtherNames) }, func(p *paint.Painter) atlas.Drawn { return p.PlantNames(d.Head(), d.TheOtherNames()) }},
		{"list of species", func() { d.SeePlant(application.AllSpecies) }, func(p *paint.Painter) atlas.Drawn { return p.PlantSpecies(d.Head(), d.AllTheSpecies(), 0) }},
		{"varieties", func() { d.SeePlant(application.AllVarieties) }, func(p *paint.Painter) atlas.Drawn { return p.PlantThings(d.Head(), d.TheListOfThePlant()) }},
		{"pests", func() { d.SeePlant(application.AllPests) }, func(p *paint.Painter) atlas.Drawn { return p.PlantThings(d.Head(), d.TheListOfThePlant()) }},
		{"cherry", func() { d.SeePlant(application.TheCherry) }, func(p *paint.Painter) atlas.Drawn { return p.PlantCherry(d.Head(), d.TheCherryPage(), "") }},
		{"variety", func() { d.SeeSubject("bourbon") }, func(p *paint.Painter) atlas.Drawn { return p.PlantTold(d.Head(), d.OneOfThePlantPage(), "") }},
		{"pest", func() { d.SeeSubject("rust") }, func(p *paint.Painter) atlas.Drawn { return p.PlantTold(d.Head(), d.OneOfThePlantPage(), "") }},
		{"bean", func() { d.Show(application.Bean) }, func(p *paint.Painter) atlas.Drawn { return p.Bean(d.Head(), d.TheBeanPage()) }},
		{"step", func() { d.SeeSubject("washed") }, func(p *paint.Painter) atlas.Drawn { return p.Step(d.Head(), d.TheStep(), "") }},
		{"degree", func() { d.SeeDegree("full-city") }, func(p *paint.Painter) atlas.Drawn { return p.Degree(d.Head(), d.TheDegree(), "") }},
		{"degree, the first time", func() { d.SeeDegree("full-city") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Degree(d.Head(), d.TheDegree(), "") }},
		{"step, the first time", func() { d.SeeSubject("washed") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Step(d.Head(), d.TheStep(), "") }},
		{"roasts", func() { d.SeeBean(application.MeasuredRoasts) }, func(p *paint.Painter) atlas.Drawn { return p.Roasts(d.Head(), d.TheRoasts()) }},
		{"grinding", func() { d.Show(application.Grinding) }, func(p *paint.Painter) atlas.Drawn { return p.Grinding(d.Head(), d.TheGrinding()) }},
		{"grinder", func() { d.SeeThing("burrgrinder") }, func(p *paint.Painter) atlas.Drawn { return p.Grinder(d.Head(), d.TheGrinder(), "") }},
		{"grinder, the first time", func() { d.SeeThing("burrgrinder") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Grinder(d.Head(), d.TheGrinder(), "") }},
		{"grinding, the first time", func() { d.Show(application.Grinding) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Grinding(d.Head(), d.TheGrinding()) }},
		{"measured grinds", d.SeeGrinds, func(p *paint.Painter) atlas.Drawn { return p.Grinds(d.Head(), d.TheGrinds()) }},
		{"mechanism", func() { d.SeeMechanism("moka"); d.Move(1) }, func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), "") }},
		{"mechanism, a jug", func() { d.SeeMechanism("cafetiere"); d.Move(1) }, func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), "") }},
		{"mechanism, a machine", func() { d.SeeMechanism("dripmachine"); d.Move(1) }, func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), "") }},
		{"brewing", func() { d.Show(application.Brewing) }, func(p *paint.Painter) atlas.Drawn { return p.Brewing(d.Head(), d.TheBrewing()) }},
		{"brewers", func() { d.SeeGroup("brewing-poured-through") }, func(p *paint.Painter) atlas.Drawn { return p.Brewers(d.Head(), d.TheBrewers()) }},
		{"brewers, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Brewers(d.Head(), d.TheBrewers()) }},
		{"brewer", func() { d.SeeThing("moka") }, func(p *paint.Painter) atlas.Drawn { return p.Brewer(d.Head(), d.TheBrewer(), "") }},
		{"brewer, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Brewer(d.Head(), d.TheBrewer(), "") }},
		{"instant", func() { d.SeeThing("instant") }, func(p *paint.Painter) atlas.Drawn { return p.Brewer(d.Head(), d.TheBrewer(), "") }},
		{"recipes", func() { d.SeeRecipesOf("") }, func(p *paint.Painter) atlas.Drawn { return p.Recipes(d.Head(), d.TheRecipes(), 0) }},
		{"choose a brewer", func() { d.ChooseBrewer() }, func(p *paint.Painter) atlas.Drawn { return p.ChooseABrewer(d.Head(), d.TheChoice()) }},
		{"recipe", func() { d.SeeRecipe("aeropress-15-225") }, func(p *paint.Painter) atlas.Drawn { return p.Recipe(d.Head(), d.TheRecipe()) }},
		{"drinks", func() { d.Show(application.Hot) }, func(p *paint.Painter) atlas.Drawn { return p.Drinks(d.Head(), d.TheDrinks()) }},
		{"hot, a list", func() { d.Show(application.Hot); d.SeeDrinksOf(1) }, func(p *paint.Painter) atlas.Drawn { return p.DrinksOfAKind(d.Head(), d.TheDrinksOfAKind(), 0) }},
		{"a drink", func() { d.SeeThing("cappuccino") }, func(p *paint.Painter) atlas.Drawn { return p.Drink(d.Head(), d.TheDrink(), true, "Read about it") }},
		{"cold", func() { d.Show(application.Cold) }, func(p *paint.Painter) atlas.Drawn { return p.Drinks(d.Head(), d.TheDrinks()) }},
		{"cold, a list", func() { d.Show(application.Cold); d.SeeDrinksOf(1) }, func(p *paint.Painter) atlas.Drawn { return p.DrinksOfAKind(d.Head(), d.TheDrinksOfAKind(), 0) }},
		{"a cold drink", func() { d.SeeThing("nitrobrew") }, func(p *paint.Painter) atlas.Drawn { return p.Drink(d.Head(), d.TheDrink(), true, "Read about it") }},
		{"caffeine", func() { d.Show(application.Caffeine) }, func(p *paint.Painter) atlas.Drawn { return p.Caffeine(d.Head(), d.TheCaffeinePage(), "Read about it") }},
		{"a subject of caffeine", func() { d.SeeOfCaffeine() }, func(p *paint.Painter) atlas.Drawn {
			return p.CaffeineTold(d.Head(), d.TheToldOfCaffeine(), true, "Read about it")
		}},
		{"studies", func() { d.SeeStudies(false) }, func(p *paint.Painter) atlas.Drawn { return p.Studies(d.Head(), d.TheStudies(), 0) }},
		{"a study", func() { d.SeeStudy("fuller2017") }, func(p *paint.Painter) atlas.Drawn { return p.Study(d.Head(), d.TheStudy()) }},
		{"a study of many", func() { d.SeeStudy("capsules2018") }, func(p *paint.Painter) atlas.Drawn { return p.Study(d.Head(), d.TheStudy()) }},
		{"a value", func() { d.SeeValue("fuller2017-009") }, func(p *paint.Painter) atlas.Drawn { return p.Value(d.Head(), d.TheValue()) }},
		{"espresso", func() { d.SeeCaffeine(application.ThroughEspresso) }, func(p *paint.Painter) atlas.Drawn { return p.Espresso(d.Head(), d.TheEspresso()) }},
		{"what is missing", func() { d.SeeCaffeine(application.WhatIsMissing) }, func(p *paint.Painter) atlas.Drawn { return p.Gaps(d.Head(), d.TheGaps()) }},
		{"decaf", func() { d.SeeCaffeine(application.TakingItOut) }, func(p *paint.Painter) atlas.Drawn { return p.Decaf(d.Head(), d.TheDecaf()) }},
		{"process of decaf", func() { d.SeeSubject("decaf-water") }, func(p *paint.Painter) atlas.Drawn { return p.DecafTold(d.Head(), d.OneWayOutPage(), "") }},
		{"science", func() { d.Show(application.Science) }, science},
		{"principle, extraction", func() { d.SeeSubject("extraction") }, science},
		{"principle, darcy", func() { d.SeeSubject("darcy") }, science},
		{"belief", func() { d.SeeSubject("belief-dark") }, science},
		{"laboratory", func() { d.Show(application.Laboratory) }, laboratory},
		{"ratio", func() { d.SeeExperiment(application.TheRatio) }, laboratory},
		{"yield", func() { d.SeeExperiment(application.TheExtraction) }, laboratory},
		{"amount", func() { d.SeeExperiment(application.TheAmount) }, laboratory},
		{"dilution", func() { d.SeeExperiment(application.TheDilution) }, laboratory},
		{"history", func() { d.Show(application.History) }, func(p *paint.Painter) atlas.Drawn { return p.History(d.Head(), d.TheHistory(), 0) }},
		{"history, moment", func() { d.SeeMoment("coffee-spreads-in-the-para-ba-valley-on-slave-labour") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Moment(d.Head(), d.TheOneOfHistory(), "") }},
		{"history, legend", func() { d.SeeMoment("the-legend-of-kaldi-and-his-goats") }, func(p *paint.Painter) atlas.Drawn { return p.Moment(d.Head(), d.TheOneOfHistory(), "") }},
		{"history, legends", func() { d.SeeHistory(application.TheLegends) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Legends(d.Head(), d.AllLegends()) }},
		{"history, people", func() { d.SeeHistory(application.AllPeople) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).People(d.Head(), d.ThePeople(), 0) }},
		{"history, person", func() { d.SeePerson("moriondo") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Person(d.Head(), d.TheOneOfHistory(), "") }},
		{"history, customs", func() { d.SeeHistory(application.AllCustoms) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Customs(d.Head(), d.TheCustoms(), 0) }},
		{"history, custom", func() { d.SeeCustom("arabia") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Custom(d.Head(), d.TheOneOfHistory(), "") }},
		{"history, sorts", func() { d.SeeHistory(application.ChooseASort) }, func(p *paint.Painter) atlas.Drawn { return p.HistoryChoices(d.Head(), d.TheHistoryChoices()) }},
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
