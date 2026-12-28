package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// brewingPainter draws the pages of the brewers and the recipes. page is that of the list of the
// recipes, says what came of asking for an article.
type brewingPainter interface {
	Brewing(h worded.Head, of application.BrewingPage) atlas.Drawn
	Brewers(h worded.Head, of application.BrewersPage) atlas.Drawn
	Brewer(h worded.Head, of application.BrewerPage, says string) atlas.Drawn
	Recipes(h worded.Head, of application.RecipesPage, page int) atlas.Drawn
	ChooseABrewer(h worded.Head, of application.ChoicePage) atlas.Drawn
	Recipe(h worded.Head, of application.RecipePage) atlas.Drawn
}

func (a *pages) brewing(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.BrewingShows() {
	case application.BrewersOfAWay:
		return p.Brewers(h, a.desk.TheBrewers())
	case application.OneBrewer, application.InstantCoffee:
		return p.Brewer(h, a.desk.TheBrewer(), says)
	case application.AllRecipes:
		return p.Recipes(h, a.desk.TheRecipes(), a.view.page)
	case application.ChooseABrewer:
		return p.ChooseABrewer(h, a.desk.TheChoice())
	case application.OneRecipe:
		return p.Recipe(h, a.desk.TheRecipe())
	}
	return p.Brewing(h, a.desk.TheBrewing())
}

// brewingTap answers a tap on one of them. Every page it leads to is seen from its start.
func (a *pages) brewingTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.view = view{}
	switch s.Act {
	case paint.SeeWay:
		a.desk.OpenWay(s.At)
	case paint.SeeAllRecipes:
		a.desk.SeeEveryRecipe()
	case paint.SeeBrewer:
		a.desk.OpenBrewer(s.At)
	case paint.SeeAllWays:
		a.desk.SeeWays()
	case paint.SeeWayRecipes:
		a.desk.SeeRecipesOfTheWay()
	case paint.SeeItsRecipes:
		a.desk.SeeItsRecipes()
	case paint.CutBrewer:
		a.desk.CutBrewer()
	case paint.FollowBrewing:
		a.desk.FollowBrewing(s.At)
	case paint.HotOrCold:
		a.desk.ShowRecipes(s.At)
	case paint.ChooseBrewer:
		a.desk.ChooseBrewer()
	case paint.SeeRecipe:
		a.desk.OpenRecipe(s.At)
	case paint.ChooseRecipes:
		a.desk.ChooseRecipesOf(s.At)
	case paint.WorkWithRatio:
		a.desk.WorkWithTheRatio()
	}
}
