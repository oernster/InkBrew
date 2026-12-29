package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

// FR-050: Hot shows three groups; every drink of its kinds is in one of them and only there.
func TestTheHotDrinks(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Hot)
	of := d.TheDrinks()
	same(t, "it is the hot ones", of.Cold, false)
	var titles, buttons []string
	for i, p := range of.Parts {
		titles, buttons = append(titles, p.Title+": "+p.Count), append(buttons, p.All)
		same(t, "words over a group", p.Words+p.More, "")
		d.SeeDrinksOf(i)
		same(t, "how many the list has", strings.HasPrefix(p.Count, strings.Fields(strings.TrimPrefix(p.All, "All "))[0][:1]), true)
		d.Show(Hot)
	}
	same(t, "the groups", strings.Join(titles, "; "), "Coffee alone: 16 drinks; With milk: 23 drinks; With spirits: 6 drinks")
	same(t, "their buttons", strings.Join(buttons, "; "), "All 16, coffee alone; All 23, with milk; All 6, with spirits")
	grouped(t, d, Hot, things.Plain, things.Milk, things.Spirit)
}

// FR-051: Cold sets what is brewed cold apart from what is iced or mixed cold, each with a sentence of a
// source.
func TestTheColdDrinks(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cold)
	of := d.TheDrinks()
	same(t, "it is the cold ones", of.Cold, true)
	brewed, cooled := of.Parts[0], of.Parts[1]
	same(t, "the first group", brewed.Title+", "+brewed.Count+", "+brewed.All, "Brewed cold, 2 drinks, Both brewed cold")
	same(t, "its sentence", strings.HasPrefix(brewed.Words, "Cold brew coffee, also called cold water extraction"), true)
	same(t, "one of the other drink", strings.HasPrefix(brewed.More, "Nitro cold brew was first offered"), true)
	same(t, "cold brew's photograph", brewed.Cards[0].Name+", "+brewed.Cards[0].Shown, "Cold brew, coldbrew")
	same(t, "the second group", cooled.Title+", "+cooled.Count+", "+cooled.All, "Iced or mixed cold, 16 drinks, All 16 iced or mixed cold")
	same(t, "its sentence", cooled.Words, "Iced coffee is coffee served cold.")
	same(t, "its first", cooled.Cards[0].Name, "Cà phê sữa đá")
	same(t, "the ways", strings.Join(brewed.Ways, "; "), "Way of brewing: cold brew steeping; Recipe: steeped in a fridge at 4 °C")
	d.SeeColdWay(0)
	same(t, "the way of brewing", d.Page().Subject, Brewing)
	d.Show(Cold)
	d.SeeColdWay(1)
	same(t, "the recipe", d.Page().Brewing.Recipe, "fridge-40-400")
	grouped(t, d, Cold, things.Steeped, things.Cooled)
}

// grouped holds that each drink of some sorts is in one group of a subject and that no other is.
func grouped(t *testing.T, d desk, s Subject, sorts ...things.Sort) {
	t.Helper()
	d.Show(s)
	in := map[string]int{}
	for i := range d.TheDrinks().Parts {
		d.Show(s)
		d.SeeDrinksOf(i)
		list := d.TheDrinksOfAKind()
		same(t, "the group chosen", list.Group, i)
		same(t, "a button for each", len(list.Groups), len(d.TheDrinks().Parts))
		for _, c := range list.Cards {
			d.SeeDrinkAt(c.At)
			in[d.Head().Title]++
			same(t, c.Name+" leads to its page", d.Head().Inner, true)
		}
	}
	d.Show(s)
	for i, g := range d.Groups.Of(map[Subject]string{Hot: groups.Hot, Cold: groups.Cold}[s]) {
		same(t, g.Name+": one of its drinks for each of its faces", len(d.TheDrinks().Parts[i].Cards), len(g.Faces))
	}
	all := d.Wares.Of(sorts...)
	same(t, "how many are in a group", len(in), len(all))
	for _, v := range all {
		same(t, v.Title, in[v.Title], 1)
	}
}

