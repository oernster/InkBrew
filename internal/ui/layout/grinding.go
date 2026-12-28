package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Grinding is the pages of the grinders.
type Grinding struct {
	All    Grinders
	Drawn  Grinder // one with a drawing under its words
	Plain  Grinder // one with none, whose photograph is larger
	Grinds Grinds
}

// GrinderGroup is where the grinders worked in one way stand under their heading.
type GrinderGroup struct {
	Bar   image.Rectangle
	Tiles []image.Rectangle
	Px    int // the size of their names
}

// Burrs is where the two sorts of burr are drawn: the middle of each, how large a unit of them is and
// the baseline of their names.
type Burrs struct {
	Flat, Cone image.Point
	Unit       float64
	NameY      int
}

// Grinders is where all of them stand, by hand then by motor, with the burrs under them.
type Grinders struct {
	Groups   [2]GrinderGroup
	Bar, Box image.Rectangle
	Photo    image.Rectangle
	Burrs    Burrs
	Says     atlas.Column
	Lines    int // the most lines of what is said
	Px, Step int
	Key      [2]image.Point
}

// Grinder is where one stands: its photograph, what is known of it beside that and its words, under the photograph too
// where they run Under. Bar and what follows are of its drawing.
type Grinder struct {
	Photo   image.Rectangle
	Facts   atlas.Column
	Under   atlas.Column
	Bar     image.Rectangle // its top where the words leave it free
	Tall    int             // of what is under the bar
	Burrs   Burrs
	Says    atlas.Column
	Key     [2]image.Point
	Scale   atlas.Column // where it says that nothing is to scale
	Cut     image.Rectangle
	Foot    int // the lowest that what stands over the ways may reach
	WordsPx int
}

// Grinds is where the measured grinds stand: the chart, its key and the table with the starts of its columns.
type Grinds struct {
	TitleY    int
	Chart     image.Rectangle
	KeyY      int
	AsideY    int
	Columns   [5]int
	Row       int // from one row of the table to the next
	NotesDown int
	Extract   string // what the button to the experiment says
}

// The gap between tiles and how far in what stands in a box is.
const (
	tileGap  = 14
	boxInset = 12
)

// tiles are n tiles side by side in r.
func tiles(r image.Rectangle, n int) []image.Rectangle { return atlas.Grid(r, n, 1, tileGap) }

func (g *Geometry) grinding() {
	x, w := g.Across()
	g.Grinding = Grinding{All: g.grinders(x, w), Drawn: g.grinder(x, w), Plain: g.plainGrinder(x, w), Grinds: g.grinds(x, w)}
}

func (g *Geometry) grinders(x, w int) (of Grinders) {
	const top = atlas.PageTop
	bar := func(x, y, w int) image.Rectangle { return rect(x, y, w, atlas.HeadBar) }
	if g.Wide() {
		const (
			between, tall, under = 24, 706, 22
			first                = 3 // so many of the hand grinders stand in the first row
			photo, flat, cone    = 370, 610, 1010
			says, turned         = 1210, 330 // how far along; from one sample of the key to the next
			lines                = 4
		)
		half := (w - between) / 2
		for i := range of.Groups {
			at := x + i*(half+between)
			box := rect(at, top+atlas.HeadBar+tileGap, half, tall-atlas.HeadBar-tileGap)
			of.Groups[i] = GrinderGroup{Bar: bar(at, top, half), Tiles: tiles(box, 2), Px: atlas.LabelPx}
			if i == 0 {
				rows := atlas.Grid(box, 1, 2, tileGap)
				of.Groups[i].Tiles, of.Groups[i].Px = append(tiles(rows[0], first), tiles(rows[1], 2)...), atlas.SmallPx
			}
		}
		of.Bar = bar(x, top+tall+under, w)
		of.Box = image.Rect(x, of.Bar.Max.Y, x+w, g.End())
		mid := of.Box.Min.Y + of.Box.Dy()/2 - tileGap
		of.Photo = rect(x+boxInset, of.Box.Min.Y+boxInset, photo, of.Box.Dy()-2*boxInset)
		of.Burrs = Burrs{Flat: image.Pt(x+flat, mid), Cone: image.Pt(x+cone, mid), Unit: 1.16, NameY: of.Box.Max.Y - 16}
		of.Says, of.Lines = atlas.Column{X: x + says, Room: w - says - 20, TitleY: of.Box.Min.Y + 60}, lines
		of.Px, of.Step = atlas.SmallPx, 52
		of.Key = [2]image.Point{{X: x + says, Y: of.Box.Max.Y - 30}, {X: x + says + turned, Y: of.Box.Max.Y - 30}}
		return of
	}
	const (
		tall, between, under = 540, 20, 42
		flat, cone, photo    = 260, 690, 1010
		mid, names           = 148, 306 // from the top of the box
		turned               = 444
	)
	for i, n := range [2]int{5, 2} {
		y := top + i*(tall+between)
		of.Groups[i] = GrinderGroup{Bar: bar(x, y, w), Tiles: tiles(rect(x, y+atlas.HeadBar+tileGap, w, tall-atlas.HeadBar-tileGap), n), Px: [2]int{atlas.KeyPx, atlas.LabelPx}[i]}
	}
	of.Bar = bar(x, top+2*tall+under, w)
	of.Box = image.Rect(x, of.Bar.Max.Y, x+w, g.End())
	y := of.Box.Min.Y
	of.Photo = rect(x+photo, y+tileGap, w-photo-tileGap, 300)
	of.Burrs = Burrs{Flat: image.Pt(x+flat, y+mid), Cone: image.Pt(x+cone, y+mid), Unit: 1.2, NameY: y + names}
	of.Says, of.Lines = atlas.Column{X: x + 20, Room: w - 40, TitleY: y + 366}, 3
	of.Px, of.Step = atlas.KeyPx, 48
	of.Key = [2]image.Point{{X: x + 20, Y: of.Box.Max.Y - 24}, {X: x + 20 + turned, Y: of.Box.Max.Y - 24}}
	return of
}

