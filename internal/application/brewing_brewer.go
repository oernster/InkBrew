package application

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/things"
)

// BrewerPage is a brewer, a tool or instant coffee (FR-043). Said is what is told of it, sentence by
// sentence; Asides are told under labels of their own; None is said where nothing is told. Recipes are
// those of instant coffee, which stand on its page, Compared what they were made for and List the
// button to them. Cut is the button to the drawing of it cut open, empty where there is none.
type BrewerPage struct {
	BrewerShown
	Rows     []atlas.Row
	Said     []string
	Asides   []Passage
	None     string
	Figures  []BrewingFigure
	Recipes  []PowderLine
	Compared string
	Ways     []string
	Cut      string
	List     string
	Article  bool
}

// BrewingFigure is a value with its name and whose it is, empty for what the app itself says.
type BrewingFigure struct{ Name, Value, From string }

// PowderLine is a recipe of instant coffee. What its study does not give is empty.
type PowderLine struct{ Powder, Water, Ratio, Heat, Study string }

const (
	noBrewerWords = "No words about it are held."
	unsound       = "No sound measurement of its caffeine was found." // FR-043
	comparedAll   = "Each was made to compare brews in a laboratory, not for taste."
	toldInWords   = "told in words"
	fewRecipes    = 2 // each has a button of its own
)

// brewerShowing is the brewer whose page shows.
func (d *Desk) brewerShowing() *things.Thing {
	if at := d.page.Brewing; at.View != InstantCoffee {
		return d.Wares.One(at.Brewer)
	}
	return d.Wares.One(instant)
}

// TheBrewer is that page.
func (d *Desk) TheBrewer() BrewerPage {
	v := d.brewerShowing()
	out := BrewerPage{BrewerShown: d.brewerShownBy(v), Asides: d.brewerAsides(v), Figures: d.brewerFigures(v), Ways: d.brewerWays(v).Names(), Article: brewerArticle(v) != ""}
	out.Rows = append(out.Rows, atlas.Plain("Group", d.Groups.With(groups.Brewing, v.ID).Name))
	if since := d.brewerSince(v); since.Value != "" {
		out.Rows = append(out.Rows, since)
	}
	recipes := d.recipesFor(v.ID)
	if len(recipes) > 0 {
		out.Rows = append(out.Rows, atlas.Plain("Recipes", strconv.Itoa(len(recipes))))
	}
	for _, w := range v.Words {
		out.Said = append(out.Said, w.Sentences...)
	}
	if len(out.Said)+len(out.Asides) == 0 {
		out.None = noBrewerWords
	}
	if v.Mechanism != "" {
		out.Cut = "Cut open"
	}
	if v.ID == instant {
		out.Cut, out.Compared, out.List = "How it is dried", comparedAll, itsRecipes(recipes)
		for _, r := range recipes {
			who, _, _ := strings.Cut(sourceInBrief(r.From), " and others")
			out.Recipes = append(out.Recipes, PowderLine{Powder: r.Coffee, Water: r.Water, Ratio: ratioOf(r), Heat: r.Heat, Study: who + ", " + yearOf(r.From)})
		}
	}
	return out
}

// sinceWords say what a moment of a sort was to its brewer; "From" is said of any other.
var sinceWords = map[string]string{"patent filed": "Patent filed", "patent granted": "Patented", "sale": "On sale from"}

// brewerSince is when and where a brewer is from, as its record or else the first moment it names has it.
func (d *Desk) brewerSince(v *things.Thing) atlas.Row {
	label, date, place := "From", v.Date, v.Place
	for _, r := range v.See {
		if sort, id := r.Of(); sort == "moment" {
			m := d.Moments.One(id)
			land := m.Place
			if _, of, ok := strings.Cut(land, ", "); ok {
				land = of
			}
			label, date, place = cmp.Or(sinceWords[m.Sort], label), cmp.Or(date, sinceOf(m)), cmp.Or(place, land)
			break
		}
	}
	return atlas.Plain(label, joined(date, place))
}

// sinceOf is the year of a moment, with the words of its date where they say more than a day.
func sinceOf(m *moments.Moment) string {
	if unicode.IsDigit(rune(m.Date[0])) {
		return strconv.Itoa(m.Year)
	}
	return m.Date
}

// brewerAsides are what is told of a brewer under a label, with the printed words that give no figure.
func (d *Desk) brewerAsides(v *things.Thing) (out []Passage) {
	for _, a := range v.Also {
		out = append(out, Passage{a.Label, strings.Join(a.Words.Sentences, " ")})
	}
	for _, id := range v.Figures {
		if p := d.Wares.Printed.One(id); len(p.Figures) == 0 {
			out = append(out, Passage{sourceInBrief(p.From), strings.Join(p.Words, " ")})
		}
	}
	return out
}

