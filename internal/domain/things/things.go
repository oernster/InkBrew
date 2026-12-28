// Package things is what coffee is made with and what is made of it: grinders, brewers and drinks, with
// the recipes of each as their sources give them.
package things

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// Sort is what a thing is.
type Sort string

// The sorts there are: what is worked with, the hot drinks, then the cold.
const (
	Brewer  Sort = "brewer"
	Tool    Sort = "tool"
	Grinder Sort = "grinder"
	Part    Sort = "part" // of a grinder
	Plain   Sort = "hot"  // coffee alone
	Milk    Sort = "milk"
	Spirit  Sort = "spirit"
	Steeped Sort = "steeped" // brewed cold
	Cooled  Sort = "cooled"  // iced or mixed cold
)

// Sorts are all of them.
var Sorts = []Sort{Brewer, Tool, Grinder, Part, Plain, Milk, Spirit, Steeped, Cooled}

// Fill is what a part of a cup is drawn as.
type Fill string

// The fills there are.
const (
	OfCoffee   Fill = "coffee"
	OfEspresso Fill = "espresso"
	OfFoam     Fill = "foam"
	OfMilk     Fill = "milk"
)

// Fills are all of them.
var Fills = []Fill{OfCoffee, OfEspresso, OfFoam, OfMilk}

// Share is a part of a cup from the foot up: how much of it there is beside
// the others, in any one unit; 0 where its source gives a layer and no amount, which Note then says.
type Share struct {
	Name  string
	Fill  Fill
	Share float64
	Note  string
}

// Cup is a drink's proportions. Basis is the ID of the recipe or the figures that give them;
// Millilitres how much the source says it holds, 0 where it does not.
type Cup struct {
	Basis       string
	Millilitres float64
	Parts       []Share
}

// Thing is one of them. Drink says it is one as well as what makes it. Short is its name where there is
// little room; Own its own name in a language; Called other names. Mechanism is the ID of the drawing of
// it cut open. Shortened, nil for none, comes before the other words. See names other pages, as "moment/coffee-capsule". Steps are how a drink is put together where no recipe says it.
type Thing struct {
	ID           string
	Sort         Sort
	Drink        bool
	Title, Short string
	Own          string
	Called       []string
	Place, Date  string
	Words        []cited.Words
	Shortened    *told.Shortened
	Also         []told.Aside
	Photographs  []string
	Recipes      []string
	Figures      []string
	Facts        []told.Fact
	Mechanism    string
	See          []told.Ref
	Steps        []string
	Cup          *Cup
}

// Named is its shorter name, where it has one.
func (t *Thing) Named() string {
	if t.Short != "" {
		return t.Short
	}
	return t.Title
}

// Timed is a recipe's time for a degree of roast, with what it made.
type Timed struct{ Name, Time, Made string }

// Recipe is one as its source gives it. Of is the ID of the thing it is for, empty for two of none.
// Grams of coffee and Millilitres of water are 0 where the source gives none. Unclear is what the source
// does not say. MadeFor is where it is from, which says what it was made for; Words are the source's own.
type Recipe struct {
	ID, Of, Title      string
	Cold               bool
	Coffee, Water      string
	Grams, Millilitres float64
	Heat, Time         string
	Figures            []told.Figure
	ByRoast            []Timed
	Take, Steps        []string
	Unclear            string
	Words              []string
	MadeFor            string
	From               cited.Source
}

// What a recipe is from.
const (
	FromBook    = "book"
	FromCookery = "cookery"
	FromNavy    = "navy"
	FromStudy   = "study" // made to compare brews, not for taste
	FromWiki    = "wiki"
)

// Made are all of them.
var Made = []string{FromBook, FromCookery, FromNavy, FromStudy, FromWiki}

// Weighed says that a recipe gives both its coffee and its water, so that it has a ratio.
func (r *Recipe) Weighed() bool { return r.Grams > 0 && r.Millilitres > 0 }

// Printed are figures of a thing with the words they stand in.
type Printed struct {
	ID, Of  string
	Figures []told.Figure
	Words   []string
	From    cited.Source
}

// List is the things with the recipes and the printed figures.
type List struct {
	*keyed.List[Thing]
	Recipes *keyed.List[Recipe]
	Printed *keyed.List[Printed]
}

// New is a list of things.
func New(all []Thing, recipes []Recipe, printed []Printed) *List {
	return &List{
		List: keyed.New(all, func(t *Thing) string { return t.ID }), Recipes: keyed.New(recipes, func(r *Recipe) string { return r.ID }),
		Printed: keyed.New(printed, func(p *Printed) string { return p.ID }),
	}
}

// Of are the things of some sorts.
func (l *List) Of(sorts ...Sort) []*Thing {
	return l.Where(func(t *Thing) bool {
		for _, s := range sorts {
			if t.Sort == s {
				return true
			}
		}
		return false
	})
}

// Making are the recipes for a thing, in their order.
func (l *List) Making(id string) []*Recipe {
	return l.Recipes.Where(func(r *Recipe) bool { return r.Of == id })
}