// From a photograph to what stands beside it; the baseline of the first thing beside it.
const (
	besidePhoto = 40
	firstLine   = 46
)

func (g *Geometry) grinder(x, w int) (of Grinder) {
	const top, ways = atlas.PageTop, 152 // ways is what "See also" and its buttons take
	of.Foot = g.End() - ways
	if g.Wide() {
		const (
			wide, tall, under = 400, 582, 24
			flat, cone, says  = 200, 560, 780
			turned            = 444
		)
		of.Photo, of.WordsPx = rect(x, top, wide, tall), atlas.SmallPx
		of.Facts = atlas.Column{X: x + wide + besidePhoto, Room: w - wide - besidePhoto, TitleY: top + firstLine}
		of.Bar = rect(x, top+tall+under, w, atlas.HeadBar)
		y := of.Bar.Max.Y
		of.Tall = of.Foot - y
		mid := y + (of.Tall-44)/2 + 8
		of.Burrs = Burrs{Flat: image.Pt(x+flat, mid), Cone: image.Pt(x+cone, mid), Unit: 1.1, NameY: of.Foot - 12}
		of.Says = atlas.Column{X: x + says, Room: w - says, TitleY: y + 50}
		of.Key = [2]image.Point{{X: x + says, Y: of.Foot - 60}, {X: x + says + turned, Y: of.Foot - 60}}
		of.Scale = atlas.Column{X: x + says, Room: w - says, TitleY: of.Foot - 12}
		of.Cut = image.Rect(x, y+boxInset, x+says-besidePhoto, of.Foot-boxInset)
		return of
	}
	const (
		wide, tall, under, most = 460, 680, 56, 334
		flat, cone, key         = 230, 660, 920
	)
	of.Photo, of.WordsPx = rect(x, top, wide, tall), atlas.SmallPx
	of.Facts = atlas.Column{X: x + wide + besidePhoto, Room: w - wide - besidePhoto, TitleY: top + firstLine}
	of.Under = atlas.Column{X: x, Room: w, TitleY: top + tall + under}
	of.Tall = most
	of.Bar = rect(x, of.Foot-most-atlas.HeadBar, w, atlas.HeadBar)
	y := of.Bar.Max.Y
	mid := y + (most-44)/2 + boxInset
	of.Burrs = Burrs{Flat: image.Pt(x+flat, mid), Cone: image.Pt(x+cone, mid), Unit: 1.2, NameY: of.Foot - 4}
	of.Key = [2]image.Point{{X: x + key, Y: y + 84}, {X: x + key, Y: y + 146}}
	of.Scale = atlas.Column{X: x + key, Room: w - key, TitleY: y + 222}
	of.Cut = image.Rect(x, y+boxInset, x+key-besidePhoto, of.Foot-boxInset)
	return of
}

// plainGrinder is that of one with no drawing.
func (g *Geometry) plainGrinder(x, w int) (of Grinder) {
	const top = atlas.PageTop
	of.WordsPx = atlas.LabelPx
	if g.Wide() {
		const wide = 1000
		of.Photo = image.Rect(x, top, x+wide, g.End())
		of.Facts = atlas.Column{X: x + wide + besidePhoto, Room: w - wide - besidePhoto, TitleY: top + firstLine}
		return of
	}
	const tall, under = 1100, 62
	of.Photo = rect(x, top, w, tall)
	of.Facts = atlas.Column{X: x, Room: w, TitleY: top + tall + under}
	return of
}

func (g *Geometry) grinds(x, w int) Grinds {
	const (
		down, right, side = 46, 20, 90 // the title's baseline; what the chart leaves free beside it
		key, aside        = 98, 154    // from the chart's foot to the baselines of its key and of what is said of it
	)
	top, tall := 230, 340
	of := Grinds{TitleY: atlas.PageTop + down, Row: 48, NotesDown: 42, Extract: "Extraction in the Laboratory"}
	starts := [5]float64{0, .24, .46, .64, .82}
	if !g.Wide() {
		top, tall = 236, 720
		of.Row, of.NotesDown, of.Extract = 76, 56, "Extraction"
		starts = [5]float64{0, .235, .445, .61, .82}
	}
	of.Chart = rect(x+side, top, w-side-right, tall)
	of.KeyY, of.AsideY = of.Chart.Max.Y+key, of.Chart.Max.Y+aside
	for i, part := range starts {
		of.Columns[i] = x + int(part*float64(w))
	}
	return of
}
