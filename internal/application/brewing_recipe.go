package application

import (
	"cmp"
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/laboratory"
	"inkbrew/internal/domain/things"
)

// RecipePage is one recipe (FR-047). Boxes are its amounts, large; Photograph the ID of what shows its
// brewer or its drink, empty for none; Rows its other figures. Then come what it takes, its steps and the
// words of its source, each empty where there is none, under the headings that say whose words they
// are. Notes say what it was made for and what its source does not say; More is said where there is
// room. Ratio says that the laboratory can be set to it.
type RecipePage struct {
	Boxes, Rows           []atlas.Row
	Photograph            string
	Takes, Steps          []string
	StepsAre, Words, Says string
	Notes, More           string
	Ways                  []string
	Ratio                 bool
}

// recipeSource is what a page says of where a recipe is from: in the list, of what it was made for and
// over its steps and its words.
type recipeSource struct{ from, note, steps, words string }

var recipeSources = map[string]recipeSource{
	things.FromStudy:   {"a laboratory", "It was made to compare brews, not for taste.", "The steps, worded from the study", "In the words of the study"},
	things.FromNavy:    {"a navy's galley", "It was made for the galley of a navy.", "The steps, worded from the navy's book", "In the words of the navy's book"},
	things.FromCookery: {"a cookery book", "It is from a cookery book.", "The steps, worded from the cookery book", "In the words of the cookery book"},
	things.FromBook:    {"a book of ", "It is from a book about coffee.", "The steps, worded from the book", "In the words of the book"},
	things.FromWiki:    {"Wikipedia", "It is from Wikipedia.", "The steps, worded from Wikipedia", "In the words of Wikipedia"},
}

// recipeFrom is where a recipe is from in a few words.
func recipeFrom(r *things.Recipe) string {
	from := recipeSources[r.MadeFor].from
	if r.MadeFor == things.FromBook {
		from += yearOf(r.From)
	}
	return from
}

// amountsOf are a recipe's coffee and its water; empty where it gives neither in figures.
func amountsOf(r *things.Recipe) string {
	coffee := cmp.Or(r.Coffee, powderOf(r))
	if coffee == "" || r.Water == "" {
		return coffee + r.Water
	}
	return coffee + " and " + r.Water
}

// recipeNamed tells a recipe from the others of its brewer: by its amounts, else by where it is from.
func recipeNamed(r *things.Recipe) string {
	return r.Title + ", " + cmp.Or(amountsOf(r), recipeFrom(r))
}

// recipeShowing is the recipe whose page shows.
func (d *Desk) recipeShowing() *things.Recipe { return d.Wares.Recipes.One(d.page.Brewing.Recipe) }

// TheRecipe is that page.
func (d *Desk) TheRecipe() RecipePage {
	r := d.recipeShowing()
	from := recipeSources[r.MadeFor]
	listed := len(r.Take) > 0 && r.MadeFor != things.FromStudy
	out := RecipePage{Boxes: recipeBoxes(r, listed), Rows: recipeRows(r, listed), Notes: from.note, Ways: d.recipeWays(r).Names(), Ratio: toTheRatio(r)}
	if v := d.Wares.One(r.Of); v != nil {
		out.Photograph = d.brewerShownBy(v).Photograph
	}
	if listed {
		out.Takes = r.Take
	}
	switch {
	case len(r.Steps) > 0:
		out.Steps, out.StepsAre = r.Steps, from.steps
	case len(out.Takes) == 0 && len(r.Words) > 0:
		out.Says, out.Words = from.words, strings.Join(r.Words, " ")
	case len(out.Takes) == 0:
		out.Notes += " Its source gives the amounts alone."
	}
	if r.Unclear != "" {
		out.Notes += " " + r.Unclear
	}
	out.More = recipeMore(r)
	return out
}

// recipeBoxes are the amounts of a recipe. One that lists what it takes has all that it gives there, so
// that nothing of it is said to be missing.
func recipeBoxes(r *things.Recipe, listed bool) (out []atlas.Row) {
	if amountsOf(r) == "" && r.Heat == "" {
		return nil
	}
	add := func(name, value string, must bool) {
		if value != "" || must && !listed {
			out = append(out, atlas.Plain(name, cmp.Or(value, NotGiven)))
		}
	}
	if p := powderOf(r); p != "" {
		add("Powder", p, true)
	} else {
		add("Coffee", r.Coffee, true)
	}
	add("Water", r.Water, true)
	add("Ratio", ratioOf(r), false)
	heat := "Heat"
	if r.Water != "" && !r.Cold {
		heat = "Heat of water"
	}
	add(heat, r.Heat, true)
	return out
}

// figureNames are what the pages call a figure where its source's word would say too little or would be
// taken for the yield of the laboratory.
var figureNames = map[string]string{"Press": "Press for", "Yield": madeRow, "Drink made": madeRow}

const (
	madeRow  = "Drink made"
	grindRow = "Grind"
	timeRow  = "Time"
)

// recipeRows are the other figures of a recipe, its time before how the coffee is ground and what it made.
func recipeRows(r *things.Recipe, listed bool) (out []atlas.Row) {
	timed := false
	time := func() {
		if !timed && (r.Time != "" || !listed) && (r.Time != "" || amountsOf(r) != "") {
			out = append(out, atlas.Plain(timeRow, cmp.Or(r.Time, NotGiven)))
		}
		timed = true
	}
	if !listed {
		for i, f := range r.Figures {
			name := cmp.Or(figureNames[f.Name], f.Name)
			switch {
			case name == grindRow || name == madeRow:
				time()
			case name == "Wait" && i > 0 && r.Figures[i-1].Name == "First water":
				name = "Then wait"
			case name == "Powder" && r.Coffee == "":
				continue
			}
			out = append(out, atlas.Plain(name, f.Value))
		}
	}
	time()
	return out
}

// recipeMore says where in its study the figures of three roasts stand and that a ratio is worked out.
func recipeMore(r *things.Recipe) string {
	var out []string
	if n := len(r.ByRoast); n > 0 {
		of := "Time and drink made"
		if r.Heat != "" {
			of = "Heat, time and drink made"
		}
		out = append(out, fmt.Sprintf("%s: the study's Table 1, for %s roasts.", of, brewNumber(n)))
	}
	if r.Weighed() {
		out = append(out, "The ratio is worked out.")
	}
	return strings.Join(out, " ")
}

// recipeWays are where the page of a recipe leads: its brewer or its drink, that cut open and its
// measured caffeine.
func (d *Desk) recipeWays(r *things.Recipe) (w atlas.Ways) {
	v := d.Wares.One(r.Of)
	if v == nil {
		return nil
	}
	w = w.To(thingSorted(v)+": "+v.Named(), "", func() { d.SeeThing(v.ID) })
	if v.Mechanism != "" {
		name := v.Named() + ", cut open"
		if v.ID == instant {
			name = "How it is dried"
		}
		w = w.To(name, "", func() { d.SeeMechanism(v.Mechanism) })
	}
	return d.toCaffeine(w, v.ID)
}

// toTheRatio says that a recipe gives both amounts within the limits of the experiment.
func toTheRatio(r *things.Recipe) bool {
	return r.Weighed() && laboratory.CoffeeTenths.Has(laboratory.CoffeeTenths.Of(r.Grams)) && laboratory.WaterTenths.Has(laboratory.WaterTenths.Of(r.Millilitres))
}

// WorkWithTheRatio sets the experiment to the recipe showing and shows it.
func (d *Desk) WorkWithTheRatio() { d.SeeRecipeInTheLaboratory(d.page.Brewing.Recipe) }
