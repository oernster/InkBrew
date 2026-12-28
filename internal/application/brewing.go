package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

// BrewingView is a page of this subject. What is kept has its number, so a new one goes at the end.
type BrewingView int

const (
	AllWays       BrewingView = iota // the groups of brewers
	BrewersOfAWay                    // those of one group
	OneBrewer                        // or a tool
	AllRecipes                       // those chosen
	ChooseABrewer                    // whose recipes alone are listed
	OneRecipe                        //
	InstantCoffee                    // how it is made and drunk
	BrewerCutOpen                    // which mechanism.go has
	brewingViews
)

// instant is the thing whose page is its own (FR-049).
const instant = "instant"

// BrewingAt is where the reader is among the brewers. Way is the ID of a group, Brewer that of a
// thing and Recipe that of a recipe, each the one last looked at. Cold says that the cold recipes
// are listed; Only is the ID of the thing or of the group whose recipes alone are, empty for all. CutAt is the
// brewer cut open.
type BrewingAt struct {
	View                BrewingView
	Way, Brewer, Recipe string
	Cold                bool
	Only                string
	CutAt
}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at BrewingAt) with(from BrewingAt) BrewingAt {
	at.View = from.View
	switch from.View {
	case BrewersOfAWay:
		at.Way = from.Way
	case OneBrewer:
		at.Brewer = from.Brewer
	case AllRecipes, ChooseABrewer:
		at.Cold, at.Only = from.Cold, from.Only
	case OneRecipe:
		at.Recipe = from.Recipe
	case BrewerCutOpen:
		at.CutAt = from.CutAt
	}
	return at
}

// brewingTopic is the desk as this subject uses it.
type brewingTopic struct{ ofOne }

func (t brewingTopic) at() *BrewingAt { return &t.page.Brewing }

// What the notes of these pages belong to.
const (
	ofABrewer = "brewer-"
	ofARecipe = "recipe-"
	aRecipe   = "Recipe"
)

// allRecipes is what the list of the recipes is called.
const allRecipes = "The recipes"

func (t brewingTopic) Basis() string { return sourced }

func (t brewingTopic) Heading() string {
	switch at := t.at(); at.View {
	case BrewersOfAWay:
		return t.Groups.One(at.Way).Name
	case OneBrewer, InstantCoffee:
		return t.brewerShowing().Title
	case AllRecipes:
		if of := t.chosenName(); of != "" {
			return allRecipes + ": " + of
		}
		return allRecipes
	case ChooseABrewer:
		return "Choose a brewer"
	case OneRecipe:
		return recipeNamed(t.recipeShowing())
	}
	return Brewing.String()
}

// chosenName is that of the thing or of the group whose recipes alone are listed; empty for all.
func (d *Desk) chosenName() string {
	only := d.page.Brewing.Only
	if g := d.Groups.One(only); g != nil {
		return g.Name
	}
	return d.RefName(told.Ref("thing/" + only))
}

func (t brewingTopic) Called() string { return t.Heading() }

func (t brewingTopic) Credits() string {
	switch t.at().View {
	case OneBrewer, InstantCoffee:
		return t.brewerCredit(t.brewerShowing())
	case AllRecipes, ChooseABrewer:
		return recipesCredit
	case OneRecipe:
		return t.recipeCredit(t.recipeShowing())
	}
	return facesCredit
}

func (t brewingTopic) Reading() string {
	if v := t.at().View; v == OneBrewer || v == InstantCoffee {
		return brewerArticle(t.brewerShowing())
	}
	return ""
}

func (t brewingTopic) Matter() (atlas.Thing, bool) {
	switch t.at().View {
	case OneBrewer, InstantCoffee:
		v := t.brewerShowing()
		return atlas.Thing{Key: ofABrewer + v.ID, Name: v.Title, Sort: thingSorted(v)}, true
	case OneRecipe:
		r := t.recipeShowing()
		return atlas.Thing{Key: ofARecipe + r.ID, Name: recipeNamed(r), Sort: aRecipe}, true
	}
	return atlas.Thing{}, false
}

func (t brewingTopic) Mend(p *Page) {
	at := &p.Brewing
	at.Way = t.groupOf(at.Way, groups.Brewing)
	at.Brewer = t.thingOf(at.Brewer, things.Brewer, things.Tool)
	at.CutAt = t.mendedCut(at.CutAt, Brewing)
	if t.Wares.Recipes.One(at.Recipe) == nil {
		at.Recipe = ""
	}
	if len(t.recipesFor(at.Only)) == 0 {
		at.Only = ""
	}
	if at.View < 0 || at.View >= brewingViews ||
		at.View == BrewersOfAWay && at.Way == "" || at.View == OneBrewer && at.Brewer == "" || at.View == OneRecipe && at.Recipe == "" || at.View == BrewerCutOpen && at.Mechanism == "" {
		at.View = AllWays
	}
}

func (t brewingTopic) Enter() { t.at().View = AllWays }

// Lead goes from a brewer to those of its group, from a recipe and from the choice of a brewer to the
// list, from any other page to the groups.
func (t brewingTopic) Lead() {
	switch at := t.at(); at.View {
	case OneBrewer, InstantCoffee:
		at.View, at.Way = BrewersOfAWay, t.Groups.With(groups.Brewing, t.brewerShowing().ID).ID
	case ChooseABrewer, OneRecipe:
		at.View = AllRecipes
	default:
		at.View = AllWays
	}
}

// Step goes to the group, the brewer or the recipe so many on; the last leads to the first. The brewers
// go on through all the groups, the recipes through the list as it was left.
func (t brewingTopic) Step(n int) {
	ways := t.Groups.Of(groups.Brewing)
	switch at := t.at(); at.View {
	case BrewersOfAWay:
		here := slices.IndexFunc(ways, func(g *groups.Group) bool { return g.ID == at.Way })
		at.Way = ways[inTurnOf(here+n, len(ways))].ID
	case OneBrewer, InstantCoffee:
		var all []string
		for _, g := range ways {
			all = append(all, g.Members...)
		}
		t.SeeThing(all[inTurnOf(slices.Index(all, t.brewerShowing().ID)+n, len(all))])
	case OneRecipe:
		_, _, of := t.recipesListed()
		is := func(r *things.Recipe) bool { return r.ID == at.Recipe }
		if !slices.ContainsFunc(of, is) {
			of = sortedRecipes(t.recipesFor(""), t.recipeShowing().Cold)
		}
		at.Recipe = of[inTurnOf(slices.IndexFunc(of, is)+n, len(of))].ID
	}
}

// inTurnOf is a place among so many, where the last leads to the first.
func inTurnOf(at, all int) int { return (at%all + all) % all }

// BrewingShows is which page of this subject shows.
func (d *Desk) BrewingShows() BrewingView { return d.page.Brewing.View }

// thingOf is the ID of a thing of one of some sorts, groupOf that of a group of one subject; empty
// where there is no such one.
func (d *Desk) thingOf(id string, sorts ...things.Sort) string {
	if v := d.Wares.One(id); v != nil && slices.Contains(sorts, v.Sort) {
		return id
	}
	return ""
}

func (d *Desk) groupOf(id, on string) string {
	if g := d.Groups.One(id); g != nil && g.On == on {
		return id
	}
	return ""
}