// FR-050, FR-016: a list is in the order of the alphabet, says what a drink's page has more and has no
// notes.
func TestAListOfDrinks(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("cortado")
	d.First()
	same(t, "its title", d.Head().Title, "Hot, with milk")
	same(t, "its notes", d.Head().Notes, "")
	same(t, "it is no page of an article", d.Article(), "")
	list := d.TheDrinksOfAKind()
	same(t, "the drink it was left at", list.Cards[list.First].Name, "Cortado")
	same(t, "the first", list.Cards[0].Name, "Bicerin")
	names := map[string]string{}
	for _, c := range list.Cards {
		names[c.Name] = c.Behind
		same(t, c.Name+" has a photograph or words", c.Shown != "" || len(c.Told) > 0, true)
	}
	same(t, "a recipe", names["Café au lait"], "1 recipe")
	same(t, "proportions", names["Cappuccino"], "proportions")
	same(t, "neither", names["Bicerin"], "")
	before := d.Page()
	d.Move(1)
	same(t, "after the arrow", d.Page(), before)
	d.Show(Cold)
	d.SeeDrinksOf(1)
	same(t, "the cold one's title", d.Head().Title, "Iced or mixed cold")
	d.Show(Hot)
	d.SeeDrinksOf(0)
	crema := d.TheDrinksOfAKind().Cards
	i := slices.IndexFunc(crema, func(c DrinkCard) bool { return c.Name == "Caffè crema" })
	same(t, "what is told under a label", strings.HasPrefix(crema[i].Told[0], "The name's first use: "), true)
}

// fact is the value of a row of the facts of the drink showing.
func fact(d desk, label string) (value string) {
	for _, f := range d.TheDrink().Facts {
		if f.Label == label {
			value += f.Value
		}
	}
	return value
}

// FR-052, FR-053: a drink with proportions has a cup filled by them, each part named from the foot up; that
// they are its source's is on the page of every drink with some and of no other.
func TestADrinkWithProportions(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("cappuccino")
	of := d.TheDrink()
	same(t, "how much is drawn", of.Cup.Drawn, "Drawn for 150 ml.")
	var parts []string
	total := 0.
	for _, p := range of.Cup.Parts {
		parts = append(parts, p.Name+": "+p.Note)
		total += p.Share
	}
	same(t, "its parts", strings.Join(parts, "; "), "espresso: 25 ml; steamed milk: half of the rest; milk foam: half of the rest")
	same(t, "they fill it", total, 150.)
	same(t, "the sentence it is drawn by comes first", strings.HasPrefix(of.Told[0], "In Italy, a cappuccino consists of 25 ml"), true)
	same(t, "the size", fact(d, "Cup"), "150 to 180 mL")
	same(t, "the sentence of that stands beside", strings.HasPrefix(of.Beside[0], "In a cappuccino, as served in Europe"), true)
	same(t, "what it begins with", fact(d, "Begins with"), "Espresso")
	same(t, "its credit", of.Credit, "Words: Wikipedia, CC BY-SA 4.0. Photograph: Vee Satayamas, CC BY 2.0. Drawing: InkBrew.")
	d.SeeThing("cafeaulait")
	same(t, "with no amount given", d.TheDrink().Cup.Drawn, "")
	same(t, "what a cup begins with", fact(d, "Begins with"), "coffee")
	for s, sorts := range map[Subject][]things.Sort{Hot: {things.Plain, things.Milk, things.Spirit}, Cold: {things.Steeped, things.Cooled}} {
		d.Show(s)
		for _, v := range d.Wares.Of(sorts...) {
			d.SeeThing(v.ID)
			page := d.TheDrink()
			same(t, v.Title+" says whose its proportions are", page.Others != "", len(v.Figures) > 0)
			same(t, v.Title+" has a cup", page.Cup != nil, v.Cup != nil)
			same(t, v.Title+" tells something", len(page.Told)+len(page.Also) > 0, true)
			said := slices.Clone(page.Told)
			slices.Sort(said)
			same(t, v.Title+" says each thing once", len(slices.Compact(said)), len(page.Told))
		}
	}
}

