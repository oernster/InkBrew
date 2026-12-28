package application_test

import (
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/laboratory"
)

const far = 99

// FR-006: a bookmark of what is no longer there and one of a page there never was show the page
// their subject opens on, with nothing kept that is not there.
func TestABookmarkOfNothing(t *testing.T) {
	t.Parallel()
	near := geography.View{Zoom: 1}
	for _, p := range []Page{
		{Subject: World, World: WorldAt{View: far, Year: 1900, Sort: far}}, {Subject: World, World: WorldAt{View: -1, Year: far * far, Sort: -1}}, {Subject: World, World: WorldAt{View: OneCountry, Country: "none", Near: near}}, {Subject: World, World: WorldAt{View: CountryFit}}, {Subject: World, World: WorldAt{Place: "none"}},
		{Subject: Plant, Plant: PlantAt{View: far, Layer: far}}, {Subject: Plant, Plant: PlantAt{View: OneSpecies, Species: "none", Layer: -1}}, {Subject: Plant, Plant: PlantAt{View: OtherNames}}, {Subject: Plant, Plant: PlantAt{View: OneOfThePlant, Told: "none"}}, {Subject: Plant, Plant: PlantAt{View: OneOfThePlant, Told: "washed"}},
		{Subject: Bean, Bean: BeanAt{View: far, Degree: far}}, {Subject: Bean, Bean: BeanAt{View: OneStep, Step: "typica", Degree: -1}},
		{Subject: Grinding, Grinding: GrindingAt{View: far}}, {Subject: Grinding, Grinding: GrindingAt{View: OneGrinder, Grinder: "moka"}}, {Subject: Grinding, Grinding: GrindingAt{View: GrinderCutOpen, CutAt: CutAt{Mechanism: "moka"}}},
		{Subject: Brewing, Brewing: BrewingAt{View: far, Only: "none"}}, {Subject: Brewing, Brewing: BrewingAt{View: BrewersOfAWay, Way: "hot-milk"}}, {Subject: Brewing, Brewing: BrewingAt{View: OneBrewer, Brewer: "espresso"}},
		{Subject: Brewing, Brewing: BrewingAt{View: OneRecipe, Recipe: "none"}}, {Subject: Brewing, Brewing: BrewingAt{View: BrewerCutOpen, CutAt: CutAt{Mechanism: "none", Stage: 1}}},
		{Subject: Hot, Hot: DrinksAt{View: far}}, {Subject: Hot, Hot: DrinksAt{View: OneDrink, Drink: "nitrobrew"}}, {Subject: Cold, Cold: DrinksAt{View: DrinksOfAKind, Kind: "hot-milk"}}, {Subject: Cold, Cold: DrinksAt{View: -1}},
		{Subject: Caffeine, Caffeine: CaffeineAt{View: far, Run: far, Basis: far}}, {Subject: Caffeine, Caffeine: CaffeineAt{View: OneOfCaffeine, Told: "none", Run: -1, Basis: -1}}, {Subject: Caffeine, Caffeine: CaffeineAt{View: OneStudy, Study: "none"}},
		{Subject: Caffeine, Caffeine: CaffeineAt{View: OneValue, Value: "none"}}, {Subject: Caffeine, Caffeine: CaffeineAt{View: OneWayOut, Way: "none"}},
		{Subject: Science, Science: ScienceAt{View: far}}, {Subject: Science, Science: ScienceAt{View: OnePrinciple, Principle: "belief-dark"}}, {Subject: Science, Science: ScienceAt{View: OneBelief, Belief: "none"}},
		{Subject: History, History: HistoryAt{View: far, TimesAt: atlas.TimesAt{Sort: "dreamt"}}}, {Subject: History, History: HistoryAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "none"}}}, {Subject: History, History: HistoryAt{View: OnePerson, Person: "none"}}, {Subject: History, History: HistoryAt{View: OneCustom, Custom: "none"}},
		{Subject: Laboratory, Laboratory: LaboratoryAt{View: far, Value: "none"}},
	} {
		d := opened(p)
		d.Return(0)
		same(t, "all of the page", d.Page(), Page{Subject: p.Subject, Laboratory: first})
	}
	for _, good := range []Page{
		{Subject: World, World: WorldAt{View: AllCountries, Year: 1961, Sort: ByName}}, {Subject: World, World: WorldAt{View: CountryFit, Country: "CF", Near: near}}, {Subject: World, World: WorldAt{View: OneCountry, Country: "ID", Place: "id-kintamani-bali"}},
		{Subject: Plant, Plant: PlantAt{View: OneOfThePlant, Told: "typica"}}, {Subject: Bean, Bean: BeanAt{View: DegreesOfRoast, Degree: 10}},
		{Subject: Grinding, Grinding: GrindingAt{View: GrinderCutOpen, CutAt: CutAt{Mechanism: "burrs"}}}, {Subject: Brewing, Brewing: BrewingAt{View: BrewerCutOpen, CutAt: CutAt{Mechanism: "moka", Stage: 2}}},
		{Subject: Brewing, Brewing: BrewingAt{View: AllRecipes, Cold: true}}, {Subject: Hot, Hot: DrinksAt{View: DrinksOfAKind, Kind: "hot-milk"}}, {Subject: Cold, Cold: DrinksAt{View: OneDrink, Drink: "nitrobrew"}}, {Subject: Caffeine, Caffeine: CaffeineAt{View: ThroughEspresso, Run: 1}},
		{Subject: Science, Science: ScienceAt{View: OneBelief, Belief: "belief-dark"}}, {Subject: History, History: HistoryAt{View: OnePerson, Person: "bentz"}},
	} {
		d := opened(good)
		d.Return(0)
		good.Laboratory = first
		same(t, "one of what is there", d.Page(), good)
	}
	d := opened(Page{Subject: Brewing, Brewing: BrewingAt{View: BrewerCutOpen, CutAt: CutAt{Mechanism: "moka", Stage: far}}})
	d.Return(0)
	same(t, "a stage there is none of", d.Page().Brewing.CutAt, CutAt{Mechanism: "moka"})
}

