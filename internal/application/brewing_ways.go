package application

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"remarkablepro-common/domain/cutaway"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/things"
)

// BrewingPage is the page the subject opens on: a tile for each group of brewers (FR-042). Recipes is
// the button to all of them, Groups what the pages of the groups call this one.
type BrewingPage struct {
	Tiles   []WayTile
	Recipes string
}

// WayTile is a group of brewers: Line says what they have in common, Count how many there are. Faces are
// the photographs it is shown by.
type WayTile struct {
	Name, Line, Count string
	Faces             []string
}

// BrewersPage is the brewers of one group. Groups is the button to all of the groups; Recipes says that
// some of these have one.
type BrewersPage struct {
	Tiles   []BrewerTile
	Groups  string
	Recipes bool
}

// BrewerTile is one of them. Short is its name where there is little room; Under says what is held of it.
// Says is what is told of one that nothing shows, sentence by sentence.
type BrewerTile struct {
	Name, Short, Under string
	Says               []string
	BrewerShown
}

// BrewerShown is what shows a brewer: the ID of its photograph, else a stage of it cut open; neither
// where none is held (FR-020).
type BrewerShown struct {
	Photograph string
	Drawn      *cutaway.Stage
	With       *mechanisms.List
}

// Any says that something does.
func (s BrewerShown) Any() bool { return s.Photograph != "" || s.Drawn != nil }

// brewCount is a number with what is counted.
func brewCount(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// brewNumbers are the numbers that a line writes as a word.
var brewNumbers = map[int]string{2: "two", 3: "three", 4: "four", 5: "five", 6: "six", 7: "seven", 8: "eight", 9: "nine", 10: "ten"}

// brewNumber is a number as a line writes it.
func brewNumber(n int) string { return cmp.Or(brewNumbers[n], strconv.Itoa(n)) }

// TheBrewing is the page of the groups.
func (d *Desk) TheBrewing() BrewingPage {
	out := BrewingPage{Recipes: fmt.Sprintf("The %d recipes", len(d.Wares.Recipes.All()))}
	for _, g := range d.Groups.Of(groups.Brewing) {
		kind := "kind"
		if d.Wares.One(g.Members[0]).Sort == things.Tool {
			kind = "tool"
		}
		out.Tiles = append(out.Tiles, WayTile{Name: g.Name, Line: g.Line, Count: brewCount(len(g.Members), kind), Faces: g.Faces})
	}
	return out
}

// TheBrewers is the page of the group last looked at.
func (d *Desk) TheBrewers() BrewersPage {
	g := d.Groups.One(d.page.Brewing.Way)
	out := BrewersPage{Groups: fmt.Sprintf("The %s groups", brewNumber(len(d.Groups.Of(groups.Brewing)))), Recipes: len(d.recipesFor(g.ID)) > 0}
	for _, id := range g.Members {
		v := d.Wares.One(id)
		tile := BrewerTile{Name: v.Title, Short: v.Named(), Under: d.heldOf(v), BrewerShown: d.brewerShownBy(v)}
		if !tile.Any() {
			for _, told := range brewerTold(v) {
				tile.Says = append(tile.Says, told.Sentences...)
			}
		}
		out.Tiles = append(out.Tiles, tile)
	}
	return out
}

// heldOf says what the page of a brewer has: its recipes and its drawing, else its photograph with any
// words. It is empty for one with words alone, whose tile has some of them.
func (d *Desk) heldOf(v *things.Thing) string {
	var held []string
	if n := len(d.recipesFor(v.ID)); n > 0 {
		held = append(held, brewCount(n, "recipe"))
	}
	if v.Mechanism != "" {
		held = append(held, "cut open")
	}
	if len(held) > 0 {
		return strings.Join(held, ", ")
	}
	switch told := len(brewerTold(v)) > 0; {
	case len(d.Gallery.Held(v.Photographs)) == 0:
		return ""
	case told:
		return "words and a photograph"
	}
	return "a photograph"
}

// brewerShownBy is what shows a brewer.
func (d *Desk) brewerShownBy(v *things.Thing) BrewerShown {
	if held := d.Gallery.Held(v.Photographs); len(held) > 0 {
		return BrewerShown{Photograph: held[0].ID}
	}
	if drawn := d.Mechanisms.Drawn(v.Mechanism); len(drawn) > 0 {
		return BrewerShown{Drawn: &drawn[0], With: d.Mechanisms}
	}
	return BrewerShown{}
}

// OpenWay shows the group in a place among them; OpenBrewer the brewer in a place of the group showing.
func (d *Desk) OpenWay(at int) { d.SeeGroup(d.Groups.Of(groups.Brewing)[at].ID) }

func (d *Desk) OpenBrewer(at int) { d.SeeThing(d.Groups.One(d.page.Brewing.Way).Members[at]) }

// SeeWays shows all of the groups.
func (d *Desk) SeeWays() { d.page.Subject, d.page.Brewing.View = Brewing, AllWays }

// SeeRecipesOfTheWay shows the recipes of the group showing.
func (d *Desk) SeeRecipesOfTheWay() { d.SeeRecipesOf(d.page.Brewing.Way) }
