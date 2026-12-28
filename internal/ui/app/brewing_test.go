package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

func (p drawn) Brewing(h worded.Head, of application.BrewingPage) atlas.Drawn {
	return p.Said(p.Painter.Brewing(h, of), "groups of brewers: %d", len(of.Tiles))
}

func (p drawn) Brewers(h worded.Head, of application.BrewersPage) atlas.Drawn {
	return p.Said(p.Painter.Brewers(h, of), "brewers of %s", h.Title)
}

func (p drawn) Brewer(h worded.Head, of application.BrewerPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Brewer(h, of, says), "brewer %s", h.Title)
}

func (p drawn) Recipes(h worded.Head, of application.RecipesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Recipes(h, of, page), "list %s, %d lines, page %d", h.Title, len(of.Lines), page)
}

func (p drawn) ChooseABrewer(h worded.Head, of application.ChoicePage) atlas.Drawn {
	return p.Said(p.Painter.ChooseABrewer(h, of), "choice, every %t", of.Every)
}

func (p drawn) Recipe(h worded.Head, of application.RecipePage) atlas.Drawn {
	return p.Said(p.Painter.Recipe(h, of), "recipe %s", h.Title)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestBrewingOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Brewing)
	r.Sees("groups of brewers: 6")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("groups of brewers: 6")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// The places of what the tests tap: the group of the pots that are heated, the moka pot in it, instant
// coffee in its own group, the way of the moka pot to its first recipe.
const (
	heatedAt, mokaAt   = 2, 0
	powdersAt, instant = 4, 0
	itsFirst           = 0
)

// FR-042, FR-043, FR-021: a group leads to its brewers, a brewer to its recipe and to it cut open; each
// page goes on to the next and back to the one before.
func TestFromAGroupToARecipe(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Brewing)
	r.Sees("groups of brewers")
	r.Does(paint.SeeWay, heatedAt)
	r.Sees("brewers of Heated in the pot")
	r.Does(paint.SeeAllWays, 0)
	r.Sees("groups of brewers")
	r.Does(paint.SeeWay, heatedAt)
	r.Sees("brewers of Heated in the pot")
	r.Does(paint.SeeBrewer, mokaAt)
	r.Sees("brewer Moka pot")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("brewer Moka pot")
	r.Does(paint.FollowBrewing, itsFirst)
	r.Sees("recipe Moka pot, 25 g and 250 g")
	r.Does(paint.FollowBrewing, itsFirst)
	r.Sees("brewer Moka pot")
	r.Does(paint.CutBrewer, 0)
	r.Sees("mechanism")
}

// FR-046: the list turns its pages, shows the hot recipes or the cold and those of one brewer alone; it
// starts from its first page again.
func TestTheListOfTheRecipesIsUsed(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Brewing)
	r.Sees("groups of brewers")
	r.Does(paint.SeeAllRecipes, 0)
	r.Sees("list The recipes, 48 lines")
	r.Does(atlas.Turn, 1)
	r.Sees("list The recipes, 48 lines, page 1")
	r.Does(paint.HotOrCold, 1)
	r.Sees("list The recipes, 11 lines, page 0")
	r.Does(paint.ChooseBrewer, 0)
	r.Sees("choice, every true")
	r.Does(paint.ChooseRecipes, 0)
	r.Sees("list The recipes: Cafetière, 7 lines")
	r.Does(paint.ChooseBrewer, 0)
	r.Sees("choice, every false")
	r.Does(paint.SeeAllRecipes, 0)
	r.Sees("list The recipes, 48 lines")
}

// FR-047, FR-048: a recipe opens from the list and sets the laboratory to its ratio.
func TestARecipeIsWorkedWith(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Brewing)
	r.Sees("groups of brewers")
	r.Does(paint.SeeWay, heatedAt)
	r.Sees("brewers of")
	r.Does(paint.SeeWayRecipes, 0)
	r.Sees("list The recipes: Heated in the pot")
	r.Does(paint.SeeRecipe, 0)
	r.Sees("recipe Boiled coffee, 11.25 g and 150 mL")
	r.Does(paint.WorkWithRatio, 0)
	r.Sees("laboratory")
}

// FR-049: instant coffee has the button to its recipes on its own page.
func TestInstantCoffeeOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Brewing)
	r.Sees("groups of brewers")
	r.Does(paint.SeeWay, powdersAt)
	r.Sees("brewers of Instant, capsules and pods")
	r.Does(paint.SeeBrewer, instant)
	r.Sees("brewer Instant coffee")
	r.Does(paint.SeeItsRecipes, 0)
	r.Sees("list The recipes: Instant coffee, 4 lines")
}
