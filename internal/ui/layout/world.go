package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// World is the pages of the countries that grow coffee.
type World struct {
	Harvests  Harvests
	Countries Countries
	Country   Country
	Figures   Figures
	Fit       Fit
}

// Lines are rows of words from the baseline of the first, Step apart.
type Lines struct {
	atlas.Column
	Step int
}

// Row is the baseline of one of them.
func (l Lines) Row(i int) int { return l.TitleY + l.Step*i }

// Harvests is the map of a year. Above is where the whole world is drawn over it; empty where there is
// no room for both. Largest are the lines of the largest harvests, each a column of its own; Rule is a
// line over them, 0 for none.
type Harvests struct {
	Map, Above image.Rectangle
	Year       image.Rectangle
	Total      atlas.Column
	Key        Lines
	Heading    atlas.Column
	Largest    []atlas.Column
	Rule       int
}

// Countries is the list: the year with what it is sorted by beside or under it, then Rows lines from
// Top down. Name is the room of a name.
type Countries struct {
	Year            image.Rectangle
	Sort            atlas.Column
	Sorts           []image.Rectangle
	Top, Rows, Name int
}

// Country is one: its map, the key to its places, its harvest and the ways on. Words is the lowest its
// words go. Columns is how many columns the key has where there are many places.
type Country struct {
	Map     image.Rectangle
	Key     Lines
	Columns int
	Words   int
	Harvest image.Rectangle
	Ways    []image.Rectangle
}

// Figures are the four charts and the line of the key under them.
type Figures struct {
	Panels []image.Rectangle
	Key    int
}

// Fit is what does not fit together: the two figures, the sentence under them, the chart with the lines
// of its key and the table of some years.
type Fit struct {
	Figures []image.Rectangle
	Says    atlas.Column
	Chart   image.Rectangle
	Key     []int
	Table   image.Rectangle
	Rows    int
}

// pageTop is the top of a page's parts.
const pageTop = 150

func (g *Geometry) world() {
	if g.Wide() {
		g.World = g.worldWide()
	} else {
		g.World = g.worldTall()
	}
	x, w := g.Across()
	across, down, apart := 1, 4, 0
	if g.Wide() {
		across, down, apart = 2, 2, 60
	}
	const foot, keyUp = 56, 6
	g.World.Figures.Key = g.End() - keyUp
	area := image.Rect(x, pageTop, x+w, g.End()-foot)
	for _, r := range atlas.Grid(area, across, 1, apart) {
		g.World.Figures.Panels = append(g.World.Figures.Panels, atlas.Grid(r, 1, down, 0)...)
	}
	if g.Wide() { // from left to right, then down
		p := g.World.Figures.Panels
		p[1], p[2] = p[2], p[1]
	}
}

// largest are n lines of the largest harvests from a column down.
func largest(c atlas.Column, n, step int) (out []atlas.Column) {
	for i := range n {
		out = append(out, atlas.Column{X: c.X, Room: c.Room, TitleY: c.TitleY + step*i})
	}
	return out
}

func column(x, y, room int) atlas.Column { return atlas.Column{X: x, TitleY: y, Room: room} }

func (g *Geometry) worldWide() World {
	x, w := g.Across()
	return World{
		Harvests: Harvests{
			Map: rect(x, pageTop, w, 744), Year: rect(x, 920, 580, 92), Total: column(x, 1074, 620), Key: Lines{column(700, 952, 580), 48},
			Heading: column(1370, 952, 750), Largest: largest(column(1370, 1004, 750), 6, 48),
		},
		Countries: Countries{Year: rect(x, pageTop, 560, 88), Sort: column(650, 206, 180), Sorts: atlas.Row(840, pageTop, 1280, 88, 4), Top: 306, Rows: 10, Name: 640},
		Country: Country{
			Map: rect(x, pageTop, w, 548), Key: Lines{column(x, 752, 1310), 50}, Columns: 3, Words: 1080, Harvest: rect(1380, 750, 740, 270),
			Ways: atlas.Grid(rect(x, 1092, w, 170), 2, 2, 14),
		},
		Fit: Fit{
			Figures: atlas.Grid(rect(x, pageTop, 1300, 210), 2, 1, 24), Says: column(x, 426, 1300), Chart: rect(x, 540, 1300, 670), Key: []int{1246},
			Table: image.Rect(1390, pageTop, x+w, g.End()), Rows: 11,
		},
	}
}

func (g *Geometry) worldTall() World {
	x, w := g.Across()
	return World{
		Harvests: Harvests{
			Above: rect(x, pageTop, w, 552), Map: rect(x, 720, w, 560), Year: rect(830, 1298, 730, 92), Total: column(830, 1448, 730), Key: Lines{column(x, 1330, 700), 50},
			Heading: column(x, 1714, 700), Largest: append(largest(column(x, 1764, 700), 2, 50), largest(column(830, 1714, 730), 3, 50)...), Rule: 1666,
		},
		Countries: Countries{Year: rect(x, pageTop, w, 88), Sort: column(x, 312, 180), Sorts: atlas.Row(250, 254, 1310, 88, 4), Top: 408, Rows: 14, Name: 480},
		Country: Country{
			Map: rect(x, pageTop, w, 552), Key: Lines{column(x, 758, w), 54}, Columns: 2, Words: 1310, Harvest: rect(x, 1376, w, 200),
			Ways: atlas.Grid(rect(x, 1650, w, 170), 2, 2, 14),
		},
		Fit: Fit{
			Figures: atlas.Grid(rect(x, pageTop, w, 210), 2, 1, 24), Says: column(x, 426, w), Chart: rect(x, 540, w, 490), Key: []int{1066, 1116},
			Table: image.Rect(x, 1156, x+w, g.End()), Rows: 8,
		},
	}
}
