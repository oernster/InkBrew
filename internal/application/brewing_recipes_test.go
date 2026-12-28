package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/things"
)

// lined is a line of the list in one, its asides in brackets.
func lined(l RecipeLine) string {
	out := []string{l.Name}
	for _, c := range l.Cells {
		if c.Aside {
			c.Words = "(" + c.Words + ")"
		}
		out = append(out, c.Words)
	}
	return strings.Join(append(out, l.From), "|")
}

// lineAt is the line of the recipe showing, in the list it stands in.
func (d desk) lineAt(id string) string {
	r := d.Wares.Recipes.One(id)
	d.SeeRecipe(id)
	d.SeeEveryRecipe()
	d.ShowRecipes(map[bool]int{false: 0, true: 1}[r.Cold])
	of := d.TheRecipes()
	return lined(of.Lines[of.Chosen])
}

// FR-046: the list is hot or cold with how many each has, sorted by name; every recipe stands in it once
// and leads to its own page.
func TestTheListOfTheRecipes(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeEveryRecipe()
	of := d.TheRecipes()
	same(t, "the tabs", fmt.Sprint(of.Tabs[0].Name, of.Tabs[0].Count, of.Tabs[0].On, of.Tabs[1].Name, of.Tabs[1].Count, of.Tabs[1].On), "Hot48 trueCold11 false")
	seen := map[string]bool{}
	for _, tab := range of.Tabs {
		d.ShowRecipes(tab.At)
		lines := d.TheRecipes().Lines
		same(t, "as many as its tab says", len(lines), tab.Count)
		same(t, "by name", slices.IsSortedFunc(lines, func(a, b RecipeLine) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) }), true)
		for i, l := range lines {
			d.OpenRecipe(i)
			r := d.Wares.Recipes.One(d.Page().Brewing.Recipe)
			seen[r.ID] = true
			same(t, r.ID+": hot or cold", r.Cold, tab.Name == "Cold")
			same(t, r.ID+": its name", l.Name, r.Title)
			d.First()
			same(t, r.ID+": where the list is left", d.TheRecipes().Chosen, i)
		}
	}
	same(t, "all of them", len(seen), len(d.Wares.Recipes.All()))
}

// FR-046: a line has what its source gives; what it does not is "not given" and a recipe with no amounts
// in figures says so.
func TestALineOfTheRecipes(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"aeropress-15-225": "AeroPress|15 g|225 g|1:15|93 °C|220 to 225 s|a laboratory",
		"fridge-40-400":    "Cold brew steeping|40 g|400 g|1:10|4 °C|24 h|a laboratory",
		"moka-11-150":      "Moka pot|11.25 g|150 mL|1:13.3|(not given)|(not given)|a laboratory",
		"espresso-7-40":    "Espresso|7.5 g|(not given)|(not given)|90 ± 2°C|21 ± 3 s|a laboratory",
		"icedpowder-8-240": "Iced coffee|8 g of powder|240 mL|(not given)|(not given)|(not given)|a laboratory",
		"navy-vacuum":      "Vacuum pot|3 1/2 ounces|1/2 US gallon||(not given)|about 2 min|a navy's galley",
		"ukers-percolated": "Percolator|(amounts told in words)|||||a book of 1922",
		"wp-raf":           "Raf coffee|35 mL|(not given)|(not given)|(not given)|(not given)|Wikipedia",
	} {
		same(t, id, d.lineAt(id), want)
	}
	for _, r := range d.Wares.Recipes.All() {
		line := d.lineAt(r.ID)
		same(t, r.ID+": a time in one", strings.Contains(line, "then") || strings.Contains(line, "+") || strings.Contains(line, "|0 to 0 s"), false)
		same(t, r.ID+": a ratio where it gives both", strings.Contains(line, "|1:"), r.Weighed())
	}
}

// FR-046: a time in parts is added up for each roast and stands from the shortest to the longest.
func TestATimeInParts(t *testing.T) {
	t.Parallel()
	d := opened()
	parts := 0
	for _, r := range d.Wares.Recipes.All() {
		if !strings.Contains(r.Time, "then") && !strings.Contains(r.Time, "+") {
			continue
		}
		parts++
		var all []int
		for _, by := range r.ByRoast {
			sum := 0
			for _, field := range strings.FieldsFunc(by.Time, func(c rune) bool { return c < '0' || c > '9' }) {
				n := 0
				_, err := fmt.Sscan(field, &n)
				same(t, "a number", err, nil)
				sum += n
			}
			all = append(all, sum)
		}
		want := fmt.Sprintf("%d to %d s", slices.Min(all), slices.Max(all))
		same(t, r.ID, strings.Contains(d.lineAt(r.ID), "|"+want+"|"), true)
	}
	same(t, "there are some", parts > 0, true)
}