// FR-052: a drink has its names, where it is from, since when and how it is put together; a photograph that
// is not of the drink says what is on it, with its own credit.
func TestWhatIsToldOfADrink(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("suada")
	of := d.TheDrink()
	same(t, "other names", fact(d, "Also called"), "Vietnamese iced coffee, Vietnamese iced milk coffee")
	same(t, "what it begins with", fact(d, "Begins with"), "Phin")
	same(t, "the steps", len(of.Steps), 3)
	same(t, "the second photograph", of.Shown[1].Caption, "Coffee dripping through a phin")
	same(t, "both credits", strings.Contains(of.Credit, "Photographs: Mike Verdone, public domain; Takeaway, CC BY-SA 3.0. Drawing"), true)
	same(t, "the custom's words end it", strings.HasSuffix(of.Told[len(of.Told)-1], "poured into a tall glass full of ice."), true)
	same(t, "no word of the first twice", len(of.Told), 3)
	d.SeeThing("raf")
	same(t, "from", fact(d, "From")+", "+fact(d, "Since"), "Russia, the late 1990s")
	same(t, "a photograph of the drink itself", d.TheDrink().Shown[0].Caption, "")
	d.SeeThing("doppio")
	same(t, "no photograph, no box", len(d.TheDrink().Shown), 0)
	d.SeeThing("caffecrema")
	same(t, "what is told under labels", d.TheDrink().Also[0].Label, "The name's first use")
	d.SeeThing("latte")
	same(t, "a shortened sentence keeps its marks", strings.HasPrefix(d.TheDrink().Told[0], "Latte [...]"), true)
	d.SeeThing("icedlatte")
	same(t, "with no words", strings.Join(d.TheDrink().Told, ""), "The sources of this app have a photograph of this drink and no words about it.")
}

// FR-052: a drink leads to its recipes and to every page its record names.
func TestTheWaysOfADrink(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("turkish")
	same(t, "the ways", strings.Join(d.TheDrink().Ways, "; "), "Its 4 recipes; Cezve; Custom: Turkish coffee")
	d.SeeDrinkWay(0)
	same(t, "the recipes of its brewer", d.Page().Subject, Brewing)
	d.SeeThing("turkish")
	d.SeeDrinkWay(1)
	same(t, "its brewer", d.Page().Brewing.Brewer, "cezve")
	d.SeeThing("turkish")
	d.SeeDrinkWay(2)
	same(t, "its custom", d.Page().Subject, History)
	d.SeeThing("raf")
	same(t, "one recipe", d.TheDrink().Ways[0], "Its recipe")
	d.SeeDrinkWay(0)
	same(t, "it is shown", d.Page().Brewing.Recipe, d.Wares.One("raf").Recipes[0])
}

// FR-006, FR-012, FR-016: the arrows go round the drinks of a subject; a drink has its article, its notes and
// its bookmark.
func TestFromDrinkToDrink(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("coldbrew")
	same(t, "its article", d.Article(), "Cold brew coffee")
	same(t, "its notes", d.Head().Notes, "Notes")
	same(t, "their label", d.NotesLabel() != "", true)
	first := d.Head().Title
	d.Move(-1)
	same(t, "round to the last", d.Head().Title, "Mazagran")
	d.Move(1)
	same(t, "back", d.Head().Title, first)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the bookmark", rows[0].Name, first)
	d.SeeThing("icedlatte")
	same(t, "no words, no article", d.Article(), "")
	d.First()
	same(t, "back to its group", d.Head().Title, "Iced or mixed cold")
	d.First()
	same(t, "back to all", d.Head().Title, "Cold coffee")
}

// FR-014: a drink is found by any of its names, with or without their accents.
func TestFindingADrink(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, want := range map[string]string{"ca phe": "Cà phê sữa đá", "kaapi": "South Indian filter coffee (kaapi)", "nanyang": "Kopi", "with spirits": "Hot, with spirits"} {
		same(t, typed, slices.ContainsFunc(d.Find(typed).Rows, func(r atlas.Listed) bool { return r.Name == want }), true)
	}
}
