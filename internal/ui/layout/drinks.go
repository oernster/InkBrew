package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Drinks is the pages of the hot drinks and the cold ones: the groups each subject opens on, the list of
// one group and one drink.
type Drinks struct {
	Hot, Cold []DrinksPart
	One       OneDrink
}

// DrinksPart is where a group of drinks goes. Words and More have no room where none are shown.
type DrinksPart struct {
	Bar         image.Rectangle
	Words, More atlas.Column
	Cards       []DrinkPlace
	Ways        []image.Rectangle
}

// DrinkPlace is that of a drink among others. Beside is how much of its width the photograph takes with
// the names beside it; 0 where they stand under it.
type DrinkPlace struct {
	Box    image.Rectangle
	Beside int
}

// OneDrink is the page of a drink. Shown is the column of its photograph and Broad that of two; Facts is the
// one of what is told in a few words, in portrait beside the photograph. Words is where what is told goes: in
// landscape so far from the photographs, in portrait under them. Tallest is how tall a photograph may be;
// CupTall and StepsTall how tall those drawings are.
type OneDrink struct {
	Shown, Broad, Facts atlas.Column
	Apart               int
	Tallest             int
	CupTall, StepsTall  int
}

// drinksGap is between the parts of a page of drinks; drinksOver how much lower they reach than others do.
const (
	drinksGap  = 16
	cardsApart = 12
	drinksOver = 6
)

func (g *Geometry) drinks() {
	g.Drinks = Drinks{Hot: g.hotWide(), Cold: g.coldWide(), One: OneDrink{
		Shown: atlas.Column{X: atlas.Margin, Room: 700, TitleY: atlas.PageTop}, Broad: atlas.Column{X: atlas.Margin, Room: 1000, TitleY: atlas.PageTop},
		Apart: 40, Tallest: 640, CupTall: 620, StepsTall: 366,
	}}
	if !g.Wide() {
		g.Drinks = Drinks{Hot: g.hotTall(), Cold: g.coldTall(), One: OneDrink{
			Shown: atlas.Column{X: atlas.Side, Room: 760, TitleY: atlas.PageTop}, Broad: atlas.Column{X: atlas.Side, Room: 960, TitleY: atlas.PageTop},
			Apart: 40, Tallest: 620, CupTall: 650, StepsTall: 372,
		}}
	}
}

// drinksFoot is where the cards of the drinks end.
func (g *Geometry) drinksFoot() int { return g.End() + drinksOver }

// placed are cards of one kind in some boxes.
func placed(boxes []image.Rectangle, beside int) (out []DrinkPlace) {
	for _, b := range boxes {
		out = append(out, DrinkPlace{b, beside})
	}
	return out
}

// hotWide are three columns, a heading over two cards a row; the last drink has a row alone.
func (g *Geometry) hotWide() (out []DrinksPart) {
	const across, down, aside = 2, 3, 8
	x, w := g.Across()
	for _, c := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.drinksFoot()), down, 1, drinksGap) {
		bar := rect(c.Min.X, c.Min.Y, c.Dx(), atlas.HeadBar)
		boxes := atlas.Grid(image.Rect(c.Min.X, bar.Max.Y+cardsApart, c.Max.X, c.Max.Y), across, down, cardsApart)
		out = append(out, DrinksPart{Bar: bar, Cards: placed(boxes, 0)})
	}
	last := &out[len(out)-1]
	n := len(last.Cards) - 1
	alone := last.Cards[n-1].Box
	last.Cards = append(last.Cards[:n-1], DrinkPlace{alone.Union(last.Cards[n].Box), alone.Dx() - aside})
	return out
}

// hotTall are three bands, a heading over rows of three; the last two drinks share a row.
func (g *Geometry) hotTall() (out []DrinksPart) {
	const across, down, bands, apart, photo, broad = 3, 2, 3, 20, 218, 340
	x, w := g.Across()
	for _, c := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.drinksFoot()), 1, bands, apart) {
		bar := rect(c.Min.X, c.Min.Y, c.Dx(), atlas.HeadBar)
		boxes := atlas.Grid(image.Rect(c.Min.X, bar.Max.Y+cardsApart, c.Max.X, c.Max.Y), across, down, cardsApart)
		out = append(out, DrinksPart{Bar: bar, Cards: placed(boxes, photo)})
	}
	last := &out[bands-1]
	row := last.Cards[across].Box
	row.Max.X = c2(last.Cards)
	last.Cards = append(last.Cards[:across], placed(atlas.Grid(row, 2, 1, cardsApart), broad)...)
	return out
}

