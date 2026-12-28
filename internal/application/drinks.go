package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

// DrinksView is a page of the hot drinks or of the cold ones. What is kept has its number, so a new
// one goes at the end.
type DrinksView int

const (
	AllDrinks     DrinksView = iota // the groups
	DrinksOfAKind                   // those of one group
	OneDrink
	drinksViews
)

// DrinksAt is where the reader is among the drinks of one of the two subjects. Kind is the ID of a
// group and Drink that of a drink, each the one last looked at.
type DrinksAt struct {
	View        DrinksView
	Kind, Drink string
}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at DrinksAt) with(from DrinksAt) DrinksAt {
	at.View = from.View
	switch from.View {
	case DrinksOfAKind:
		at.Kind = from.Kind
	case OneDrink:
		at.Drink = from.Drink
	}
	return at
}

// drinksOf are the sorts of the drinks of a subject with the name its groups go by.
func drinksOf(s Subject) (sorts []things.Sort, on string) {
	if s == Cold {
		return []things.Sort{things.Steeped, things.Cooled}, groups.Cold
	}
	return []things.Sort{things.Plain, things.Milk, things.Spirit}, groups.Hot
}

// drinksAt is the part of a page for the drinks of a subject.
func (p *Page) drinksAt(s Subject) *DrinksAt {
	if s == Cold {
		return &p.Cold
	}
	return &p.Hot
}

// drinksTopic is the desk as both subjects use it.
type drinksTopic struct{ ofOne }

func (t drinksTopic) at() *DrinksAt { return t.page.drinksAt(t.of) }

func (t drinksTopic) Basis() string { return sourced }

func (t drinksTopic) Mend(p *Page) {
	at := p.drinksAt(t.of)
	sorts, on := drinksOf(t.of)
	at.Drink, at.Kind = t.thingOf(at.Drink, sorts...), t.groupOf(at.Kind, on)
	if at.View < 0 || at.View >= drinksViews || at.View == DrinksOfAKind && at.Kind == "" || at.View == OneDrink && at.Drink == "" {
		at.View = AllDrinks
	}
}

func (t drinksTopic) Enter() { t.at().View = AllDrinks }

// Lead goes from a drink to the list of its group, else to all the groups.
func (t drinksTopic) Lead() {
	at := t.at()
	if at.View != OneDrink {
		at.View = AllDrinks
		return
	}
	_, on := drinksOf(t.of)
	at.View, at.Kind = DrinksOfAKind, t.Groups.With(on, at.Drink).ID
}

// DrinksPage is the page each of the two subjects opens on: its groups with some drinks of each.
type DrinksPage struct {
	Cold  bool
	Parts []DrinksPart
}

// DrinksPart is a group of drinks. Words are a source's own for the group and More one's sentence of
// another drink of it, each empty where none is shown; Ways lead to how the first of them is made. All
// is the button to every one of them.
type DrinksPart struct {
	Title, Count, All string
	Words, More       string
	Cards             []DrinkCard
	Ways              []string
}

// DrinkCard is a drink on a page of many. At is its place among all of its subject. Shown is the ID of
// a photograph, empty for none. Told are whole sentences that each stand alone, for a card without one.
type DrinkCard struct {
	At                       int
	Name, Own, Place, Behind string
	Shown                    string
	Told                     []string
}

// TheDrinks is that page (FR-050, FR-051).
func (d *Desk) TheDrinks() DrinksPage {
	s := d.page.Subject
	of := DrinksPage{Cold: s == Cold}
	for i, g := range d.groupsOf(s) {
		part := DrinksPart{Title: g.Name, Count: atlas.HowMany(len(g.Members), "drink"), All: allOf(s, g), Cards: d.faced(g)}
		if s == Cold {
			part.Words = d.lineOf(g)
			if i == 0 {
				part.More, part.Ways = d.Wares.One(g.Members[len(g.Members)-1]).Words[0].Sentences[0], d.coldWays().Names()
			}
		}
		of.Parts = append(of.Parts, part)
	}
	return of
}

