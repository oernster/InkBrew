package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Brewing is the pages of the brewers and the recipes.
type Brewing struct {
	Ways   image.Rectangle // all of the tiles of the groups
	Across int             // how many of them stand side by side
	Brewer Brewer
	List   RecipeList
	Recipe Recipe
	// Choices is how many brewers to choose from stand side by side.
	Choices int
}

// Brewer is the page of one: the sizes of its picture, of its rows and of its figures. The page
// places them from its foot up, for how many there are of each is the brewer's.
type Brewer struct {
	// Picture is that of a page with figures, Larger that of one with none, Largest that of one of
	// which nothing is told and Lying that of instant coffee.
	Picture, Larger, Largest, Lying image.Point
	// Figure is from one figure to the next, ValueX how far in its value stands.
	Figure, ValueX, FromPx int
	Line                   int   // from one recipe of instant coffee to the next
	Columns                []int // where those start
	OneRow                 bool  // the ways of instant coffee stand in one
}

// RecipeList is the list of the recipes.
type RecipeList struct {
	Tabs    image.Rectangle
	HeadY   int // the baseline of the names of the columns
	RuleY   int
	Lines   []image.Rectangle // the lines of a page
	Columns []int             // where the values start; on a wide page also where each is from
	Choose  image.Rectangle   // the button to the choice of a brewer
	Place   image.Point       // the middle of the baseline of which page it is
	Before  image.Rectangle
	After   image.Rectangle
}

// Recipe is the page of one: the height of its boxes, the size of its photograph, from row to row and
// how many columns its steps stand in.
type Recipe struct {
	Tall, NameY, ValueY, ValuePx int
	Photo                        image.Point
	Row, StepsAcross, Step       int
	OneRow                       bool // its ways have no words over them
}

const tileApart = 16 // between the tiles of the brewers

func (g *Geometry) brewing() {
	x, w := g.Across()
	b := Brewing{Ways: rect(x, atlas.PageTop, w, g.End()-atlas.PageTop), Across: 2, Choices: 3}
	b.Brewer = Brewer{
		Picture: image.Pt(560, 700), Larger: image.Pt(700, 880), Largest: image.Pt(860, 1100), Lying: image.Pt(640, 480),
		Figure: 86, ValueX: 230, FromPx: 34, Line: 88, Columns: []int{0, 285, 555, 795, 1110},
	}
	b.Recipe = Recipe{Tall: 178, NameY: 46, ValueY: 134, ValuePx: 80, Photo: image.Pt(534, 400), Row: 68, StepsAcross: 1, Step: 76}
	lines, columns := 16, []int{330, 556, 806, 965, 1186}
	if g.Wide() {
		b.Across, b.Choices = 3, 5
		b.Brewer = Brewer{
			Picture: image.Pt(500, 560), Larger: image.Pt(700, 800), Largest: image.Pt(1200, 1100), Lying: image.Pt(560, 420),
			Figure: 62, ValueX: 260, FromPx: 36, Line: 54, Columns: []int{0, 416, 832, 1206, 1622}, OneRow: true,
		}
		b.Recipe = Recipe{Tall: 132, NameY: 38, ValueY: 110, ValuePx: 74, Photo: image.Pt(424, 318), Row: 54, StepsAcross: 2, Step: 62, OneRow: true}
		lines, columns = 12, []int{490, 740, 980, 1160, 1480, 1800}
	}
	b.List = g.recipeList(lines, columns)
	g.Brewing = b
}

func (g *Geometry) recipeList(lines int, columns []int) RecipeList {
	const (
		tabs, heads, rule, under = 84, 280, 296, 6
		choose, middle, down     = .42, .69, 64 // parts of the width; the words' baseline from the top of the strip
		arrow, apart             = 110, 16
	)
	x, w := g.Across()
	top := rule + under
	strip := g.Along(1)[0]
	l := RecipeList{Tabs: rect(x, atlas.PageTop, w, tabs), HeadY: heads, RuleY: rule, Columns: columns}
	l.Lines = atlas.Grid(rect(x, top, w, g.End()-top), 1, lines, 0)
	l.Choose = rect(x, strip.Min.Y, int(choose*float64(w)), strip.Dy())
	l.Place = image.Pt(x+int(middle*float64(w)), strip.Min.Y+down)
	_, l.After = atlas.Ends(strip, arrow)
	l.Before = l.After.Sub(image.Pt(arrow+apart, 0))
	return l
}

// Tiles are places for so many brewers that fill the page, side by side in rows as even as their
// number lets them be. A row of fewer fills the width too: the
// last one, on a tall page of many the second, where a brewer with no picture stands that has most to say.
func (b Brewing) Tiles(n int, wide bool) (out []image.Rectangle) {
	across := map[bool][]struct{ most, across int }{
		true:  {{4, 2}, {6, 3}, {8, 4}},
		false: {{10, 2}},
	}
	columns := map[bool]int{true: 5, false: 3}[wide]
	for _, c := range across[wide] {
		if n <= c.most {
			columns = c.across
			break
		}
	}
	var rows []int
	for left := n; left > 0; left -= columns {
		rows = append(rows, min(left, columns))
	}
	if last := len(rows) - 1; !wide && columns > b.Across {
		rows[1], rows[last] = rows[last], rows[1]
	}
	for i, down := range atlas.Grid(b.Ways, 1, len(rows), tileApart) {
		out = append(out, atlas.Grid(down, rows[i], 1, tileApart)...)
	}
	return out
}

// Groups are the places of the tiles of so many groups.
func (b Brewing) Groups(n int) []image.Rectangle {
	return atlas.Grid(b.Ways, b.Across, (n+b.Across-1)/b.Across, tileApart)[:n]
}