// c2 is the right edge of the last of some cards.
func c2(of []DrinkPlace) int { return of[len(of)-1].Box.Max.X }

// The cold drinks: how far a sentence stands under a heading, its lines and what follows it.
const (
	coldDown, ColdStep = 50, 49
	coldUp             = 16
	coldAcross         = 4
)

// coldCards are the two rows of the second group, under one line of words.
func (g *Geometry) coldCards(bar image.Rectangle) DrinksPart {
	const down = 2
	words := atlas.Column{X: bar.Min.X, Room: bar.Dx(), TitleY: bar.Max.Y + coldDown}
	boxes := atlas.Grid(image.Rect(bar.Min.X, words.TitleY+ColdStep-coldUp, bar.Max.X, g.drinksFoot()), coldAcross, down, cardsApart)
	return DrinksPart{Bar: bar, Words: words, Cards: placed(boxes, 0)}
}

// coldWide has what is brewed cold down the left, two cards over the ways to how it is made.
func (g *Geometry) coldWide() []DrinksPart {
	const thirds, lines, tall, wayTall, wayUp = 3, 6, 556, 78, 172
	x, w := g.Across()
	columns := atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.drinksFoot()), thirds, 1, drinksGap)
	left := columns[0]
	bar := rect(left.Min.X, left.Min.Y, left.Dx(), atlas.HeadBar)
	words := atlas.Column{X: left.Min.X, Room: left.Dx(), TitleY: bar.Max.Y + coldDown}
	top := words.TitleY + lines*ColdStep - coldUp
	ways := image.Rect(left.Min.X, g.drinksFoot()-wayUp, left.Max.X, g.drinksFoot()-(wayUp-2*wayTall-cardsApart))
	return []DrinksPart{
		{Bar: bar, Words: words, Cards: placed(atlas.Grid(rect(left.Min.X, top, left.Dx(), tall), 2, 1, drinksGap), 0), Ways: atlas.Grid(ways, 1, 2, cardsApart)},
		g.coldCards(rect(columns[1].Min.X, left.Min.Y, columns[2].Max.X-columns[1].Min.X, atlas.HeadBar)),
	}
}

// coldTall has what is brewed cold over the rest: two cards with words and the ways beside them.
func (g *Geometry) coldTall() []DrinksPart {
	const lines, wide, tall, wayTall, wayUp, moreX, moreDown, next = 3, 360, 420, 78, 168, 776, 40, 24
	x, w := g.Across()
	bar := rect(x, atlas.PageTop, w, atlas.HeadBar)
	words := atlas.Column{X: x, Room: w, TitleY: bar.Max.Y + coldDown}
	top := words.TitleY + lines*ColdStep - coldUp
	ways := rect(x+moreX, top+tall-wayUp, w-moreX, 2*wayTall+cardsApart)
	return []DrinksPart{
		{
			Bar: bar, Words: words, More: atlas.Column{X: x + moreX, Room: w - moreX, TitleY: top + moreDown},
			Cards: placed(atlas.Grid(rect(x, top, 2*wide+drinksGap, tall), 2, 1, drinksGap), 0), Ways: atlas.Grid(ways, 1, 2, cardsApart),
		},
		g.coldCards(rect(x, top+tall+next, w, atlas.HeadBar)),
	}
}

// DrinksOf are the places of a page of the list of so many drinks, larger where there are few.
func (g Geometry) DrinksOf(n int) []image.Rectangle {
	const few, some, many = 2, 6, 12
	across, down := 4, 3
	switch {
	case n <= few:
		across, down = few, 1
	case n <= some:
		across, down = some/few, few
	}
	if !g.Wide() && n > few {
		across, down = down, across
	}
	x, w := g.Across()
	return atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.drinksFoot()), across, down, drinksGap)
}
