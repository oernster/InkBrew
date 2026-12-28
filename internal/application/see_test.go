package application_test

import (
	"math"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/internal/domain/moments"
)

// FR-009, FR-021, FR-025, FR-039, FR-042, FR-053, FR-070: each thing has its page, which stands in its own
// subject; what was left elsewhere stays.
func TestTheWaysFromOneToAnother(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		see  func(*Desk)
		want func(p *Page)
	}{
		"a country":         {func(d *Desk) { d.SeeCountry("BR") }, func(p *Page) { p.Subject, p.World = World, WorldAt{View: OneCountry, Country: "BR"} }},
		"what does not fit": {func(d *Desk) { d.SeeFit("CF") }, func(p *Page) { p.Subject, p.World = World, WorldAt{View: CountryFit, Country: "CF"} }},
		"a species":         {func(d *Desk) { d.SeeSpecies("arabica") }, func(p *Page) { p.Subject, p.Plant = Plant, PlantAt{View: OneSpecies, Species: "arabica"} }},
		"the varieties":     {func(d *Desk) { d.SeePlant(AllVarieties) }, func(p *Page) { p.Subject, p.Plant = Plant, PlantAt{View: AllVarieties} }},
		"a variety":         {func(d *Desk) { d.SeeSubject("typica") }, func(p *Page) { p.Subject, p.Plant = Plant, PlantAt{View: OneOfThePlant, Told: "typica"} }},
		"a step":            {func(d *Desk) { d.SeeSubject("washed") }, func(p *Page) { p.Subject, p.Bean = Bean, BeanAt{View: OneStep, Step: "washed"} }},
		"a degree":          {func(d *Desk) { d.SeeDegree("cinnamon") }, func(p *Page) { p.Subject, p.Bean = Bean, BeanAt{View: DegreesOfRoast, Degree: 2} }},
		"a principle":       {func(d *Desk) { d.SeeSubject("extraction") }, func(p *Page) { p.Subject, p.Science = Science, ScienceAt{View: OnePrinciple, Principle: "extraction"} }},
		"a belief":          {func(d *Desk) { d.SeeSubject("belief-dark") }, func(p *Page) { p.Subject, p.Science = Science, ScienceAt{View: OneBelief, Belief: "belief-dark"} }},
		"of caffeine": {func(d *Desk) { d.SeeSubject("caffeine-made") }, func(p *Page) {
			p.Subject, p.Caffeine = Caffeine, CaffeineAt{View: OneOfCaffeine, Told: "caffeine-made"}
		}},
		"a way out":       {func(d *Desk) { d.SeeSubject("decaf-water") }, func(p *Page) { p.Subject, p.Caffeine = Caffeine, CaffeineAt{View: OneWayOut, Way: "decaf-water"} }},
		"a grinder":       {func(d *Desk) { d.SeeThing("boxmill") }, func(p *Page) { p.Subject, p.Grinding = Grinding, GrindingAt{View: OneGrinder, Grinder: "boxmill"} }},
		"a brewer":        {func(d *Desk) { d.SeeThing("moka") }, func(p *Page) { p.Subject, p.Brewing = Brewing, BrewingAt{View: OneBrewer, Brewer: "moka"} }},
		"instant coffee":  {func(d *Desk) { d.SeeThing("instant") }, func(p *Page) { p.Subject, p.Brewing = Brewing, BrewingAt{View: InstantCoffee} }},
		"a hot drink":     {func(d *Desk) { d.SeeThing("latte") }, func(p *Page) { p.Subject, p.Hot = Hot, DrinksAt{View: OneDrink, Drink: "latte"} }},
		"a cold drink":    {func(d *Desk) { d.SeeThing("frappe") }, func(p *Page) { p.Subject, p.Cold = Cold, DrinksAt{View: OneDrink, Drink: "frappe"} }},
		"some brewers":    {func(d *Desk) { d.SeeGroup("brewing-steeped") }, func(p *Page) { p.Subject, p.Brewing = Brewing, BrewingAt{View: BrewersOfAWay, Way: "brewing-steeped"} }},
		"some hot drinks": {func(d *Desk) { d.SeeGroup("hot-milk") }, func(p *Page) { p.Subject, p.Hot = Hot, DrinksAt{View: DrinksOfAKind, Kind: "hot-milk"} }},
		"some cold ones":  {func(d *Desk) { d.SeeGroup("cold-cooled") }, func(p *Page) { p.Subject, p.Cold = Cold, DrinksAt{View: DrinksOfAKind, Kind: "cold-cooled"} }},
		"some grinders":   {func(d *Desk) { d.SeeGroup("grinding-by-hand") }, func(p *Page) { p.Subject = Grinding }},
		"some steps":      {func(d *Desk) { d.SeeGroup("bean-ways") }, func(p *Page) { p.Subject = Bean }},
		"some principles": {func(d *Desk) { d.SeeGroup("science-water") }, func(p *Page) { p.Subject = Science }},
		"a recipe": {func(d *Desk) { d.SeeRecipe("aeropress-15-225") }, func(p *Page) {
			p.Subject, p.Brewing = Brewing, BrewingAt{View: OneRecipe, Recipe: "aeropress-15-225"}
		}},
		"some recipes": {func(d *Desk) { d.SeeRecipesOf("coldbrewer") }, func(p *Page) {
			p.Subject, p.Brewing = Brewing, BrewingAt{View: AllRecipes, Only: "coldbrewer", Cold: true}
		}},
		"all of them": {func(d *Desk) { d.SeeRecipesOf("") }, func(p *Page) { p.Subject, p.Brewing = Brewing, BrewingAt{View: AllRecipes} }},
		"how a brewer works": {func(d *Desk) { d.SeeMechanism("moka") }, func(p *Page) {
			p.Subject, p.Brewing = Brewing, BrewingAt{View: BrewerCutOpen, CutAt: CutAt{Mechanism: "moka"}}
		}},
		"how burrs work": {func(d *Desk) { d.SeeMechanism("burrs") }, func(p *Page) {
			p.Subject, p.Grinding = Grinding, GrindingAt{View: GrinderCutOpen, CutAt: CutAt{Mechanism: "burrs"}}
		}},
		"a study": {func(d *Desk) { d.SeeStudy("usda_sr") }, func(p *Page) { p.Subject, p.Caffeine = Caffeine, CaffeineAt{View: OneStudy, Study: "usda_sr"} }},
		"a value": {func(d *Desk) { d.SeeValue("a") }, func(p *Page) { p.Subject, p.Caffeine = Caffeine, CaffeineAt{View: OneValue, Value: "a"} }},
		"a moment": {func(d *Desk) { d.SeeMoment("a") }, func(p *Page) {
			p.Subject, p.History = History, HistoryAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "a"}}
		}},
		"a person":      {func(d *Desk) { d.SeePerson("a") }, func(p *Page) { p.Subject, p.History = History, HistoryAt{View: OnePerson, Person: "a"} }},
		"a custom":      {func(d *Desk) { d.SeeCustom("a") }, func(p *Page) { p.Subject, p.History = History, HistoryAt{View: OneCustom, Custom: "a"} }},
		"an experiment": {func(d *Desk) { d.SeeExperiment(TheDilution) }, func(p *Page) { p.Subject, p.Laboratory.View = Laboratory, TheDilution }},
	} {
		d := opened()
		want := d.Page()
		c.want(&want)
		c.see(d.Desk)
		same(t, what, d.Page(), want)
	}
	d := opened(Page{Subject: World, World: WorldAt{View: OneCountry, Country: "BR", Near: geography.View{Zoom: 1}}})
	d.Return(0)
	d.SeeCountry("BR")
	same(t, "the map of the same country", d.Page().World.Near.Zoom, 1)
	d.SeeCountry("VN")
	same(t, "that of another", d.Page().World.Near, geography.View{})
	d.SeeStudy("usda_sr")
	kept := d.Page().Caffeine
	d.SeeStudy("usda_sr")
	same(t, "the same study", d.Page().Caffeine, kept)
}

