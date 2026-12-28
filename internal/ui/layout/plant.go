package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Plant is the pages of the plant.
type Plant struct {
	// Groups are the five the subject opens on; Genus is where the words of the genus go beside them.
	Groups  []image.Rectangle
	Genus   image.Rectangle
	Species PlantList
	Things  PlantThings
	One     PlantSpecies
	Told    PlantTold
	Cherry  PlantCherry
}

// PlantList is the list of species: a bar, then rows down each column in turn over the line at its foot.
type PlantList struct {
	Bar     image.Rectangle
	Columns []image.Rectangle // each of its rows, column by column
	FootY   int
}

// PlantThings is a list of the plant's other things: the photographs from Top so high, Low of it for the
// words, then the rest in columns down to Foot.
type PlantThings struct {
	Page      image.Rectangle
	High, Low int
	Across    int // the columns of the rest
}

// PlantSpecies is the page of one species. Its parts go one under another: those beside the photograph, the
// ways on, then the map with its key.
type PlantSpecies struct {
	Photo image.Rectangle
	Facts atlas.Column // beside the photograph; without one they start at the page's edge
	Step  int
	Px    int
	Told  atlas.Column // beside the facts, else under them where TitleY is 0
	Size  int          // of what is told
	Map   image.Rectangle
	Key   atlas.Column // beside the map, else under it where TitleY is 0
	// Names are the columns of its other names and Areas where Kew's areas go.
	Names, Areas image.Rectangle
}

// PlantTold is the page of one subject told in words. Small is the photograph where the page has a story to
// tell too.
type PlantTold struct {
	Photo, Small image.Rectangle
	Room         image.Rectangle // of the page's parts
	Px           int             // of the words
}

// PlantCherry is the cherry cut through: its drawing, the middle of the cherry with how far it reaches and the
// line its numbers stand on, then the buttons of its layers and what goes under them.
type PlantCherry struct {
	Box         image.Rectangle
	X, Y, R     int
	NumberX     int
	Layers      image.Rectangle
	Photo       image.Rectangle
	Caption     image.Point // its middle in landscape, its left end in portrait
	Beside      atlas.Column
	Under       atlas.Column
	OthersTitle image.Point // where the page has room for one
	Others      image.Rectangle
}

func (g *Geometry) plant() {
	const (
		apart                 = 20
		barTall, listFoot     = 52, 60
		across, down, tall    = 3, 2, 8
		columnApart, cardHigh = 50, 400
	)
	x, w := g.Across()
	end := g.End()
	page := image.Rect(x, atlas.PageTop, x+w, end)
	p := Plant{Things: PlantThings{Page: page, High: cardHigh, Low: 0, Across: 4}, Species: PlantList{Bar: rect(x, atlas.PageTop, w, barTall), FootY: end - 2}}
	columns, a, d := 2, across, down
	if !g.Wide() {
		columns, a, d = 1, down, across
		p.Things.High, p.Things.Low, p.Things.Across = cardHigh+50, 38, 2
	}
	open := page // no buttons stand along the foot of the page the subject opens on
	open.Max.Y = g.Pager.Earlier.Max.Y
	boxes := atlas.Grid(open, a, d, apart)
	p.Groups, p.Genus = boxes[:len(boxes)-1], boxes[len(boxes)-1]
	rows := image.Rect(x, atlas.PageTop+barTall, x+w, end-listFoot)
	for _, c := range atlas.Grid(rows, columns, 1, columnApart) {
		p.Species.Columns = append(p.Species.Columns, atlas.Grid(c, 1, 2*tall/columns, 0)...)
	}
	if g.Wide() {
		p.One = PlantSpecies{
			Photo: rect(x, atlas.PageTop, 600, 600), Facts: atlas.Column{X: 690, Room: 660, TitleY: 190}, Step: 62, Px: 38, Told: atlas.Column{X: 1400, Room: 720, TitleY: 186}, Size: 38,
			Map: image.Rect(x, 0, 1380, end), Key: atlas.Column{X: 1420, Room: 700, TitleY: 38},
			Names: image.Rect(x, atlas.PageTop, 1060, end), Areas: image.Rect(1100, atlas.PageTop, x+w, end),
		}
		p.Told = PlantTold{Photo: rect(x, atlas.PageTop, 1000, 750), Small: rect(x, atlas.PageTop, 940, 705), Room: page, Px: 42}
		p.Cherry = PlantCherry{
			Box: rect(x, atlas.PageTop, 1080, 850), X: 510, Y: 556, R: 380, NumberX: 1030, Layers: rect(1150, atlas.PageTop, 970, 324),
			Photo: rect(1150, 500, 560, 420), Caption: image.Pt(1150, 970), Beside: atlas.Column{X: 1740, Room: 380, TitleY: 536}, Under: atlas.Column{X: x, Room: w, TitleY: 1054},
			OthersTitle: image.Pt(x, 1156), Others: rect(x, 1176, w, atlas.LeadTall),
		}
	} else {
		p.One = PlantSpecies{
			Photo: rect(x, atlas.PageTop, 600, 600), Facts: atlas.Column{X: 700, Room: 860, TitleY: 192}, Step: 72, Px: 40, Told: atlas.Column{X: x, Room: w}, Size: 40,
			Map: image.Rect(x, 0, x+w, end), Key: atlas.Column{X: x, Room: w},
			Names: rect(x, atlas.PageTop, w, 1040), Areas: image.Rect(x, 1220, x+w, end),
		}
		p.Told = PlantTold{Photo: rect(x, atlas.PageTop, 1040, 780), Small: rect(x, atlas.PageTop, 1000, 750), Room: page, Px: 46}
		p.Cherry = PlantCherry{
			Box: rect(x, atlas.PageTop, w, 850), X: 700, Y: 556, R: 385, NumberX: 1290, Layers: rect(x, 1020, w, 340),
			Photo: rect(x, 1384, 390, 293), Caption: image.Pt(480, 1676), Under: atlas.Column{X: 480, Room: 1080, TitleY: 1420}, Others: rect(x, 1730, w, atlas.LeadTall),
		}
	}
	g.Plant = p
}