// theirs has something of its own in every field of every subject; mine has nothing.
func theirs() Page {
	drinks := DrinksAt{Kind: "K", Drink: "D"}
	return Page{
		World: WorldAt{Year: 1, Sort: ByName, Country: "C", Map: geography.View{Zoom: 1}, Near: geography.View{Zoom: 2}, Place: "P"},
		Plant: PlantAt{Species: "S", Told: "T", Layer: 1}, Bean: BeanAt{Step: "S", Degree: 1}, Grinding: GrindingAt{Grinder: "G", CutAt: CutAt{"M", 1}},
		Brewing: BrewingAt{Way: "W", Brewer: "B", Recipe: "R", Cold: true, Only: "O", CutAt: CutAt{"M", 1}}, Hot: drinks, Cold: drinks,
		Caffeine: CaffeineAt{Told: "T", Way: "W", Study: "S", Value: "V", InTheBean: true, Basis: 1, MostFirst: true, Run: 1}, Science: ScienceAt{Principle: "P", Belief: "B"},
		History: HistoryAt{TimesAt: atlas.TimesAt{Moment: "M"}, Person: "P", Custom: "C"}, Laboratory: first,
	}
}

// goes holds what a page of a subject brings with it: view sets it, brings is what of theirs the
// reader's own page then has.
func goes[V comparable](t *testing.T, s Subject, view func(*Page, V), brings map[V]func(p *Page, of Page)) {
	t.Helper()
	for v, change := range brings {
		from, want := theirs().At(s), Page{}.At(s)
		view(&from, v)
		view(&want, v)
		change(&want, from)
		same(t, s.String(), Page{}.With(from), want)
	}
}

