package application

import (
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// The pages one subject leads to in another. Each ID is one that is built in. What was chosen or
// left elsewhere stays.

// SeeCountry shows a country, SeeFit what of its figures does not fit together.
func (d *Desk) SeeCountry(id string) { d.goWorld(id, OneCountry) }
func (d *Desk) SeeFit(id string)     { d.goWorld(id, CountryFit) }

func (d *Desk) goWorld(id string, v WorldView) {
	at := &d.page.World
	if d.page.Subject = World; at.Country != id {
		at.Country, at.Near = id, WorldAt{}.Near
	}
	at.View = v
}

// SeeSpecies shows a species; SeePlant one of the pages about the plant that is of no one thing.
func (d *Desk) SeeSpecies(id string) {
	d.page.Subject, d.page.Plant.View, d.page.Plant.Species = Plant, OneSpecies, id
}

func (d *Desk) SeePlant(v PlantView) { d.page.Subject, d.page.Plant.View = Plant, v }

// SeeSubject shows a subject of its own words, where its sort belongs.
func (d *Desk) SeeSubject(id string) {
	p := &d.page
	switch d.Subjects.One(id).Sort {
	case subjects.Step, subjects.Heat:
		p.Subject, p.Bean.View, p.Bean.Step = Bean, OneStep, id
	case subjects.Science:
		p.Subject, p.Science.View, p.Science.Principle = Science, OnePrinciple, id
	case subjects.Belief:
		p.Subject, p.Science.View, p.Science.Belief = Science, OneBelief, id
	case subjects.Caffeine:
		p.Subject, p.Caffeine.View, p.Caffeine.Told = Caffeine, OneOfCaffeine, id
	case subjects.Decaffeination:
		p.Subject, p.Caffeine.View, p.Caffeine.Way = Caffeine, OneWayOut, id
	default:
		p.Subject, p.Plant.View, p.Plant.Told = Plant, OneOfThePlant, id
	}
}

// SeeBean shows one of the pages about the bean that is of no one step; SeeDegree a degree of roast
// among the rest.
func (d *Desk) SeeBean(v BeanView) { d.page.Subject, d.page.Bean.View = Bean, v }

func (d *Desk) SeeDegree(id string) {
	d.SeeBean(DegreesOfRoast)
	d.page.Bean.Degree = d.Measured.Degrees.Place(id)
}

// SeeThing shows a grinder, a brewer, a tool or a drink, where its sort belongs.
func (d *Desk) SeeThing(id string) {
	p := &d.page
	switch d.Wares.One(id).Sort {
	case things.Grinder, things.Part:
		p.Subject, p.Grinding.View, p.Grinding.Grinder = Grinding, OneGrinder, id
	case things.Brewer, things.Tool:
		if p.Subject = Brewing; id == instant {
			p.Brewing.View = InstantCoffee
			return
		}
		p.Brewing.View, p.Brewing.Brewer = OneBrewer, id
	case things.Steeped, things.Cooled:
		p.Subject, p.Cold.View, p.Cold.Drink = Cold, OneDrink, id
	default:
		p.Subject, p.Hot.View, p.Hot.Drink = Hot, OneDrink, id
	}
}

// SeeGroup shows the brewers or the drinks of one group; the page a subject opens on for one that
// has no page of its own.
func (d *Desk) SeeGroup(id string) {
	p := &d.page
	switch d.Groups.One(id).On {
	case groups.Brewing:
		p.Subject, p.Brewing.View, p.Brewing.Way = Brewing, BrewersOfAWay, id
	case groups.Hot:
		p.Subject, p.Hot = Hot, DrinksAt{View: DrinksOfAKind, Kind: id, Drink: p.Hot.Drink}
	case groups.Cold:
		p.Subject, p.Cold = Cold, DrinksAt{View: DrinksOfAKind, Kind: id, Drink: p.Cold.Drink}
	case groups.Grinding:
		p.Subject, p.Grinding.View = Grinding, AllGrinders
	case groups.Bean:
		p.Subject, p.Bean.View = Bean, TheBean
	default:
		p.Subject, p.Science.View = Science, AllPrinciples
	}
}

// SeeGrinds shows the grinds that were measured.
func (d *Desk) SeeGrinds() { d.page.Subject, d.page.Grinding.View = Grinding, MeasuredGrinds }

// SeeRecipe shows a recipe; SeeRecipesOf the recipes of a thing alone, all for an empty one.
func (d *Desk) SeeRecipe(id string) {
	d.page.Subject, d.page.Brewing.View, d.page.Brewing.Recipe = Brewing, OneRecipe, id
}

func (d *Desk) SeeRecipesOf(id string) {
	at := &d.page.Brewing
	d.page.Subject, at.View, at.Only = Brewing, AllRecipes, id
	if of := d.Wares.Making(id); len(of) > 0 {
		at.Cold = of[0].Cold
	}
}

// SeeMechanism shows a thing cut open at the first of its stages.
func (d *Desk) SeeMechanism(id string) {
	if d.page.Subject = d.subjectOfMechanism(id); d.page.Subject == Grinding {
		d.page.Grinding.View = GrinderCutOpen
	} else {
		d.page.Brewing.View = BrewerCutOpen
	}
	*d.cutAt() = CutAt{Mechanism: id}
}

// SeeCaffeine shows one of the pages about caffeine that is of no one thing, SeeStudy a study with
// the first of what its values are of and SeeValue a value.
func (d *Desk) SeeCaffeine(v CaffeineView) { d.page.Subject, d.page.Caffeine.View = Caffeine, v }

func (d *Desk) SeeStudy(id string) {
	d.SeeCaffeine(OneStudy)
	if at := &d.page.Caffeine; at.Study != id {
		at.Study, at.Basis, at.Value = id, 0, ""
	}
}

func (d *Desk) SeeValue(id string) {
	d.SeeCaffeine(OneValue)
	d.page.Caffeine.Value = id
}

// SeeMoment shows a moment's page, SeePerson a person's and SeeCustom a custom's; SeeHistory one of
// the lists.
func (d *Desk) SeeMoment(id string) {
	d.SeeHistory(OneMoment)
	d.page.History.Moment = id
}

func (d *Desk) SeePerson(id string) {
	d.SeeHistory(OnePerson)
	d.page.History.Person = id
}

func (d *Desk) SeeCustom(id string) {
	d.SeeHistory(OneCustom)
	d.page.History.Custom = id
}

func (d *Desk) SeeHistory(v HistoryView) { d.page.Subject, d.page.History.View = History, v }

// SeeExperiment shows an experiment as it was left (FR-009).
func (d *Desk) SeeExperiment(v LaboratoryView) {
	d.page.Subject, d.page.Laboratory.View = Laboratory, v
}

// SeeValueInTheLaboratory sets a cup of the amount to a measured value and shows it (FR-060): the first
// one unless the second asked for it. It is false for a value of no volume and for one that the
// experiment cannot be set to, which change nothing.
func (d *Desk) SeeValueInTheLaboratory(id string) bool {
	strong, ok := inTheLaboratory(d.Caffeine.Values.One(id))
	if !ok {
		return false
	}
	d.Set(func(at *LaboratoryAt) { at.put(strong, id) })
	d.SeeExperiment(TheAmount)
	return true
}

// inTheLaboratory is a value as the dial of a cup's strength has it; false where it has it not.
func inTheLaboratory(v *caffeine.Value) (int, bool) {
	per, ok := v.InHundred()
	if !ok {
		return 0, false
	}
	at := laboratory.StrongHundredths.Of(per)
	return at, laboratory.StrongHundredths.Has(at)
}

// SeeRecipeInTheLaboratory sets the ratio to a recipe's coffee and water and shows it (FR-047); false
// for one that does not give both or gives more than can be set, which changes nothing.
func (d *Desk) SeeRecipeInTheLaboratory(id string) bool {
	r := d.Wares.Recipes.One(id)
	coffee, water := laboratory.CoffeeTenths.Of(r.Grams), laboratory.WaterTenths.Of(r.Millilitres)
	if !r.Weighed() || !laboratory.CoffeeTenths.Has(coffee) || !laboratory.WaterTenths.Has(water) {
		return false
	}
	d.Set(func(at *LaboratoryAt) { at.Ratio = laboratory.RatioSet{Coffee: coffee, Water: water} })
	d.SeeExperiment(TheRatio)
	return true
}

// SeeRef shows the page that a record names and says whether there is one.
func (d *Desk) SeeRef(r told.Ref) bool {
	sort, id := r.Of()
	see := map[string]func(string){
		"thing": d.SeeThing, "subject": d.SeeSubject, "species": d.SeeSpecies, "recipe": d.SeeRecipe, "moment": d.SeeMoment, "person": d.SeePerson, "custom": d.SeeCustom, "country": d.SeeCountry, "study": d.SeeStudy,
		"page": func(id string) { d.namedPages()[id].see() },
	}[sort]
	if d.RefName(r) == "" {
		return false
	}
	see(id)
	return true
}

// namedPage is one that is of no one thing, with what a button to it says.
type namedPage struct {
	name string
	see  func()
}

func (d *Desk) namedPages() map[string]namedPage {
	of := map[string]namedPage{
		"grinds": {"Measured grinds", d.SeeGrinds}, "roasts": {"Four roasts, measured", func() { d.SeeBean(MeasuredRoasts) }}, "espresso": {"Through an espresso", func() { d.SeeCaffeine(ThroughEspresso) }},
		"decaf": {"Decaffeination", func() { d.SeeCaffeine(TakingItOut) }}, "gaps": {"What is missing", func() { d.SeeCaffeine(WhatIsMissing) }}, "studies": {"Measured in the cup", func() { d.SeeCaffeine(AllStudies) }},
	}
	names := map[LaboratoryView]string{TheRatio: "The ratio", TheExtraction: "Extraction", TheAmount: "Amount of caffeine", TheDilution: "Dilution"}
	for _, e := range experiments {
		of[e.id] = namedPage{names[e.view], func() { d.SeeExperiment(e.view) }}
	}
	return of
}

// RefName is what the page that a record names is of; empty where there is none.
func (d *Desk) RefName(r told.Ref) string {
	switch sort, id := r.Of(); sort {
	case "thing":
		if v := d.Wares.One(id); v != nil {
			return v.Named()
		}
	case "subject":
		if v := d.Subjects.One(id); v != nil {
			return v.Title
		}
	case "species":
		if v := d.Species.One(id); v != nil {
			return v.Name
		}
	case "recipe":
		if v := d.Wares.Recipes.One(id); v != nil {
			return v.Title
		}
	case "moment":
		if v := d.Moments.One(id); v != nil {
			return v.Title
		}
	case "person":
		if v := d.People.One(id); v != nil {
			return v.Name
		}
	case "custom":
		if v := d.Customs.One(id); v != nil {
			return v.Name
		}
	case "country":
		if v := d.Growers.One(id); v != nil {
			return v.Name
		}
	case "study":
		if v := d.Caffeine.Studies.One(id); v != nil {
			return v.Name
		}
	case "page":
		return d.namedPages()[id].name
	}
	return ""
}