// FR-021: whatever a record leads to has a page and a name for the button; a name of nothing leads
// nowhere.
func TestEveryRefOpensAPage(t *testing.T) {
	t.Parallel()
	d := opened()
	refs := map[told.Ref]Subject{
		"page/grinds": Grinding, "page/espresso": Caffeine, "page/roasts": Bean, "page/ratio": Laboratory, "page/yield": Laboratory, "page/amount": Laboratory, "page/dilution": Laboratory, "page/decaf": Caffeine, "page/gaps": Caffeine,
		"page/studies": Caffeine, "species/arabica": Plant, "recipe/aeropress-15-225": Brewing, "country/BR": World,
	}
	some := func(all []told.Ref) {
		for _, r := range all {
			refs[r] = Front
		}
	}
	for _, v := range d.Wares.All() {
		some(v.See)
	}
	for _, v := range d.Subjects.All() {
		some(v.See)
	}
	for _, v := range d.Customs.All() {
		some(v.See)
	}
	for _, v := range d.Caffeine.Gaps.All() {
		some(v.See)
	}
	for r, s := range refs {
		d.Contents()
		same(t, "a name for "+string(r), d.RefName(r) != "", true)
		same(t, "a page of "+string(r), d.SeeRef(r), true)
		at := d.Page().Subject
		same(t, "where "+string(r)+" leads", at != Front && (s == Front || at == s), true)
	}
	for _, sort := range []string{"thing", "subject", "species", "recipe", "moment", "person", "custom", "country", "study", "page", "none", ""} {
		d.Contents()
		r := told.Ref(sort + "/none")
		same(t, "nothing is there of "+sort, d.SeeRef(r) || d.RefName(r) != "" || d.Page().Subject != Front, false)
	}
}

