package fit

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/infrastructure/packed"
	"inkbrew/internal/ui/paint"
)

const brewParts = 4 // the brewers and the recipes are cut into, done at once

// asks are the places of a page that ask for an act.
func asks(d atlas.Drawn, act atlas.Act) (at []int) {
	for _, s := range d.Spots {
		if s.Act == act {
			at = append(at, s.At)
		}
	}
	return at
}

// all holds a page to a place for each of so many.
func (r rig) all(what string, d atlas.Drawn, act atlas.Act, n int) {
	if at := asks(d, act); len(at) != n || n > 0 && at[n-1] != n-1 {
		r.Errorf("%s: %d of %d can be reached", what, len(at), n)
	}
}

// named holds the ways of a page to a name each of its own.
func (r rig) named(what string, ways []string) {
	seen := map[string]bool{"": true}
	for _, w := range ways {
		if seen[w] {
			r.Errorf("%s: a way is called %q, as another is or not at all", what, w)
		}
		seen[w] = true
	}
}

// FR-042: the page of the groups and those of every group hold their words; each group and each brewer
// answers a tap.
func TestBrewingFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Brewing)
		page := r.TheBrewing()
		d := r.p.Brewing(r.Head(), page)
		r.Fits("brewing", d)
		r.Boxes("brewing", d)
		r.all("brewing", d, paint.SeeWay, len(page.Tiles))
		for i, way := range page.Tiles {
			r.OpenWay(i)
			of := r.TheBrewers()
			d := r.p.Brewers(r.Head(), of)
			r.Fits(way.Name, d)
			r.Boxes(way.Name, d)
			r.Letters(way.Name, fmt.Sprint(way.Name, way.Line, of.Groups, of.Tiles))
			r.all(way.Name, d, paint.SeeBrewer, len(of.Tiles))
			r.SeeWays()
		}
	})
}

// eachBrewer shows every brewer and every tool of one part of them.
func (r rig) eachBrewer(part int, test func(name string)) {
	n := 0
	for _, g := range r.Groups.Of(groups.Brewing) {
		for _, id := range g.Members {
			if n++; n%brewParts == part {
				r.SeeThing(id)
				test(id)
			}
		}
	}
}

// FR-043, FR-048, FR-020: the page of every brewer holds its words and leads wherever it says. None has
// an empty box, whether a photograph of it is held or not.
func TestEveryBrewerFits(t *testing.T) {
	parted(t, brewParts, func(r rig, part int) {
		n := part
		r.eachBrewer(part, func(name string) {
			of := r.TheBrewer()
			d := r.p.Brewer(r.Head(), of, atlaskit.Coming[n%len(atlaskit.Coming)])
			n++
			r.Fits(name, d)
			r.Boxes(name, d)
			r.Letters(name, fmt.Sprint(of.Rows, of.Said, of.Asides, of.Figures, of.Ways))
			r.all(name, d, paint.FollowBrewing, len(of.Ways))
			r.named(name, of.Ways)
			if of.Photograph == "" {
				return
			}
			if _, err := packed.Picture(of.Photograph, false); err != nil {
				r.Errorf("%s: %v", name, err)
			}
		})
	})
}

// FR-046, FR-048: every page of the list of the recipes, hot and cold, holds its words; each recipe
// stands on one of them once. So do the lists of each brewer that can be chosen.
func TestTheRecipesFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeEveryRecipe()
		listed := 0
		pages := func(what string) {
			of := r.TheRecipes()
			seen := map[int]int{}
			r.EachPage(what, func(page int) atlas.Drawn {
				d := r.p.Recipes(r.Head(), of, page)
				r.Boxes(what, d)
				for _, at := range asks(d, paint.SeeRecipe) {
					seen[at]++
				}
				return d
			})
			for i, l := range of.Lines {
				r.Letters(what, fmt.Sprint(l))
				if seen[i] != 1 {
					r.Errorf("%s: %s stands there %d times", what, l.Name, seen[i])
				}
			}
			listed += len(of.Lines)
		}
		for _, tab := range r.TheRecipes().Tabs {
			r.ShowRecipes(tab.At)
			pages(tab.Name)
		}
		if n := len(r.Wares.Recipes.All()); listed != n {
			r.Errorf("%d of %d recipes are listed", listed, n)
		}
		r.ChooseBrewer()
		of := r.TheChoice()
		d := r.p.ChooseABrewer(r.Head(), of)
		r.Fits("the choice of a brewer", d)
		n := 0
		for _, g := range of.Groups {
			for _, o := range g.Of {
				n++
				r.ChooseRecipesOf(o.At)
				pages("the recipes of " + o.Name)
			}
		}
		r.all("the choice of a brewer", d, paint.ChooseRecipes, n)
	})
}

// FR-047: the page of every recipe holds its amounts, its steps or its words and leads wherever it says.
func TestEveryRecipeFits(t *testing.T) {
	parted(t, brewParts, func(r rig, part int) {
		for i, recipe := range r.Wares.Recipes.All() {
			if i%brewParts != part {
				continue
			}
			r.SeeRecipe(recipe.ID)
			of := r.TheRecipe()
			d := r.p.Recipe(r.Head(), of)
			r.Fits(recipe.ID, d)
			r.Boxes(recipe.ID, d)
			r.Letters(recipe.ID, fmt.Sprint(of.Boxes, of.Rows, strings.Join(of.Takes, ""), strings.Join(of.Steps, ""), of.Words, of.Notes, of.More))
			r.all(recipe.ID, d, paint.FollowBrewing, len(of.Ways))
			r.named(recipe.ID, of.Ways)
		}
	})
}
