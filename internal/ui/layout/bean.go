package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Bean is the pages of the bean.
type Bean struct {
	Steps  Steps
	Step   Step
	Degree Degree
	Roasts Roasts
}

// Band is a row of cells side by side: their box, how large what is drawn in them is and the size of
// the names.
type Band struct {
	Box  image.Rectangle
	Art  float64
	Name int
}

// Steps is the page the subject opens on: two parts under their bars, each with cells and then the ways
// to more of it.
type Steps struct {
	CherryBar, HeatBar image.Rectangle
	Ways, After, Heat  Band
	Key                atlas.Column // of the layers
	More, HeatMore     []image.Rectangle
}

// Step is the page of one: the drawing of its stages with the names under them, then the layers. Top is
// where its words start and Under where they do under a drawing. Beside is how wide the photographs are
// that stand beside them, the widest first that leaves the words the size Read; none for those under them.
type Step struct {
	Title      atlas.Column
	Stages     image.Rectangle
	Round      float64
	Names, Key int
	Top, Under int
	Beside     []int
	Px, Read   int
}

// Degree is one degree of roast with all of them under it.
type Degree struct {
	Photo           image.Rectangle
	Words           atlas.Column
	Bar             image.Rectangle
	Near            atlas.Passage
	Worked          atlas.Passage
	All             []image.Rectangle
	Place           atlas.Column
	Earlier, Later  image.Rectangle
	Roasts, Article image.Rectangle
}

// Roasts is the chart of the measured roasts with its keys and its table. Coffees and Moments are where
// the lines of the keys start; empty where the table names both.
type Roasts struct {
	Title            atlas.Column
	Chart            image.Rectangle
	Coffees, Moments image.Rectangle
	Table            image.Rectangle
	First            int // the width of the first column of the table
	Step             int
	Foot             atlas.Column
}

func (g *Geometry) bean() {
	g.Bean = Bean{Steps: g.steps(), Step: g.step(), Degree: g.degree(), Roasts: g.roasts()}
}

// The bar over a part of a page.
const barTall = atlas.HeadBar

func (g *Geometry) steps() Steps {
	const gap, link = 12, 78
	x, w := g.Across()
	bar := func(y int) image.Rectangle { return rect(x, y, w, barTall) }
	if g.Wide() {
		const across = 5
		top := pageTop + barTall
		more := top + 586
		heat := more + link + gap + 2
		cells := heat + barTall
		return Steps{
			CherryBar: bar(pageTop), HeatBar: bar(heat), Key: column(x, top+346, w),
			Ways: Band{rect(x, top, w, 300), 1.2, 40}, After: Band{rect(x, top+366, w, 208), .92, 40}, Heat: Band{rect(x, cells, w, 220), .96, 40},
			More: atlas.Grid(rect(x, more, w, link), across, 1, gap), HeatMore: atlas.Grid(rect(x, cells+232, w, link), across, 1, gap),
		}
	}
	links := func(y int) []image.Rectangle {
		return append(atlas.Grid(rect(x, y, w, link), 3, 1, gap), atlas.Grid(rect(x, y+link+gap, w, link), 2, 1, gap)...)
	}
	top := pageTop + barTall
	more := top + 812
	heat := more + 2*(link+gap) + 6
	cells := heat + barTall
	return Steps{
		CherryBar: bar(pageTop), HeatBar: bar(heat), Key: column(x, top+470, w),
		Ways: Band{rect(x, top, w, 420), 1.62, 40}, After: Band{rect(x, top+494, w, 306), 1.12, 38}, Heat: Band{rect(x, cells, w, 340), 1.16, 37},
		More: links(more), HeatMore: links(cells + 352),
	}
}

func (g *Geometry) step() Step {
	x, w := g.Across()
	const stagesTop, named = 214, 34
	s := Step{Title: column(x, 196, w), Top: 196}
	if g.Wide() {
		s.Stages, s.Round, s.Beside, s.Px, s.Read = rect(x, stagesTop, w, 214), 84, []int{860, 700, 560, 420, 340}, 44, 38
	} else {
		s.Stages, s.Round, s.Px = rect(x, stagesTop, w, 220), 72, 46
	}
	s.Names = s.Stages.Max.Y + named
	s.Key = s.Stages.Max.Y + 138
	s.Under = s.Key + 68
	return s
}

func (g *Geometry) degree() Degree {
	const besidePhoto, arrow, all, gap = 40, 110, 11, 12
	x, w := g.Across()
	side := 600
	if g.Wide() {
		side = 640
	}
	words := column(x+side+besidePhoto, 222, w-side-besidePhoto)
	d := Degree{Photo: rect(x, pageTop, side, side), Words: words}
	strip := g.Along(1)[0]
	d.Earlier, d.Later = atlas.Ends(strip, arrow)
	d.Place = column(g.Width/2, strip.Min.Y+64, 260)
	button := 440
	if g.Wide() {
		button = 560
	}
	d.Roasts = rect(d.Earlier.Max.X+16, strip.Min.Y, button, strip.Dy())
	d.Article = rect(d.Later.Min.X-16-button, strip.Min.Y, button, strip.Dy())
	if g.Wide() {
		d.Bar = rect(words.X, 428, words.Room, barTall)
		d.Near = atlas.Passage{Column: column(words.X, 532, words.Room), Foot: 790, Px: 40}
		d.Worked = atlas.Passage{Column: column(x, 1146, w), Foot: g.End(), Px: 36}
		d.All = atlas.Grid(rect(x, 826, w, (w-gap*(all-1))/all), all, 1, gap)
		return d
	}
	d.Bar = rect(x, 774, w, barTall)
	d.Near = atlas.Passage{Column: column(x, 880, w), Foot: 1130, Px: 40}
	d.Worked = atlas.Passage{Column: column(words.X, 590, words.Room), Foot: 750, Px: 36}
	const first, small = 6, 20 // in the upper row; how much smaller than its place each is
	each := (w - gap*(first-1)) / first
	for i := range all {
		left, top := x+(each+gap)*i, 1146
		if i >= first {
			left, top = x+(each+gap)*(i-first)+(each+gap)/2, 1146+each+88
		}
		d.All = append(d.All, rect(left+small/2, top, each-small, each-small))
	}
	return d
}

func (g *Geometry) roasts() Roasts {
	const labels = 110
	x, w := g.Across()
	r := Roasts{Title: column(x, 196, w)}
	if g.Wide() {
		r.Chart = rect(x+labels, 250, 1250, 566)
		left := r.Chart.Max.X + 50
		r.Coffees = image.Rect(left, pageTop, x+w, 456)
		r.Moments = image.Rect(left, 474, x+w, 860)
		r.Table, r.First, r.Step = image.Rect(x, 888, x+w, 1180), 480, 46
		r.Foot = column(x, 1222, w)
		return r
	}
	r.Chart = rect(x+labels, 250, w-130, 720)
	r.Table, r.First, r.Step = image.Rect(x, 1046, x+w, 1550), 370, 88
	r.Foot = column(x, 1590, w)
	return r
}
