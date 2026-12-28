package paint

import (
	"image"
	"math"

	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/ui/theme"
)

// moleculeWhole draws a molecule in the middle of r: every atom, the hydrogens too, where its record puts it
// with its sign on it (FR-055).
func (s *sheet) moleculeWhole(r image.Rectangle, of *molecules.Molecule) {
	const (
		around             = 45  // what the outermost atoms need round their middles
		unit               = 150 // how long a bond of one is that the sizes below are for
		large, small       = 38, 26
		bond, apart, least = 9, 9, 4
		largePx, smallPx   = 44, 32
		drop               = .36
		hydrogen           = "H"
	)
	low, high := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, a := range of.Atoms {
		low, high = [2]float64{min(low[0], a.X), min(low[1], a.Y)}, [2]float64{max(high[0], a.X), max(high[1], a.Y)}
	}
	r = r.Inset(around)
	k := min(float64(r.Dx())/(high[0]-low[0]), float64(r.Dy())/(high[1]-low[1]))
	size := k / unit
	at := func(a *molecules.Atom) [2]float64 {
		return [2]float64{float64(r.Min.X+r.Max.X)/2 + (a.X-(low[0]+high[0])/2)*k, float64(r.Min.Y+r.Max.Y)/2 - (a.Y-(low[1]+high[1])/2)*k}
	}
	for _, b := range of.Bonds {
		from, to := at(of.Atom(b.From)), at(of.Atom(b.To))
		cos, sin, _ := atlas.Along(from, to)
		sides := []float64{0}
		if b.Order == 2 {
			sides = []float64{-apart * size, apart * size}
		}
		for _, off := range sides {
			s.Line(from[0]-sin*off, from[1]+cos*off, to[0]-sin*off, to[1]+cos*off, max(least, bond*size), theme.Black)
		}
	}
	for i := range of.Atoms {
		a := &of.Atoms[i]
		round, px := large*size, largePx
		if a.Sign == hydrogen {
			round, px = small*size, smallPx
		}
		where := at(a)
		s.atom(where[0], where[1], round, a.Sign, px, int(float64(px)*drop))
	}
}

// door draws a way to what was measured: what stands behind it in small, over its name.
func (s *sheet) door(r image.Rectangle, i int, of application.Door, page application.CaffeinePage) {
	const (
		wide, down, up  = 300, 24, 144
		nameUp, underUp = 62, 20
		inside, underPx = 15, atlas.AxisPx
		namePx, leastPx = atlas.SmallPx, atlas.AxisPx
	)
	s.Card(r)
	mid := (r.Min.X + r.Max.X) / 2
	art := image.Rect(mid-wide/2, r.Min.Y+down, mid+wide/2, r.Max.Y-up+down)
	switch i {
	case 0:
		s.doorOfBars(art)
	case 1:
		s.doorOfBeans(art)
	case 2:
		s.doorOfAnEspresso(art, page.Curve)
	default:
		s.doorOfDecaf(art)
	}
	room := r.Dx() - inside - inside
	s.Shrunk(of.Name, image.Pt(mid, r.Max.Y-nameUp), room, canvas.SansBold, canvas.Middle, namePx, leastPx)
	s.Label(of.Under, image.Pt(mid, r.Max.Y-underUp), room, underPx, canvas.Sans, canvas.Middle)
	s.Spot(r, SeeDoor, i)
}

// doorOfBars is a chart of a study.
func (s *sheet) doorOfBars(r image.Rectangle) {
	const edge, line, share, aside = 4, 5, .8, .1
	tall := []float64{.55, .8, .45, 1, .7}
	each := float64(r.Dx()) / float64(len(tall))
	for k, v := range tall {
		x := float64(r.Min.X) + each*(float64(k)+aside)
		s.filledBox(image.Rect(int(x), r.Max.Y-int(v*float64(r.Dy())), int(x+share*each), r.Max.Y), sideFill[application.PlainBar], edge)
	}
	s.Line(float64(r.Min.X), float64(r.Max.Y), float64(r.Max.X), float64(r.Max.Y), line, theme.Black)
}