// FR-009: a page kept or found changes where the reader is in its own subject and nothing that it
// does not show.
func TestWhatStaysWithAnotherPage(t *testing.T) {
	t.Parallel()
	nothing := func(*Page, Page) {}
	country := func(p *Page, of Page) {
		p.World.Country, p.World.Near, p.World.Place = of.World.Country, of.World.Near, of.World.Place
	}
	goes(t, World, func(p *Page, v WorldView) { p.World.View = v }, map[WorldView]func(*Page, Page){
		HarvestMap:   func(p *Page, of Page) { p.World.Year, p.World.Map = of.World.Year, of.World.Map },
		AllCountries: func(p *Page, of Page) { p.World.Year, p.World.Sort = of.World.Year, of.World.Sort }, OneCountry: country, CountryFigures: country, CountryFit: country,
	})
	species := func(p *Page, of Page) { p.Plant.Species = of.Plant.Species }
	goes(t, Plant, func(p *Page, v PlantView) { p.Plant.View = v }, map[PlantView]func(*Page, Page){
		ThePlant: nothing, AllSpecies: nothing, AllVarieties: nothing, AllGrowing: nothing, AllPests: nothing, OneSpecies: species, OtherNames: species,
		TheCherry: func(p *Page, of Page) { p.Plant.Layer = of.Plant.Layer }, OneOfThePlant: func(p *Page, of Page) { p.Plant.Told = of.Plant.Told },
	})
	goes(t, Bean, func(p *Page, v BeanView) { p.Bean.View = v }, map[BeanView]func(*Page, Page){
		TheBean: nothing, MeasuredRoasts: nothing, OneStep: func(p *Page, of Page) { p.Bean.Step = of.Bean.Step }, DegreesOfRoast: func(p *Page, of Page) { p.Bean.Degree = of.Bean.Degree },
	})
	goes(t, Grinding, func(p *Page, v GrindingView) { p.Grinding.View = v }, map[GrindingView]func(*Page, Page){
		AllGrinders: nothing, MeasuredGrinds: nothing, OneGrinder: func(p *Page, of Page) { p.Grinding.Grinder = of.Grinding.Grinder }, GrinderCutOpen: func(p *Page, of Page) { p.Grinding.CutAt = of.Grinding.CutAt },
	})
	recipes := func(p *Page, of Page) { p.Brewing.Cold, p.Brewing.Only = of.Brewing.Cold, of.Brewing.Only }
	goes(t, Brewing, func(p *Page, v BrewingView) { p.Brewing.View = v }, map[BrewingView]func(*Page, Page){
		AllWays: nothing, InstantCoffee: nothing, AllRecipes: recipes, ChooseABrewer: recipes, BrewersOfAWay: func(p *Page, of Page) { p.Brewing.Way = of.Brewing.Way },
		OneBrewer: func(p *Page, of Page) { p.Brewing.Brewer = of.Brewing.Brewer }, OneRecipe: func(p *Page, of Page) { p.Brewing.Recipe = of.Brewing.Recipe }, BrewerCutOpen: func(p *Page, of Page) { p.Brewing.CutAt = of.Brewing.CutAt },
	})
	goes(t, Hot, func(p *Page, v DrinksView) { p.Hot.View = v }, map[DrinksView]func(*Page, Page){
		AllDrinks: nothing, DrinksOfAKind: func(p *Page, of Page) { p.Hot.Kind = of.Hot.Kind }, OneDrink: func(p *Page, of Page) { p.Hot.Drink = of.Hot.Drink },
	})
	goes(t, Cold, func(p *Page, v DrinksView) { p.Cold.View = v }, map[DrinksView]func(*Page, Page){OneDrink: func(p *Page, of Page) { p.Cold.Drink = of.Cold.Drink }})
	goes(t, Caffeine, func(p *Page, v CaffeineView) { p.Caffeine.View = v }, map[CaffeineView]func(*Page, Page){
		TheCaffeine: nothing, WhatIsMissing: nothing, TakingItOut: nothing, OneOfCaffeine: func(p *Page, of Page) { p.Caffeine.Told = of.Caffeine.Told },
		AllStudies: func(p *Page, of Page) { p.Caffeine.InTheBean = of.Caffeine.InTheBean }, OneValue: func(p *Page, of Page) { p.Caffeine.Value = of.Caffeine.Value },
		OneStudy: func(p *Page, of Page) {
			at, from := &p.Caffeine, of.Caffeine
			at.Study, at.Basis, at.MostFirst, at.Value = from.Study, from.Basis, from.MostFirst, from.Value
		},
		ThroughEspresso: func(p *Page, of Page) { p.Caffeine.Run = of.Caffeine.Run }, OneWayOut: func(p *Page, of Page) { p.Caffeine.Way = of.Caffeine.Way },
	})
	goes(t, Science, func(p *Page, v ScienceView) { p.Science.View = v }, map[ScienceView]func(*Page, Page){
		AllPrinciples: nothing, OnePrinciple: func(p *Page, of Page) { p.Science.Principle = of.Science.Principle }, OneBelief: func(p *Page, of Page) { p.Science.Belief = of.Science.Belief },
	})
	time := func(p *Page, of Page) { p.History.TimesAt = of.History.TimesAt }
	goes(t, History, func(p *Page, v HistoryView) { p.History.View = v }, map[HistoryView]func(*Page, Page){
		ThroughTime: time, OneMoment: time, ChooseAPlace: time, ChooseASort: time, TheLegends: nothing, AllPeople: nothing, AllCustoms: nothing,
		OnePerson: func(p *Page, of Page) { p.History.Person = of.History.Person }, OneCustom: func(p *Page, of Page) { p.History.Custom = of.History.Custom },
	})
	goes(t, Laboratory, func(p *Page, v LaboratoryView) { p.Laboratory.View = v }, map[LaboratoryView]func(*Page, Page){
		AllExperiments: nothing, TheRatio: func(p *Page, _ Page) { p.Laboratory.Ratio = laboratory.FirstRatio }, TheExtraction: func(p *Page, _ Page) { p.Laboratory.Extraction = laboratory.FirstExtraction },
		TheAmount: func(p *Page, _ Page) { p.Laboratory.Amount = laboratory.FirstAmount }, TheDilution: func(p *Page, _ Page) { p.Laboratory.Dilution = laboratory.FirstDilution },
	})
}
