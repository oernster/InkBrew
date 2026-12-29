package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/told"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

// row is the value of a row by its name, empty where there is none.
func row(of []atlas.Row, label string) string {
	for _, r := range of {
		if r.Label == label {
			return r.Value
		}
	}
	return ""
}

// rowed is some rows in one line.
func rowed(of []atlas.Row) string {
	var out []string
	for _, r := range of {
		out = append(out, r.Label+" "+r.Value)
	}
	return strings.Join(out, "; ")
}

// eachBrewer shows the page of every brewer and every tool.
func (d desk) eachBrewer(test func(v *things.Thing)) {
	for _, v := range d.Wares.Of(things.Brewer, things.Tool) {
		d.SeeThing(v.ID)
		test(v)
	}
}

// recipesOf is how many recipes the data has for a brewer, those that its own record names too.
func (d desk) recipesOf(v *things.Thing) int {
	return len(d.Wares.Recipes.Where(func(r *things.Recipe) bool { return r.Of == v.ID || slices.Contains(v.Recipes, r.ID) }))
}

// leads holds every way of a page to one that leads to another page with a title.
func (d desk) leads(t *testing.T, what string, ways []string, back func()) {
	t.Helper()
	here := d.Page()
	for i, name := range ways {
		same(t, what+": a way has a name of its own", name != "" && slices.Index(ways, name) == i, true)
		d.FollowBrewing(i)
		same(t, what+": where "+name+" leads", d.Page() != here && d.Head().Title != "", true)
		back()
	}
}

// FR-042: the page of the groups has a tile for each with how many it has; the page of a group has all
// of its brewers with what is held of each. Every brewer and every tool is in one group.
func TestTheGroupsOfBrewers(t *testing.T) {
	t.Parallel()
	d := opened()
	d.ShowTile(slices.Index(Subjects, Brewing))
	of := d.TheBrewing()
	same(t, "the button to the recipes", of.Recipes, "The 59 recipes")
	var said []string
	seen := map[string]int{}
	for i, way := range of.Tiles {
		said = append(said, way.Name+", "+way.Count)
		same(t, way.Name+" is shown and told", len(way.Faces) > 0 && way.Line != "", true)
		d.OpenWay(i)
		same(t, "the page of the group", d.Head().Title, way.Name)
		for j, tile := range d.TheBrewers().Tiles {
			seen[tile.Name]++
			same(t, tile.Name+" is shown or told", tile.Any() || len(tile.Says) > 0, true)
			same(t, tile.Name+" says what it has", tile.Under != "" || len(tile.Says) > 0, true)
			d.OpenBrewer(j)
			same(t, "the page of the brewer", d.Head().Title, tile.Name)
			d.First()
			same(t, "back to its group", d.Head().Title, way.Name)
		}
		d.SeeWays()
		same(t, "back to all of them", d.BrewingShows(), AllWays)
	}
	same(t, "the groups", strings.Join(said, "; "), "Steeped, 5 kinds; Poured through, 14 kinds; Heated in the pot, 8 kinds; Espresso, 6 kinds; Instant, capsules and pods, 4 kinds; Tools, 10 tools")
	for _, v := range d.Wares.Of(things.Brewer, things.Tool) {
		same(t, v.Title+" stands there once", seen[v.Title], 1)
	}
}

// FR-020, FR-042: a tile says what the page of its brewer has; one that nothing shows tells some of its
// words.
func TestWhatIsHeldOfABrewer(t *testing.T) {
	t.Parallel()
	d := opened()
	held := map[string]BrewerTile{}
	for i := range d.TheBrewing().Tiles {
		d.OpenWay(i)
		of := d.TheBrewers()
		same(t, "the button to all of the groups", of.Groups, "The six groups")
		some := 0
		for _, id := range d.Groups.One(d.Page().Brewing.Way).Members {
			some += d.recipesOf(d.Wares.One(id))
		}
		same(t, "some have a recipe", of.Recipes, some > 0)
		if of.Recipes {
			d.SeeRecipesOfTheWay()
			same(t, "the list of their recipes", d.Head().Title, "The recipes: "+d.Groups.One(d.Page().Brewing.Way).Name)
			d.OpenWay(i)
		}
		for _, tile := range of.Tiles {
			held[tile.Name] = tile
		}
	}
	for name, under := range map[string]string{
		"Moka pot": "2 recipes, cut open", "Chemex": "1 recipe, cut open", "Coffee urn": "1 recipe", "Phin": "cut open", "Refractometer": "a photograph", "Paper filter": "words and a photograph", "Cloth filter": "1 recipe", "Steam wand": "words and a photograph", "Portable espresso maker": "",
	} {
		same(t, name, held[name].Under, under)
	}
	same(t, "a photograph", held["Moka pot"].Photograph != "" && held["Moka pot"].Drawn == nil, true)
	same(t, "a drawing where there is no photograph", held["Cold drip tower"].Drawn != nil && held["Cold drip tower"].With == d.Mechanisms, true)
	same(t, "a sentence of one with neither", held[d.Wares.One("handpresso").Title].Says[0], d.Wares.One("handpresso").Words[0].Sentences[0])
}

