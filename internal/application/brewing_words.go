package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

// What the lists credit: the page of each thing names its own.
const (
	facesCredit   = "Photographs: Wikimedia Commons, each credited on its own page."
	recipesCredit = "Each recipe's page names its source and licence. Heat is the water's; 1 mL counts as 1 g."
	drawnCredit   = "The drawing explains. It is not to scale and of no one maker's machine."
)

// fromCookbook is how the name of a page of the Wikibooks cookery book starts.
const fromCookbook = "Wikibooks: Cookbook:"

// sourceInBrief is a source as it stands beside its figure: the article, else who wrote it and when.
func sourceInBrief(s cited.Source) string {
	if article, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
		return "Wikipedia, " + article
	}
	if article, ok := strings.CutPrefix(s.Name, fromCookbook); ok {
		return "Wikibooks, " + article
	}
	who, _, _ := strings.Cut(s.Name, ", ")
	return who + ", " + yearOf(s)
}

// yearOf is the year of a paper or of a book, which its name ends with.
func yearOf(s cited.Source) string { return s.Name[strings.LastIndex(s.Name, " ")+1:] }

// ofStudy says that a source is no article of an encyclopaedia.
func ofStudy(s cited.Source) bool { return s.Revision == 0 }

// brewerCredit names whose words, pictures and figures stand on the page of a brewer.
func (d *Desk) brewerCredit(v *things.Thing) string {
	var of []credits.Share
	if words := brewerTold(v); len(words) > 0 {
		of = append(of, credits.Share{What: "words", From: credits.Line(words)})
	}
	of = d.pictureCredit(of, v)
	licence := ""
	for _, f := range v.Facts {
		if ofStudy(f.From) {
			licence = f.From.Licence
		}
	}
	for _, id := range v.Figures {
		p := d.Wares.Printed.One(id)
		switch {
		case !ofStudy(p.From):
		case len(p.Figures) == 0:
			of = append(of, credits.Share{What: "words", From: sourceInBrief(p.From), Licence: p.From.Licence})
		default:
			licence = p.From.Licence
		}
	}
	if v.ID == instant {
		licence = d.recipesFor(v.ID)[0].From.Licence
	}
	if licence != "" {
		of = append(of, credits.Share{What: "studies", From: licence})
	}
	line := credits.Shared(of...)
	if d.brewerShownBy(v).Drawn != nil {
		line = strings.TrimSpace(line + " " + drawnCredit)
	}
	return line
}

// pictureCredit is some shares with that of whoever made the photograph of a thing.
func (d *Desk) pictureCredit(of []credits.Share, v *things.Thing) []credits.Share {
	if held := d.Gallery.Held(v.Photographs); len(held) > 0 {
		p := held[0].Picture
		of = append(of, credits.Share{What: "photograph", From: credits.Maker(p.Maker), Licence: p.Licence})
	}
	return of
}

// recipeCredit names whose a recipe is and whose the photograph beside it.
func (d *Desk) recipeCredit(r *things.Recipe) string {
	of := []credits.Share{{What: "recipe", From: sourceInBrief(r.From), Licence: r.From.Licence}}
	if v := d.Wares.One(r.Of); v != nil {
		of = d.pictureCredit(of, v)
	}
	return credits.Shared(of...)
}

// Entries are the groups, the brewers and the tools by all of their names, each recipe and the list of
// them, then the drawings (FR-014).
func (t brewingTopic) Entries() (out []atlas.Findable[Page]) {
	add := func(name, under string, also []string, at BrewingAt) {
		out = append(out, atlas.Findable[Page]{Name: name, Under: under, Also: also, Page: Page{Subject: Brewing, Brewing: at}})
	}
	for _, g := range t.Groups.Of(groups.Brewing) {
		add(g.Name, "Group of brewers", nil, BrewingAt{View: BrewersOfAWay, Way: g.ID})
		for _, id := range g.Members {
			v, at := t.Wares.One(id), BrewingAt{View: OneBrewer, Brewer: id}
			if id == instant {
				at = BrewingAt{View: InstantCoffee}
			}
			also := slices.DeleteFunc(append([]string{v.Short, v.Own}, v.Called...), func(s string) bool { return s == "" })
			add(v.Title, thingSorted(v)+", "+g.Name, also, at)
		}
	}
	add(allRecipes, Brewing.String(), nil, BrewingAt{View: AllRecipes})
	for _, r := range t.recipesFor("") {
		add(recipeNamed(r), "Recipe from "+recipeFrom(r), nil, BrewingAt{View: OneRecipe, Recipe: r.ID})
	}
	return append(out, t.mechanismEntries(Brewing)...)
}

// Behind is the subject's part of About these figures (FR-004).
func (t brewingTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, v := range t.Wares.Of(things.Brewer, things.Tool) {
		of = append(of, brewerTold(v)...)
		for _, f := range v.Facts {
			of = append(of, cited.Words{From: f.From})
		}
		for _, id := range v.Figures {
			of = append(of, cited.Words{From: t.Wares.Printed.One(id).From})
		}
	}
	for _, r := range t.Wares.Recipes.All() {
		of = append(of, cited.Words{From: r.From})
	}
	return Brewing.String(), append([]string{
		"Each recipe has the amounts, the heat and the time of its own source. What the source does not say is \"" + NotGiven + "\"; a recipe with no amounts in figures says \"" + inWords + "\".",
		"A ratio is the water divided by the coffee. It is worked out where a source gives both; 1 mL of water counts as 1 g. A time of several parts is added up in the list of the recipes.",
		"The recipes of studies were made to compare brews, not for taste. Where a page says that its steps are worded from its source they are in plain words of this app; the other recipes are in the words of their sources.",
		"What a study prints is of the coffee it brewed. Where several sources give a figure they stand side by side, each with its own.",
	}, credits.Sources(of)...)
}
