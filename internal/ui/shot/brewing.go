package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// What the shots of these pages show.
const (
	shownBrewer = "moka"
	shownPowder = "instant"
	shownRecipe = "aeropress-15-225"
)

// brewingShots are the pages of the brewers and the recipes.
func brewingShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Brewing)
	add("brewing", p.Brewing(d.Head(), d.TheBrewing()))
	d.SeeThing(shownBrewer)
	add("brewer", p.Brewer(d.Head(), d.TheBrewer(), ""))
	d.First()
	add("brewers", p.Brewers(d.Head(), d.TheBrewers()))
	d.SeeThing(shownPowder)
	add("instant", p.Brewer(d.Head(), d.TheBrewer(), ""))
	d.SeeEveryRecipe()
	add("recipes", p.Recipes(d.Head(), d.TheRecipes(), 0))
	d.ChooseBrewer()
	add("choose-a-brewer", p.ChooseABrewer(d.Head(), d.TheChoice()))
	d.SeeRecipe(shownRecipe)
	add("recipe", p.Recipe(d.Head(), d.TheRecipe()))
}