// FR-043, FR-002: the page of a brewer has its group, how many recipes it has, all of its words
// unchanged, its figures each with a source and a button for each page it has.
func TestThePageOfEachBrewer(t *testing.T) {
	t.Parallel()
	d := opened()
	d.eachBrewer(func(v *things.Thing) {
		of := d.TheBrewer()
		same(t, v.ID+": its title", d.Head().Title, v.Title)
		same(t, v.ID+": its group", row(of.Rows, "Group"), d.Groups.With(groups.Brewing, v.ID).Name)
		recipes := ""
		if n := d.recipesOf(v); n > 0 {
			recipes = strconv.Itoa(n)
		}
		same(t, v.ID+": how many recipes", row(of.Rows, "Recipes"), recipes)
		same(t, v.ID+": nothing is left out of its words", v.Shortened == nil, true)
		var words []string
		for _, w := range v.Words {
			words = append(words, w.Sentences...)
		}
		same(t, v.ID+": its words", strings.Join(of.Said, "|"), strings.Join(words, "|"))
		same(t, v.ID+": what is said where there are none", of.None != "", len(of.Said)+len(of.Asides) == 0)
		same(t, v.ID+": an article", of.Article, d.Article() != "")
		same(t, v.ID+": an article for its words", of.Article, len(v.Words)+len(v.Also) > 0)
		for _, f := range of.Figures {
			same(t, v.ID+": whose "+f.Name+" is", f.From != "", f.Name != "Caffeine")
		}
		d.leads(t, v.ID, of.Ways, func() { d.SeeThing(v.ID) })
		if same(t, v.ID+": cut open", of.Cut != "", v.Mechanism != ""); v.Mechanism != "" {
			d.CutBrewer()
			same(t, v.ID+": the page of the drawing", d.Page().Brewing.Mechanism, v.Mechanism)
		}
	})
}

// FR-043: when and where a brewer is from, with what happened then, is as its record or its moment has
// it; one of which neither says so has no such row.
func TestSinceWhenABrewerIs(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"moka": "From 1933, Italy", "melitta": "Patented 1908, Germany", "aeropress": "Patent filed 2005, United States", "canned": "On sale from 1969, Japan",
		"frenchdrip": "From about 1800, France", "nitro": "From the early 2010s, origin disputed", "tubruk": "From Indonesia", "napoletana": "", "refractometer": "",
	} {
		d.SeeThing(id)
		got := ""
		for _, r := range d.TheBrewer().Rows {
			if r.Label != "Group" && r.Label != "Recipes" {
				got = r.Label + " " + r.Value
			}
		}
		same(t, id, got, want)
	}
}

