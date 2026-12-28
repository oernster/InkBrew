package application

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

// RecipesPage is the list of the recipes, hot or cold (FR-046). Tabs are the two with how many each
// has; one with none is left out. Heads name the columns. Chosen is the place of the recipe last looked at.
type RecipesPage struct {
	Tabs   []atlas.Option
	Lines  []RecipeLine
	Chosen int
}

// RecipeLine is one of them: its brewer or its drink, where it is from and what it gives of each of
// RecipeColumns.
type RecipeLine struct {
	Name, From string
	Cells      [recipeColumns]RecipeCell
}

// RecipeCell is a value of a recipe. Aside is one that stands for what is not given in figures. One with
// no words at all leaves its room to the cell before it.
type RecipeCell struct {
	Words string
	Aside bool
}

// The columns of the list between the name of a recipe and where it is from.
const (
	coffeeColumn = iota
	waterColumn
	ratioColumn
	heatColumn
	timeColumn
	recipeColumns
)

// RecipeColumns are their names.
var RecipeColumns = [recipeColumns]string{"Coffee", "Water", "Ratio", "Heat", "Time"}

// The tabs of the list.
const (
	hotTab = iota
	coldTab
)

// inWords stands for the amounts of a recipe that has none in figures.
const inWords = "amounts " + toldInWords

// recipesFor are the recipes of a thing or of the things of a group, all of them for none, in the
// order of the data.
func (d *Desk) recipesFor(only string) []*things.Recipe {
	of := []string{only}
	if g := d.Groups.One(only); g != nil {
		of = g.Members
	}
	var named []string
	for _, id := range of {
		if v := d.Wares.One(id); v != nil {
			named = append(named, v.Recipes...)
		}
	}
	return d.Wares.Recipes.Where(func(r *things.Recipe) bool {
		return only == "" || slices.Contains(named, r.ID) || r.Of != "" && slices.Contains(of, r.Of)
	})
}