// doorOfBeans is three beans, each leaning, with the line along its middle.
func (s *sheet) doorOfBeans(r image.Rectangle) {
	const (
		apart, lower     = .3, .12
		wide, tall, lean = .13, .36, 18
		edge, seam       = 5, 6
		steps, bend      = 40, .27
	)
	sin, cos := math.Sincos(lean * math.Pi / 180)
	for k := -1.; k <= 1; k++ {
		x, y := float64(r.Min.X+r.Max.X)/2+k*apart*float64(r.Dx()), float64(r.Min.Y)+float64(r.Dy())*.5
		if k == 0 {
			y += lower * float64(r.Dy())
		}
		a, b := wide*float64(r.Dx()), tall*float64(r.Dy())
		turned := func(u, v float64) [2]float64 { return [2]float64{x + u*cos - v*sin, y + u*sin + v*cos} }
		var round, middle [][2]float64
		for i := range steps {
			up, along := math.Sincos(2 * math.Pi * float64(i) / steps)
			round = append(round, turned(a*along, b*up))
			down := 2*float64(i)/(steps-1) - 1
			middle = append(middle, turned(-a*bend*math.Sin(down*math.Pi), b*down))
		}
		s.Polygon(round, theme.Shaded)
		screens.Strokes(s.Canvas, theme.Black, edge, atlas.Closed(round))
		screens.Strokes(s.Canvas, theme.Black, seam, middle)
	}
}

// doorOfAnEspresso is one as it ran, part by part.
func (s *sheet) doorOfAnEspresso(r image.Rectangle, of []caffeine.Fraction) {
	const (
		most, strongest = 60., 10.
		axis, line      = 5, 4
		round, edge     = 13, 4
	)
	var points [][2]float64
	for _, p := range of {
		points = append(points, [2]float64{float64(r.Min.X) + p.Middle/most*float64(r.Dx()), float64(r.Max.Y) - p.Caffeine/strongest*float64(r.Dy())})
	}
	low, high := [2]float64{float64(r.Min.X), float64(r.Min.Y)}, [2]float64{float64(r.Max.X), float64(r.Max.Y)}
	screens.Strokes(s.Canvas, theme.Black, axis, [][2]float64{low, {low[0], high[1]}, high})
	s.Dashed(points, line, atlas.Dashes{On: 12, Off: 9}, theme.Black)
	for _, p := range points {
		s.Disc(p[0], p[1], round+edge/2, theme.Black)
		s.Disc(p[0], p[1], round-edge/2, theme.PartCaffeine)
	}
}

// doorOfDecaf is a glass with much in it and one with little left, an arrow between them.
func (s *sheet) doorOfDecaf(r image.Rectangle) {
	const (
		widest, share, first, next = 130, .34, .08, .52
		full, edge, level          = .8, 7, 4
		inside, round, ring        = 8, 9, 3
		much, across, little       = 12, 3, 1
		shaft, head, from, broad   = 7, 24, 34, .66
	)
	wide := min(int(share*float64(r.Dx())), widest)
	for k, n := range []int{much, little} {
		x := r.Min.X + int((first+next*float64(k))*float64(r.Dx()))
		top := r.Max.Y - int(full*float64(r.Dy()))
		drink := image.Rect(x, top, x+wide, r.Max.Y)
		s.Fill(drink, theme.Shaded)
		s.Line(float64(x), float64(top), float64(x+wide), float64(top), level, theme.Black)
		columns := min(n, across)
		for _, b := range atlas.Grid(drink.Inset(inside), columns, n/columns, 0) {
			cx, cy := float64(b.Min.X+b.Max.X)/2, float64(b.Min.Y+b.Max.Y)/2
			s.Disc(cx, cy, round+ring/2., theme.Black)
			s.Disc(cx, cy, round-ring/2., theme.White)
		}
		s.openGlass(image.Rect(x, r.Min.Y, x+wide, r.Max.Y), edge)
	}
	mid, y := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y)+.55*float64(r.Dy())
	a, b := [2]float64{mid - from, y}, [2]float64{mid + from, y}
	tip, base := atlas.Tipped(a, b, head, broad)
	s.Line(a[0], a[1], base[0], base[1], shaft, theme.Black)
	s.Polygon(tip, theme.Black)
}