// FR-046, FR-048: the choice has every brewer and every drink with a recipe; choosing one lists its
// recipes alone. A cold one shows its cold ones; a tab of none is left out.
func TestChoosingABrewer(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeEveryRecipe()
	d.ChooseBrewer()
	of := d.TheChoice()
	same(t, "all of them", fmt.Sprint(of.All, of.Every), "All 59 recipestrue")
	for _, g := range of.Groups {
		for _, o := range g.Of {
			d.ChooseRecipesOf(o.At)
			only := d.Page().Brewing.Only
			same(t, g.Title+", "+o.Name, d.Head().Title, "The recipes: "+o.Name)
			same(t, o.Name+" is a drink", d.Wares.One(only).Drink, g.Title == "A drink")
			listed := 0
			for _, tab := range d.TheRecipes().Tabs {
				same(t, o.Name+": a tab of some", tab.Count > 0, true)
				listed += tab.Count
			}
			same(t, o.Name+": its recipes", listed, o.Count)
			d.ChooseBrewer()
			now := d.TheChoice()
			same(t, "it is what is chosen", now.Every, false)
			for _, g := range now.Groups {
				for _, again := range g.Of {
					same(t, again.Name+" is chosen", again.On, again.At == o.At)
				}
			}
			d.First()
			same(t, "back to the list", d.BrewingShows(), AllRecipes)
		}
	}
	d.SeeRecipesOf("coldbrewer")
	of48 := d.TheRecipes()
	same(t, "cold brew", fmt.Sprint(len(of48.Tabs), of48.Tabs[0].Name, len(of48.Lines)), "1Cold1")
	d.ShowRecipes(0)
	same(t, "it has no hot ones", d.TheRecipes().Tabs[0].On, true)
	for _, r := range d.Wares.Recipes.All() {
		if r.Of == "" {
			continue
		}
		d.SeeRecipesOf(r.Of)
		all := 0
		for _, tab := range d.TheRecipes().Tabs {
			all += tab.Count
		}
		same(t, r.ID+" stands with its brewer", all >= 1, true)
	}
}

// FR-047: the page of a recipe has the amounts, the heat and the time of its source, its steps or its
// words, what it was made for and what is not known of it.
func TestThePageOfARecipe(t *testing.T) {
	t.Parallel()
	d := opened()
	page := func(id string) RecipePage { d.SeeRecipe(id); return d.TheRecipe() }
	of := page("press-20-300")
	same(t, "its title", d.Head().Title, "Cafetière, 20 g and 300 g")
	same(t, "its amounts", rowed(of.Boxes), "Coffee 20 g; Water 300 g; Ratio 1:15; Heat of water 93 °C")
	same(t, "its other figures", rowed(of.Rows), "Time 4 min; Grind coarse; Drink made 256.3 to 259.2 g")
	same(t, "whose steps they are", of.StepsAre, "The steps, worded from the study")
	same(t, "what it was made for and what is not known", of.Notes, "It was made to compare brews, not for taste. "+d.Wares.Recipes.One("press-20-300").Unclear)
	same(t, "where its figures stand", of.More, "Heat, time and drink made: the study's Table 1, for three roasts. The ratio is worked out.")
	same(t, "one of no heat", page("moka-25-250").More, "Time and drink made: the study's Table 1, for three roasts. The ratio is worked out.")
	same(t, "its first water, then a wait", rowed(page("v60-15-250").Rows), "First water 70 mL; Then wait 30 s; Second water 180 mL; Time 3.5 min")
	same(t, "a wait that is its own", row(page("press-36-660").Rows, "Wait"), "2 min")
	same(t, "a drink of powder", rowed(page("icedpowder-8-240").Boxes), "Powder 8 g; Water 240 mL; Heat not given")
	same(t, "the powder stands there once", row(d.TheRecipe().Rows, "Powder"), "")
	same(t, "a cold one's heat", d.TheRecipe().Boxes[2].Label, "Heat")
	of = page("ukers-boiled")
	same(t, "one in words", len(of.Boxes)+len(of.Rows), 0)
	same(t, "by where it is from", d.Head().Title, "Boiled coffee, a book of 1922")
	same(t, "whose words they are", of.Says, "In the words of the book")
	same(t, "one with amounts alone", page("navy-urn").Notes, "It was made for the galley of a navy. Its source gives the amounts alone.")
	of = page("wp-freddo2")
	same(t, "one that lists what it takes misses nothing", rowed(of.Boxes)+strings.Join(of.Takes, "; "), "Coffee 30 to 50 mL"+strings.Join(d.Wares.Recipes.One("wp-freddo2").Take, "; "))
	same(t, "no brewer is held of one", page("infusion-15-250").Photograph+strings.Join(d.TheRecipe().Ways, ""), "")
}