// FR-043: a figure stands beside whose it is; several sources of one figure stand side by side. The
// moka pot says that no sound measurement of its caffeine was found and no other brewer does.
func TestTheFiguresOfABrewer(t *testing.T) {
	t.Parallel()
	d := opened()
	unsound := ""
	d.eachBrewer(func(v *things.Thing) {
		for _, f := range d.TheBrewer().Figures {
			if f.Name == "Caffeine" {
				unsound += v.ID + ": " + f.Value
			}
		}
	})
	same(t, "what is not known", unsound, "moka: No sound measurement of its caffeine was found.")
	d.SeeThing("moka")
	figures := d.TheBrewer().Figures
	same(t, "a figure of a study", figures[0], BrewingFigure{"Pressure", "0.5 bar above the air's", "Moeenfard and others, 2014"})
	same(t, "that of another source", figures[1], BrewingFigure{"Pressure", "about 1 bar", "Wikipedia, Coffee preparation"})
	d.SeeThing("pod")
	same(t, "a printed figure under the name of the pages", slices.Contains(d.TheBrewer().Figures, BrewingFigure{"Drink made", "40 mL", "Moeenfard and others, 2014"}), true)
	d.SeeThing("urn")
	same(t, "printed words that give no figure", d.TheBrewer().Asides[0].Label, "W. H. Ukers, 1922")
	d.SeeThing("kopipot")
	aside := d.TheBrewer().Asides[0]
	same(t, "words under a label of their own", aside.Label+" / "+aside.Words, "The last step of its brewing / "+strings.Join(d.Wares.One("kopipot").Also[0].Words.Sentences, " "))
}

// FR-043: a brewer whose drink was measured leads to a study of it; its record's ways and those that
// name it are there once each.
func TestWhereABrewerLeads(t *testing.T) {
	t.Parallel()
	d := opened()
	to := func(id string) []string { d.SeeThing(id); return d.TheBrewer().Ways }
	same(t, "the moka pot", strings.Join(to("moka"), "; "), "Recipe: 25 g and 250 g; Recipe: 11.25 g and 150 mL; Person: Alfonso Bialetti; Moment: The Moka pot; Moment: Moka Express made in quantity")
	same(t, "many recipes are one way", to("cafetiere")[0], "Its 7 recipes")
	same(t, "one with its amounts in words", to("clothfilter")[0], "Recipe: told in words")
	same(t, "a science page, a drink that names it", strings.Join(to("steamwand"), "; "), "Science: Steaming milk; Drink: Cappuccino")
	measured := 0
	d.eachBrewer(func(v *things.Thing) {
		for i, way := range d.TheBrewer().Ways {
			if strings.HasPrefix(way, "Caffeine: ") {
				measured++
				d.FollowBrewing(i)
				same(t, v.ID+": the page of a study", d.Page().Caffeine.View, OneStudy)
				d.SeeThing(v.ID)
			}
		}
	})
	same(t, "the brewers whose drink was measured", measured, 11)
	for _, v := range d.Wares.All() {
		for _, r := range v.See {
			if sort, id := r.Of(); sort == "thing" && d.Wares.One(id).Sort != things.Grinder && (d.Wares.One(id).Sort == things.Brewer || d.Wares.One(id).Sort == things.Tool) {
				name := d.RefName(told.Ref("thing/" + v.ID))
				same(t, id+" leads to "+name+", which names it", slices.ContainsFunc(to(id), func(way string) bool { return strings.HasSuffix(way, ": "+name) }), true)
			}
		}
	}
}

// FR-042, FR-047: instant coffee has a page of its own with each of its recipes, what they were made for
// and how it is dried.
func TestInstantCoffee(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("instant")
	of := d.TheBrewer()
	same(t, "its rows", rowed(of.Rows), "Group Instant, capsules and pods; Patent filed 1889, New Zealand; Recipes 4")
	same(t, "a recipe", of.Recipes[0], PowderLine{Powder: "2 g", Water: "150 mL", Ratio: "1:75", Study: "Moeenfard, 2014"})
	same(t, "what they were made for", of.Compared, "Each was made to compare brews in a laboratory, not for taste.")
	same(t, "the button to them", of.List, "Its 4 recipes")
	same(t, "none is a way as well", slices.ContainsFunc(of.Ways, func(way string) bool { return strings.Contains(way, "ecipe") }), false)
	same(t, "its drawing", of.Cut, "How it is dried")
	d.SeeItsRecipes()
	same(t, "the list", d.Head().Title, "The recipes: Instant coffee")
	d.SeeThing("instant")
	d.First()
	same(t, "back to its group", d.Head().Title, "Instant, capsules and pods")
}

