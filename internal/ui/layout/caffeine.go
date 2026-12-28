package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Caffeine is the pages of caffeine and what was measured of it.
type Caffeine struct {
	First    CaffeineFirst
	Told     ToldOfCaffeine
	Studies  Studies
	Study    Study
	Many     ManyBars
	Value    OneValue
	Espresso Espresso
	Gaps     []Gap
}

// CaffeineFirst is the page the subject opens on: the molecule in its box, its figures in columns, the words
// and the doors.
type CaffeineFirst struct {
	Molecule  image.Rectangle
	Facts     []atlas.Column
	Words     atlas.Column
	WordsStep int
	Doors     []image.Rectangle
}

// ToldOfCaffeine is a subject of its own words: its photograph with the figures under it or beside it and the
// words, which stand under the figures where they have no baseline of their own; they have the whole page where
// there is no photograph.
type ToldOfCaffeine struct {
	Photo        image.Rectangle
	Facts, Words atlas.Column
	Alone        atlas.Column
}

// Studies is their list: the two tabs, the baseline of the heads and the lines, whose second and third columns
// start at Of and end at the right.
type Studies struct {
	Tabs   []image.Rectangle
	HeadsY int
	Rows   []image.Rectangle
	OfX    int
}

// Study is a chart with a name for each bar. Chart is its column, Foot where it and what is written under it
// end and Tallest how tall a bar's place may be. Shared is where what all of them share goes; TitleY is 0 where
// that is under the chart.
type Study struct {
	Chart         atlas.Column
	Foot, Tallest int
	Shared        atlas.Column
}

// ManyBars is a chart of upright bars in so many lines. Under is what stands below them on the left and
// Words what stands beside that, else under it.
type ManyBars struct {
	Chart       atlas.Column
	Lines, Tall int
	Under       atlas.Column
	Words       atlas.Column
}

// OneValue is a value's page: the box of the value, the strip of its study under it, what its source gives and
// the words.
type OneValue struct {
	Box   image.Rectangle
	Strip atlas.Column // no title baseline where the strip stands under what the source gives
	Facts atlas.Column
	Step  int
	Words atlas.Column
}

// Espresso is the four dials, the two charts, the table and the cups with the words.
type Espresso struct {
	Dials         []image.Rectangle
	Charts        []image.Rectangle
	TableY        int
	Table, Beside atlas.Column
}

// Gap is the card of a drink that is missing, with where it is drawn, its name, its words and its ways.
type Gap struct {
	Card, Pot   image.Rectangle
	Name, Words atlas.Column
	Middled     bool // the name stands in the middle
	Ways        image.Rectangle
	Across      int // the ways in a row
}

// The parts of these pages that both layouts share.
const (
	tabTall, tabGap     = 88, 16
	studiesTop          = 300
	studiesHeads        = 284
	studiesUp           = 56
	chartTitle          = 200
	doorsApart          = 20
	cardIn              = 24
	gapsTop, gapsApart  = 240, 24
	dialTall, dialsDown = 108, 16
)

func (g *Geometry) caffeine() {
	x, w := g.Across()
	g.Caffeine = Caffeine{
		Studies: g.studies(),
		Gaps:    g.gaps(),
	}
	if g.Wide() {
		g.caffeineWide(&g.Caffeine, x, w)
	} else {
		g.caffeineTall(&g.Caffeine, x, w)
	}
}

func (g *Geometry) caffeineWide(c *Caffeine, x, w int) {
	const molecule, tall, beside, factsY, wordsY = 1060, 720, 1140, 200, 374
	c.First = CaffeineFirst{
		Molecule: rect(x, atlas.PageTop, molecule, tall),
		Facts:    []atlas.Column{{X: beside, Room: x + w - beside, TitleY: factsY}, {X: beside, Room: x + w - beside, TitleY: factsY + 80}},
		Words:    atlas.Column{X: beside, Room: x + w - beside, TitleY: wordsY}, WordsStep: 54,
		Doors: atlas.Grid(image.Rect(x, atlas.PageTop+tall+cardIn, x+w, g.End()), 4, 1, doorsApart),
	}
	c.Told = ToldOfCaffeine{
		Photo: rect(x, atlas.PageTop, 860, 700), Facts: atlas.Column{X: x, Room: 860, TitleY: 904},
		Words: atlas.Column{X: 950, Room: x + w - 950, TitleY: 194}, Alone: atlas.Column{X: x, Room: w, TitleY: 210},
	}
	c.Study = Study{Chart: atlas.Column{X: x, Room: 1360, TitleY: chartTitle}, Foot: g.End() - 8, Tallest: 150, Shared: atlas.Column{X: 1450, Room: x + w - 1450, TitleY: atlas.PageTop}}
	c.Many = ManyBars{
		Chart: atlas.Column{X: x, Room: w, TitleY: chartTitle}, Lines: 1, Tall: 560,
		Under: atlas.Column{X: x, Room: 1000}, Words: atlas.Column{X: 1100, Room: x + w - 1100},
	}
	c.Value = OneValue{
		Box: rect(x, atlas.PageTop, 1000, 340), Strip: atlas.Column{X: x, Room: 1000, TitleY: 578}, Words: atlas.Column{X: x, Room: 1000},
		Facts: atlas.Column{X: 1090, Room: x + w - 1090, TitleY: atlas.PageTop}, Step: 74,
	}
	const chart, high, aside, apart, down = 920, 440, 110, 130, 74
	dials := atlas.Grid(rect(x, atlas.PageTop, w, dialTall), 4, 1, doorsApart)
	y := dials[0].Max.Y + dialsDown + down
	table := y + high + 116
	c.Espresso = Espresso{
		Dials: dials, Charts: []image.Rectangle{rect(x+aside, y, chart, high), rect(x+aside+chart+apart, y, chart, high)},
		TableY: table, Table: atlas.Column{X: x, Room: 1080}, Beside: atlas.Column{X: 1180, Room: 940},
	}
}

