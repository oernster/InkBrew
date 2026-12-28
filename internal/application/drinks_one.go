package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/things"
)

// DrinkPage is the page of one drink (FR-052). Told are its words, sentence by sentence, Beside those its
// printed figures stand in and Also what is told under a label of its own. Cup is nil where no source
// gives its proportions; Others is what FR-053 has every page with some say, empty for the rest. Steps
// are how it is put together, where they are drawn.
type DrinkPage struct {
	Shown        []DrinkShown
	Facts        []atlas.Row
	Told, Beside []string
	Also         []Passage
	Cup          *DrinkCup
	Others       string
	Steps        []string
	Ways         []string
	Credit       string
}

// DrinkShown is a photograph by its ID with what is on it, empty where that is the drink itself.
type DrinkShown struct{ ID, Caption string }

// DrinkCup is a cup filled by the proportions of a source: its parts from the foot up. Drawn says for how
// much, empty where the source does not.
type DrinkCup struct {
	Drawn string
	Parts []DrinkShare
}

// DrinkShare is a part of it. Share is how much of it there is beside the others; 0 for a layer whose amount the source
// does not give.
type DrinkShare struct {
	Name, Note string
	Fill       things.Fill
	Share      float64
}

// TheDrink is that page.
func (d *Desk) TheDrink() DrinkPage {
	v := d.Wares.One(d.page.drinksAt(d.page.Subject).Drink)
	shown := d.drinkShown(v)
	of := DrinkPage{Facts: d.drinkFacts(v), Steps: v.Steps, Ways: d.drinkWays(v).Names()}
	for _, p := range shown {
		s := DrinkShown{ID: p.ID}
		if len(shown) > 1 {
			s.Caption = p.Shows
		}
		of.Shown = append(of.Shown, s)
	}
	of.Told, of.Beside = d.drinkTold(v)
	for _, a := range v.Also {
		of.Also = append(of.Also, Passage{a.Label, strings.Join(a.Words.Sentences, " ")})
	}
	if v.Cup != nil {
		of.Cup = &DrinkCup{}
		if v.Cup.Millilitres > 0 {
			of.Cup.Drawn = fmt.Sprintf("Drawn for %g ml.", v.Cup.Millilitres)
		}
		for _, s := range v.Cup.Parts {
			of.Cup.Parts = append(of.Cup.Parts, DrinkShare{Name: s.Name, Note: s.Note, Fill: s.Fill, Share: s.Share})
		}
	}
	if len(v.Figures) > 0 {
		of.Others = others
	}
	of.Credit = d.drinkCredit(v, shown)
	return of
}

// drinkShown are the photographs of a drink: its own; with it that of the custom it leads to, where the
// page draws how it is put together.
func (d *Desk) drinkShown(v *things.Thing) (out []*gallery.Photograph) {
	if own := d.Gallery.Held(v.Photographs); len(own) > 0 {
		out = append(out, own[0])
	}
	for _, c := range d.customOf(v) {
		out = append(out, d.Gallery.Held(c.Photographs)...)
	}
	return out
}

// drinkFacts are the drink's names, its group, what it begins with, where it is from and the figures its
// sources print, each only where there is one. What the cup is drawn by stands in the cup.
func (d *Desk) drinkFacts(v *things.Thing) (rows []atlas.Row) {
	add := func(label, value string) {
		if value != "" {
			rows = append(rows, atlas.Plain(label, value))
		}
	}
	_, on := drinksOf(d.page.Subject)
	add("Also called", joined(append([]string{v.Own}, v.Called...)...))
	add("Group", lowered(d.Groups.With(on, v.ID).Name))
	switch with := d.linked(v); {
	case len(with) > 0:
		add("Begins with", with[0].Named())
	case v.Cup != nil:
		add("Begins with", v.Cup.Parts[0].Name)
	}
	add("From", v.Place)
	add("Since", v.Date)
	for _, p := range d.figured(v) {
		if v.Cup != nil && p.ID == v.Cup.Basis {
			continue
		}
		for _, f := range p.Figures {
			add(f.Name, f.Value)
		}
	}
	return rows
}

// drinkTold are the sentences of a drink, each once: its own, then those its figures stand in and those of
// the custom that tells how it is put together. Where a cup is drawn, the sentence it is drawn by comes
// before all and those of other figures stand beside the rest.
func (d *Desk) drinkTold(v *things.Thing) (words, beside []string) {
	said := map[string]bool{}
	add := func(to *[]string, some ...string) {
		for _, s := range some {
			if !said[s] {
				said[s] = true
				*to = append(*to, s)
			}
		}
	}
	for _, p := range d.figured(v) {
		if v.Cup != nil && p.ID == v.Cup.Basis {
			add(&words, p.Words...)
		}
	}
	if v.Shortened != nil {
		add(&words, v.Shortened.Words.Sentences...)
	}
	for _, w := range v.Words {
		add(&words, w.Sentences...)
	}
	for _, p := range d.figured(v) {
		if v.Cup == nil {
			add(&words, p.Words...)
		}
		add(&beside, p.Words...)
	}
	for _, c := range d.customOf(v) {
		for _, w := range c.Words {
			add(&words, w.Sentences...)
		}
	}
	if len(words)+len(v.Also) == 0 {
		words = []string{wordless}
	}
	return words, beside
}

// drinkWays lead to the drink's recipes and to the pages its record names.
func (d *Desk) drinkWays(v *things.Thing) (w atlas.Ways) {
	switch all := v.Recipes; len(all) {
	case 0:
	case 1:
		w = w.To("Its recipe", "", func() { d.SeeRecipe(all[0]) })
	default:
		w = w.To(fmt.Sprintf("Its %d recipes", len(all)), "", func() { d.SeeRecipesOf(d.Wares.Recipes.One(all[0]).Of) })
	}
	return d.refWays(w, v.See)
}

// refWays are w with a way to the page of each of some records.
func (d *Desk) refWays(w atlas.Ways, some []told.Ref) atlas.Ways {
	for _, r := range some {
		w = d.refWay(w, r)
	}
	return w
}

// SeeDrinkWay goes the way in place i of those of the drink showing.
func (d *Desk) SeeDrinkWay(i int) {
	d.drinkWays(d.Wares.One(d.page.drinksAt(d.page.Subject).Drink))[i].See()
}

// drinkCredit names the sources of the words, whoever took the photographs and the drawing, where there
// is one.
func (d *Desk) drinkCredit(v *things.Thing, shown []*gallery.Photograph) string {
	var out []string
	if line := credits.Line(d.saidOf(v)); line != "" {
		out = append(out, "Words: "+line+".")
	}
	switch len(shown) {
	case 0:
	case 1:
		out = append(out, credits.Shared(photographed(shown[0])))
	default:
		var all []string
		for _, p := range shown {
			one := credits.Shared(photographed(p))
			all = append(all, strings.TrimSuffix(one[strings.Index(one, ": ")+len(": "):], "."))
		}
		out = append(out, "Photographs: "+strings.Join(all, "; ")+".")
	}
	if v.Cup != nil || len(v.Steps) > 0 {
		out = append(out, drawnHere)
	}
	return strings.Join(out, " ")
}