// sortedRecipes are those of some that are hot or that are cold, by name.
func sortedRecipes(of []*things.Recipe, cold bool) (out []*things.Recipe) {
	for _, r := range of {
		if r.Cold == cold {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b *things.Recipe) int {
		return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return out
}

// recipesListed are the lines of the list: those of the other tab where the one chosen has none.
func (d *Desk) recipesListed() (hot, cold, shown []*things.Recipe) {
	at := d.page.Brewing
	of := d.recipesFor(at.Only)
	hot, cold = sortedRecipes(of, false), sortedRecipes(of, true)
	if at.Cold && len(cold) > 0 || len(hot) == 0 {
		return hot, cold, cold
	}
	return hot, cold, hot
}

// TheRecipes is the list.
func (d *Desk) TheRecipes() RecipesPage {
	hot, cold, shown := d.recipesListed()
	var out RecipesPage
	for i, of := range [][]*things.Recipe{hotTab: hot, coldTab: cold} {
		if len(of) > 0 {
			out.Tabs = append(out.Tabs, atlas.Option{Name: [...]string{hotTab: "Hot", coldTab: "Cold"}[i], Count: len(of), On: of[0] == shown[0], At: i})
		}
	}
	for i, r := range shown {
		out.Lines = append(out.Lines, lineOf(r))
		if r.ID == d.page.Brewing.Recipe {
			out.Chosen = i
		}
	}
	return out
}

// lineOf is a recipe as the list has it.
func lineOf(r *things.Recipe) RecipeLine {
	out := RecipeLine{Name: r.Title, From: recipeFrom(r)}
	coffee := r.Coffee
	if p := powderOf(r); p != "" {
		coffee = p + " of powder"
	}
	for i, words := range [recipeColumns]string{coffee, r.Water, ratioOf(r), r.Heat, wholeTime(r)} {
		if out.Cells[i].Words = words; words == "" {
			out.Cells[i] = RecipeCell{NotGiven, true}
		}
	}
	if r.MadeFor == things.FromNavy { // cups, pounds and gallons have no ratio and need its room
		out.Cells[ratioColumn] = RecipeCell{}
	}
	if coffee == "" && r.Water == "" {
		for i := range out.Cells {
			if out.Cells[i].Aside {
				out.Cells[i] = RecipeCell{}
			}
		}
		out.Cells[coffeeColumn] = RecipeCell{inWords, true}
	}
	return out
}

// powderOf is how much powder a recipe of one takes that its study does not call coffee.
func powderOf(r *things.Recipe) string {
	if r.Coffee == "" {
		for _, f := range r.Figures {
			if f.Name == "Powder" {
				return f.Value
			}
		}
	}
	return ""
}

// ratioOf is a recipe's coffee to its water, a millilitre taken for a gram; empty where it does not give
// both.
func ratioOf(r *things.Recipe) string {
	if !r.Weighed() {
		return ""
	}
	return fmt.Sprintf("1:%.3g", r.Millilitres/r.Grams)
}

var seconds = regexp.MustCompile(`\d+`)

// wholeTime is a recipe's time in one: where it is of several parts, those of each roast together, from
// the shortest to the longest.
func wholeTime(r *things.Recipe) string {
	if !strings.Contains(r.Time, "then") && !strings.Contains(r.Time, "+") {
		return r.Time
	}
	var least, most int
	for i, by := range r.ByRoast {
		all := 0
		for _, part := range seconds.FindAllString(by.Time, -1) {
			n, _ := strconv.Atoi(part) // digits alone
			all += n
		}
		if i == 0 {
			least = all
		}
		least, most = min(least, all), max(most, all)
	}
	return fmt.Sprintf("%d to %d s", least, most)
}

// OpenRecipe shows the recipe in a place of the list; ShowRecipes the hot ones or the cold.
func (d *Desk) OpenRecipe(at int) {
	_, _, shown := d.recipesListed()
	d.SeeRecipe(shown[at].ID)
}

func (d *Desk) ShowRecipes(tab int) { d.page.Brewing.Cold = tab == coldTab }

// SeeEveryRecipe lists all of them; ChooseBrewer asks whose are to be listed.
func (d *Desk) SeeEveryRecipe() { d.SeeRecipesOf("") }
func (d *Desk) ChooseBrewer()   { d.page.Brewing.View = ChooseABrewer }

// ChoicePage is the choice of whose recipes are listed: everybody's or those of one brewer or drink. All
// is the button to the first and Every says that it is what is chosen.
type ChoicePage struct {
	All    string
	Every  bool
	Groups []BrewerChoice
}

// BrewerChoice is some of them under a heading.
type BrewerChoice struct {
	Title string
	Of    []atlas.Option
}

// TheChoice is that page.
func (d *Desk) TheChoice() ChoicePage {
	only := d.page.Brewing.Only
	out := ChoicePage{All: fmt.Sprintf("All %d recipes", len(d.Wares.Recipes.All())), Every: only == "", Groups: []BrewerChoice{{Title: "A brewer"}, {Title: "A drink"}}}
	for i, v := range d.choices() {
		g := &out.Groups[0]
		if v.Drink {
			g = &out.Groups[1]
		}
		g.Of = append(g.Of, atlas.Option{Name: v.Named(), Count: len(d.recipesFor(v.ID)), On: v.ID == only, At: i})
	}
	return out
}

// choices are the brewers with a recipe in the order of their groups, then the drinks.
func (d *Desk) choices() (out []*things.Thing) {
	add := func(v *things.Thing) {
		if len(d.recipesFor(v.ID)) > 0 {
			out = append(out, v)
		}
	}
	for _, g := range d.Groups.Of(groups.Brewing) {
		for _, id := range g.Members {
			add(d.Wares.One(id))
		}
	}
	for _, v := range d.Wares.Where(func(v *things.Thing) bool { return v.Drink }) {
		add(v)
	}
	return out
}

// ChooseRecipesOf lists the recipes of the thing in a place among the choices.
func (d *Desk) ChooseRecipesOf(at int) { d.SeeRecipesOf(d.choices()[at].ID) }