// FR-042, FR-046: the arrows go through every group, through the brewers of all of them and through the recipes
// as they are listed; the last leads to the first.
func TestGoingOnAmongTheBrewers(t *testing.T) {
	t.Parallel()
	d := opened()
	round := func(what string, n int) {
		t.Helper()
		seen := map[string]bool{}
		first := d.Page()
		for range n {
			at := d.Page().Brewing
			seen[at.Way+"/"+d.Head().Title+at.Recipe] = true
			d.Move(1)
		}
		same(t, what+": every one is there", len(seen), n)
		same(t, what+": round to the first", d.Page().Brewing.View == first.Brewing.View && d.Page().Brewing.Brewer == first.Brewing.Brewer, true)
		d.Move(-1)
		d.Move(1)
		same(t, what+": back and on", d.Page().Brewing.Recipe, first.Brewing.Recipe)
	}
	d.OpenWay(0)
	round("the groups", len(d.Groups.Of(groups.Brewing)))
	d.SeeThing("moka")
	round("the brewers", len(d.Wares.Of(things.Brewer, things.Tool)))
	d.SeeRecipesOf("cafetiere")
	d.OpenRecipe(0)
	round("the recipes of one", len(d.Wares.Making("cafetiere")))
	d.SeeRecipe("fridge-40-400") // which that list does not have
	cold := d.Wares.Recipes.Where(func(r *things.Recipe) bool { return r.Cold })
	round("all of the cold ones", len(cold))
}

// FR-016: a note belongs to the brewer or the recipe showing; the pages of many have none.
func TestNotesOfABrewer(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, see := range []func(){func() { d.SeeThing("moka") }, func() { d.SeeThing("instant") }, func() { d.SeeRecipe("press-20-300") }} {
		see()
		same(t, "a page with notes", d.Head().Notes != "", true)
	}
	for _, see := range []func(){d.SeeWays, func() { d.OpenWay(0) }, d.SeeEveryRecipe, d.ChooseBrewer} {
		see()
		same(t, "a page without", d.Head().Notes, "")
	}
}

// FR-003: the foot of each page names whose words, pictures and figures it has.
func TestWhoseTheBrewersAre(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"moka":     "Words: Wikipedia, CC BY-SA 4.0. Photograph: Bialetti Industrie, CC BY-SA 4.0. Studies: CC BY 4.0.",
		"boiled":   "Photograph: Skottniss, CC0.",
		"urn":      "Photograph: Roswell Gleason, CC0. Words: W. H. Ukers, 1922, public domain.",
		"colddrip": "The drawing explains. It is not to scale and of no one maker's machine.",
		"pod":      "Words: Wikipedia, CC BY-SA 4.0. Photograph: Phrontis, CC BY-SA 3.0. Studies: CC BY 4.0.",
	} {
		d.SeeThing(id)
		same(t, id, d.Head().Credit, want)
	}
	d.SeeThing("instant")
	same(t, "the recipes of instant coffee", strings.HasSuffix(d.Head().Credit, "Studies: CC BY 4.0."), true)
	d.SeeRecipe("press-20-300")
	same(t, "a recipe", d.Head().Credit, "Recipe: Santanatoglia and others, 2023, CC BY 4.0. Photograph: KoeppiK, CC BY-SA 4.0.")
	d.SeeRecipe("cook-dalgona")
	same(t, "one of a cookery book", strings.HasPrefix(d.Head().Credit, "Recipe: Wikibooks, "), true)
	d.SeeRecipe("infusion-15-250")
	same(t, "one of no brewer held", strings.Contains(d.Head().Credit, "Photograph"), false)
}

// FR-014: every group, brewer, recipe and the list of them can be found and each find shows its own
// page; a brewer is found by its other names.
func TestFindingABrewer(t *testing.T) {
	t.Parallel()
	d := opened()
	found := map[string]int{}
	for i, f := range d.Things() {
		if f.Page.Subject != Brewing || f.Page.Brewing.View == BrewerCutOpen {
			continue
		}
		d.Look(i)
		same(t, "where "+f.Name+" leads", d.Head().Title, f.Name)
		kind, _, _ := strings.Cut(f.Under, " ")
		found[strings.TrimSuffix(kind, ",")]++
		same(t, "no other name is empty", slices.Contains(f.Also, ""), false)
	}
	for kind, n := range map[string]int{"Group": 6, "Brewer": 37, "Tool": 10, "Recipe": 59, "Brewing": 1} {
		same(t, "those found as "+kind, found[kind], n)
	}
	same(t, "a brewer by another name", len(d.Find("ibrik").Rows) > 0, true)
}