// allOf is the button to all the drinks of a group.
func allOf(s Subject, g *groups.Group) string {
	const both = 2
	switch n := len(g.Members); {
	case s == Hot:
		return fmt.Sprintf("All %d, %s", n, lowered(g.Name))
	case n == both:
		return "Both " + lowered(g.Name)
	default:
		return fmt.Sprintf("All %d %s", n, lowered(g.Name))
	}
}

// tellsOf is the drink whose first sentence tells of a whole group of the cold ones (FR-051).
var tellsOf = map[string]string{"cold-steeped": "coldbrew", "cold-cooled": "icedcoffee"}

func (d *Desk) lineOf(g *groups.Group) string {
	return d.Wares.One(tellsOf[g.ID]).Words[0].Sentences[0]
}

// faced are the drinks a group is shown by: those of its faces, whose photographs are their own or that
// of what they are made with.
func (d *Desk) faced(g *groups.Group) (out []DrinkCard) {
	for _, face := range g.Faces {
		for _, id := range g.Members {
			if c := d.drinkCard(id); c.Shown == face {
				out = append(out, c)
			}
		}
	}
	return out
}

// drinkCard is a drink as a list has it.
func (d *Desk) drinkCard(id string) DrinkCard {
	v := d.Wares.One(id)
	c := DrinkCard{At: slices.Index(d.drinksIn(d.page.Subject), id), Name: v.Named(), Own: v.Own, Place: v.Place, Behind: behind(v)}
	if own := d.Gallery.Held(v.Photographs); len(own) > 0 {
		c.Shown = own[0].ID
		return c
	}
	for _, w := range v.Words {
		for _, s := range w.Sentences {
			if !slices.ContainsFunc(leaning, func(w string) bool { return strings.HasPrefix(s, w) }) {
				c.Told = append(c.Told, s)
			}
		}
	}
	for _, a := range v.Also {
		c.Told = append(c.Told, a.Label+": "+a.Words.Sentences[0])
	}
	return c
}

// coldWays lead from cold brew to the way it is brewed and to its recipe.
func (d *Desk) coldWays() (w atlas.Ways) {
	v := d.Wares.One(d.drinksIn(Cold)[0])
	for _, of := range d.linked(v) {
		w = w.To("Way of brewing: "+lowered(of.Named()), "", func() { d.SeeThing(of.ID) })
	}
	for _, id := range v.Recipes {
		w = w.To("Recipe: steeped in a fridge at "+d.Wares.Recipes.One(id).Heat, "", func() { d.SeeRecipe(id) })
	}
	return w
}

// SeeColdWay goes the way in place i of those; SeeDrinksOf to the list of the group in place i and
// SeeDrinkAt to the drink in place i of the subject showing.
func (d *Desk) SeeColdWay(i int)  { d.coldWays()[i].See() }
func (d *Desk) SeeDrinksOf(i int) { d.SeeGroup(d.groupsOf(d.page.Subject)[i].ID) }
func (d *Desk) SeeDrinkAt(i int)  { d.SeeThing(d.drinksIn(d.page.Subject)[i]) }

// DrinksList is the page of one group. First is the place of the drink last looked at, to which the way back
// from one turns the list. Groups are the buttons to all of the subject's, for a list that needs
// none to turn its pages; Group is the one showing.
type DrinksList struct {
	First  int
	Cards  []DrinkCard
	Groups []string
	Group  int
}

// TheDrinksOfAKind is that page.
func (d *Desk) TheDrinksOfAKind() DrinksList {
	at := d.page.drinksAt(d.page.Subject)
	of := d.Groups.One(at.Kind).Members
	list := DrinksList{First: max(0, slices.Index(of, at.Drink))}
	for _, id := range of {
		list.Cards = append(list.Cards, d.drinkCard(id))
	}
	for i, g := range d.groupsOf(d.page.Subject) {
		if list.Groups = append(list.Groups, allOf(d.page.Subject, g)); g.ID == at.Kind {
			list.Group = i
		}
	}
	return list
}