func (g *Geometry) caffeineTall(c *Caffeine, x, w int) {
	const tall, factsDown, wordsDown, doors, second = 700, 66, 146, 560, 780
	foot := atlas.PageTop + tall
	c.First = CaffeineFirst{
		Molecule: rect(x, atlas.PageTop, w, tall),
		Facts:    []atlas.Column{{X: x, Room: w - second, TitleY: foot + factsDown}, {X: x + second, Room: w - second, TitleY: foot + factsDown}},
		Words:    atlas.Column{X: x, Room: w, TitleY: foot + wordsDown}, WordsStep: 50,
		Doors: atlas.Grid(image.Rect(x, g.End()-doors, x+w, g.End()), 2, 2, doorsApart),
	}
	c.Told = ToldOfCaffeine{
		Photo: rect(x, atlas.PageTop, w, 600), Facts: atlas.Column{X: x, Room: w, TitleY: 812},
		Words: atlas.Column{X: x, Room: w}, Alone: atlas.Column{X: x, Room: w, TitleY: 210},
	}
	c.Study = Study{Chart: atlas.Column{X: x, Room: w, TitleY: chartTitle}, Tallest: 96, Shared: atlas.Column{X: x, Room: w}}
	c.Many = ManyBars{
		Chart: atlas.Column{X: x, Room: w, TitleY: chartTitle}, Lines: 2, Tall: 400,
		Under: atlas.Column{X: x, Room: w}, Words: atlas.Column{X: x, Room: w},
	}
	c.Value = OneValue{
		Box: rect(x, atlas.PageTop, w, 300), Strip: atlas.Column{X: x, Room: w}, Words: atlas.Column{X: x, Room: w},
		Facts: atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + 300 + cardIn}, Step: 56,
	}
	const chart, high, aside, apart, down = 1390, 290, 110, 146, 74
	dials := atlas.Grid(rect(x, atlas.PageTop, w, 2*dialTall+dialsDown), 2, 2, dialsDown)
	y := dials[3].Max.Y + dialsDown + down
	c.Espresso = Espresso{
		Dials: dials, Charts: []image.Rectangle{rect(x+aside, y, chart, high), rect(x+aside, y+high+apart, chart, high)},
		TableY: y + 2*high + apart + 72, Table: atlas.Column{X: x, Room: w}, Beside: atlas.Column{X: x, Room: w},
	}
}

func (g *Geometry) studies() Studies {
	const wideRows, tallRows, wideOf, tallOf = 8, 15, 1000, 800
	x, w := g.Across()
	rows, of := wideRows, wideOf
	if !g.Wide() {
		rows, of = tallRows, tallOf
	}
	return Studies{
		Tabs: atlas.Grid(rect(x, atlas.PageTop, w, tabTall), 2, 1, tabGap), HeadsY: studiesHeads,
		Rows: atlas.Grid(image.Rect(x, studiesTop, x+w, g.End()-studiesUp), 1, rows, 0), OfX: x + of,
	}
}

// gaps are three cards: side by side with the pot over the words, else one over another with it beside them.
func (g *Geometry) gaps() (out []Gap) {
	const (
		cards                                          = 3
		potIn, potDown, potTall                        = 60, 30, 270
		nameDown, wordsDown                            = 362, 62
		inside                                         = 28
		sideX, sideDown, sideWide, sideTall            = 20, 90, 330, 300
		besideX, besideName, besideWords, besideInside = 380, 62, 60, 30
	)
	x, w := g.Across()
	if g.Wide() {
		for _, c := range atlas.Grid(image.Rect(x, gapsTop, x+w, g.End()), cards, 1, gapsApart) {
			out = append(out, Gap{
				Card: c, Pot: rect(c.Min.X+potIn, c.Min.Y+potDown, c.Dx()-2*potIn, potTall), Middled: true, Across: 1,
				Name:  atlas.Column{X: (c.Min.X + c.Max.X) / 2, Room: c.Dx() - inside - inside, TitleY: c.Min.Y + nameDown},
				Words: atlas.Column{X: c.Min.X + inside, Room: c.Dx() - inside - inside, TitleY: c.Min.Y + nameDown + wordsDown},
				Ways:  image.Rect(c.Min.X+cardIn, 0, c.Max.X-cardIn, c.Max.Y-cardIn),
			})
		}
		return out
	}
	for _, c := range atlas.Grid(image.Rect(x, gapsTop, x+w, g.End()), 1, cards, gapsApart) {
		out = append(out, Gap{
			Card: c, Pot: rect(c.Min.X+sideX, c.Min.Y+sideDown, sideWide, sideTall), Across: 2,
			Name:  atlas.Column{X: c.Min.X + besideX, Room: c.Dx() - besideX - besideInside, TitleY: c.Min.Y + besideName},
			Words: atlas.Column{X: c.Min.X + besideX, Room: c.Dx() - besideX - besideInside, TitleY: c.Min.Y + besideName + besideWords},
			Ways:  image.Rect(c.Min.X+besideX, 0, c.Max.X-cardIn, c.Max.Y-cardIn),
		})
	}
	return out
}