// brewerFigures are the facts of a brewer with whose they are, else the figures printed of it; last what
// is missing of its caffeine.
func (d *Desk) brewerFigures(v *things.Thing) (out []BrewingFigure) {
	for _, f := range v.Facts {
		out = append(out, BrewingFigure{f.Name, f.Value, sourceInBrief(f.From)})
	}
	if len(out) == 0 {
		for _, id := range v.Figures {
			p := d.Wares.Printed.One(id)
			for _, f := range p.Figures {
				out = append(out, BrewingFigure{cmp.Or(figureNames[f.Name], f.Name), f.Value, sourceInBrief(p.From)})
			}
		}
	}
	for _, g := range d.Caffeine.Gaps.All() {
		if slices.Contains(g.See, told.Ref("thing/"+v.ID)) {
			out = append(out, BrewingFigure{Name: Caffeine.String(), Value: unsound})
		}
	}
	return out
}

// measuredAs is what the studies call the way a brewer brews with what its button calls the drink.
var measuredAs = map[string]struct{ method, drink string }{
	"cafetiere": {"cafetiere (hot)", "cafetière"}, "aeropress": {"AeroPress", "AeroPress"}, "v60": {"V60", "V60"},
	"dripmachine": {"filter machine", "filter machine"}, "coldbrewer": {"cold brew (steeped)", "cold brew"}, "colddrip": {"ice drip", "ice drip"},
	"semiauto": {"espresso", "espresso"}, "lever": {"espresso", "espresso"}, "cafemachine": {"espresso", "espresso"},
	"capsule": {"capsule espresso", "capsules"}, instant: {"instant", "instant coffee"},
}

// toCaffeine are some ways with that to the first study that measured the caffeine of what a brewer
// makes, where there is one.
func (d *Desk) toCaffeine(w atlas.Ways, brewer string) atlas.Ways {
	as := measuredAs[brewer]
	for _, v := range d.Caffeine.Values.All() {
		if v.Method == as.method {
			return w.To("Caffeine: "+as.drink+", measured", "", func() { d.SeeStudy(v.Study) })
		}
	}
	return w
}

// brewerWays are where the page of a brewer leads: its recipes, what its record names, the things whose
// records name it and its measured caffeine.
func (d *Desk) brewerWays(v *things.Thing) (w atlas.Ways) {
	recipes := d.recipesFor(v.ID)
	switch {
	case v.ID == instant: // its page has them and the button to them
	case len(recipes) > fewRecipes:
		w = w.To(itsRecipes(recipes), "", func() { d.SeeRecipesOf(v.ID) })
	default:
		for _, r := range recipes {
			w = w.To("Recipe: "+cmp.Or(amountsOf(r), toldInWords), recipeNamed(r), func() { d.SeeRecipe(r.ID) })
		}
	}
	to := slices.Clone(v.See)
	for _, o := range d.Wares.All() {
		if back := told.Ref("thing/" + o.ID); slices.Contains(o.See, told.Ref("thing/"+v.ID)) && !slices.Contains(to, back) {
			to = append(to, back)
		}
	}
	for _, r := range to {
		w = w.To(d.refSorted(r), "", func() { d.SeeRef(r) })
	}
	return d.toCaffeine(w, v.ID)
}

// itsRecipes is the button to the recipes of one brewer.
func itsRecipes(of []*things.Recipe) string { return "Its " + brewCount(len(of), "recipe") }

// SeeItsRecipes lists those of the brewer showing.
func (d *Desk) SeeItsRecipes() { d.SeeRecipesOf(d.brewerShowing().ID) }

// refSorts are what a page that a record names is, by the sort of the name.
var refSorts = map[string]string{"person": "Person", "moment": "Moment", "custom": "Custom", "subject": "Science"}

// refSorted is the name of such a page after the word for what it is.
func (d *Desk) refSorted(r told.Ref) string {
	sort, id := r.Of()
	word := refSorts[sort]
	if sort == "thing" {
		word = thingSorted(d.Wares.One(id))
	}
	return word + ": " + d.RefName(r)
}

// thingSorted is the word for what a thing is.
func thingSorted(v *things.Thing) string {
	switch v.Sort {
	case things.Brewer:
		return "Brewer"
	case things.Tool:
		return "Tool"
	case things.Grinder:
		return "Grinder"
	}
	return "Drink"
}

// brewerTold is all the words of a brewer, those under a label too.
func brewerTold(v *things.Thing) []cited.Words {
	out := slices.Clone(v.Words)
	for _, a := range v.Also {
		out = append(out, a.Words)
	}
	return out
}

// brewerArticle is the title of the article about a brewer; empty for none.
func brewerArticle(v *things.Thing) string { return credits.Article(v.Title, brewerTold(v)) }

// CutBrewer shows the brewer cut open.
func (d *Desk) CutBrewer() { d.SeeMechanism(d.brewerShowing().Mechanism) }

// FollowBrewing shows where a way of the page of a brewer or of a recipe leads.
func (d *Desk) FollowBrewing(at int) {
	if d.page.Brewing.View == OneRecipe {
		d.recipeWays(d.recipeShowing())[at].See()
		return
	}
	d.brewerWays(d.brewerShowing())[at].See()
}