// FR-047, FR-060: a recipe's coffee and water and a measured value go into their experiments and
// are kept there; what an experiment cannot be set to changes nothing.
func TestIntoTheLaboratory(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "a recipe", d.SeeRecipeInTheLaboratory("aeropress-15-225"), true)
	at := d.Page().Laboratory
	same(t, "its page", at.View, TheRatio)
	same(t, "its masses", at.Ratio, laboratory.RatioSet{Coffee: 150, Water: 2250})
	same(t, "one to fifteen", at.Ratio.Ratio(), 15)
	same(t, "it is kept", d.own.Experiments.State.Ratio, at.Ratio)
	for _, r := range d.Wares.Recipes.All() {
		if !r.Weighed() {
			same(t, "one of no ratio", d.SeeRecipeInTheLaboratory(r.ID), false)
			break
		}
	}
	put, not := 0, 0
	for _, v := range d.Caffeine.Values.All() {
		per, of := v.InHundred()
		before := d.Page().Laboratory
		if d.SeeValueInTheLaboratory(v.ID) {
			put++
			now := d.Page().Laboratory
			same(t, "the value "+v.ID, now.Value, v.ID)
			same(t, "its page", now.View, TheAmount)
			same(t, "as strong", math.Abs(laboratory.StrongHundredths.In(now.Amount.First.Strong)-per) <= 0.5, true)
			continue
		}
		not++
		same(t, "one of no volume or too strong", !of || per > laboratory.StrongHundredths.In(laboratory.StrongHundredths.Most), true)
		same(t, "it changes nothing", d.Page().Laboratory, before)
	}
	same(t, "some go there and some do not", put > 0 && not > 0, true)
}

// FR-038, FR-039: a mechanism's page has the drawing of the stage showing with what it is drawn with;
// another subject's page has none.
func TestWhatIsCutOpen(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		same(t, m.ID, d.OnAMechanism() && !d.OnDecaffeination(), true)
		of := d.TheMechanism()
		same(t, "its first stage", of.Drawn, &d.Mechanisms.Drawn(m.ID)[0])
		same(t, "with its patterns", len(of.With.Tiles) > 0, true)
	}
	d.Show(Caffeine)
	same(t, "a page of another kind", d.OnAMechanism() || d.OnDecaffeination(), false)
	d.SeeCaffeine(TakingItOut)
	same(t, "how it is taken out", d.OnDecaffeination(), true)
}

// FR-066: the moments of one region are those of its line alone.
func TestTheMomentsOfALine(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: History, History: HistoryAt{TimesAt: atlas.TimesAt{Region: moments.Regions[0]}}})
	all := d.TheHistory().Rows
	same(t, "every one of them but the legends", len(all), len(d.Moments.Dated()))
	d.Return(0)
	of := d.TheHistory().Rows
	same(t, "fewer", len(of) > 0 && len(of) < len(all), true)
	for _, m := range of {
		same(t, m.Label, d.Moments.All()[m.At].Region, moments.Regions[0])
	}
}

// The page a subject opens on is there for every subject; the year shown is the last unless another
// was chosen.
func TestTheFirstPages(t *testing.T) {
	t.Parallel()
	const year = 1990
	d := opened(Page{Subject: World, World: WorldAt{Year: year}})
	same(t, "the last year", d.Year(), d.Growers.Last())
	d.Return(0)
	same(t, "one that was chosen", d.Year(), year)
}