// FR-047, NFR-DATA-001: every recipe has something of its source unchanged and leads on; one with both
// amounts within the limits goes into the laboratory and no other does.
func TestEveryRecipe(t *testing.T) {
	t.Parallel()
	d := opened()
	titles := map[string]string{}
	for _, r := range d.Wares.Recipes.All() {
		d.SeeRecipe(r.ID)
		of := d.TheRecipe()
		title := d.Head().Title
		if other := titles[title]; other != "" {
			t.Errorf("%s and %s are both called %s", r.ID, other, title)
		}
		titles[title] = r.ID
		same(t, r.ID+": something to make it by", len(of.Boxes)+len(of.Takes)+len(of.Steps)+len(of.Words) > 0, true)
		if of.Words != "" {
			same(t, r.ID+": the words of its source", of.Words, strings.Join(r.Words, " "))
			same(t, r.ID+": whose they are", of.Says != "", true)
		}
		same(t, r.ID+": its steps", strings.Join(of.Steps, "|"), strings.Join(r.Steps, "|"))
		same(t, r.ID+": what is unclear", strings.Contains(of.Notes, r.Unclear), true)
		for _, f := range r.Figures {
			if len(of.Takes) == 0 {
				same(t, r.ID+": "+f.Name, strings.Contains(rowed(of.Boxes)+rowed(of.Rows), f.Value), true)
			}
		}
		same(t, r.ID+": a page of its brewer or its drink", len(of.Ways) > 0, d.Wares.One(r.Of) != nil)
		d.leads(t, r.ID, of.Ways, func() { d.SeeRecipe(r.ID) })
		d.WorkWithTheRatio()
		same(t, r.ID+": into the laboratory", d.Page().Subject == Laboratory, of.Ratio)
	}
}

// FR-047: a recipe leads to its brewer, that cut open and its measured caffeine.
func TestWhereARecipeLeads(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"press-20-300":  "Brewer: Cafetière; Cafetière, cut open; Caffeine: cafetière, measured",
		"instant-2-150": "Brewer: Instant coffee; How it is dried; Caffeine: instant coffee, measured",
		"wp-raf":        "Drink: Raf coffee",
		"cup-9-180":     "Tool: Cupping bowls and spoon",
	} {
		d.SeeRecipe(id)
		same(t, id, strings.Join(d.TheRecipe().Ways, "; "), want)
	}
}

// FR-048: cold brew steeps at the heat and for the time of its study, which no other recipe is given.
func TestColdBrew(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Wares.Making("coldbrewer")
	same(t, "one recipe", len(of), 1)
	d.SeeRecipe(of[0].ID)
	same(t, "its amounts", rowed(d.TheRecipe().Boxes), "Coffee 40 g; Water 400 g; Ratio 1:10; Heat 4 °C")
	same(t, "its time", row(d.TheRecipe().Rows, "Time"), "24 h")
	same(t, "it is among the cold ones", of[0].Cold, true)
	same(t, "the drip tower has none", len(d.Wares.Making("colddrip")), 0)
	hot := d.Wares.Recipes.Where(func(r *things.Recipe) bool { return !r.Cold && strings.HasSuffix(r.Time, " h") })
	same(t, "no hot one takes hours", len(hot), 0)
}

// FR-004: what stands behind the recipes says how a ratio and a time are worked out and names every
// source they have.
func TestWhatIsBehindTheRecipes(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Brewing)
	var said []string
	for _, l := range d.Figures().Body {
		said = append(said, l.Text)
	}
	all := strings.Join(said, " ")
	for _, words := range []string{`"not given"`, `"amounts told in words"`, "1 mL of water counts as 1 g", "not for taste"} {
		same(t, "it says "+words, strings.Contains(all, words), true)
	}
	for _, r := range d.Wares.Recipes.All() {
		name := strings.TrimPrefix(r.From.Name, "Wikipedia: ")
		same(t, "it names "+name, strings.Contains(all, name), true)
	}
}
