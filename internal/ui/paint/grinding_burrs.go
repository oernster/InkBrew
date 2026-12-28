package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/ui/theme"
)

// sketch is a small drawing in units of its own about a middle.
type sketch struct {
	*sheet
	x, y, unit float64
}

func (k sketch) at(a, b float64) [2]float64 { return [2]float64{k.x + a*k.unit, k.y + b*k.unit} }

func (k sketch) all(of [][2]float64) [][2]float64 {
	out := make([][2]float64, len(of))
	for i, p := range of {
		out[i] = k.at(p[0], p[1])
	}
	return out
}

// partEdge is the width of the line round a part.
const partEdge = 4

// part draws a filled outline.
func (k sketch) part(col color.RGBA, corners ...[2]float64) {
	ring := k.all(corners)
	k.Polygon(ring, col)
	screens.Strokes(k.Canvas, theme.Black, partEdge, atlas.Closed(ring))
}

// box is a part with four square corners.
func (k sketch) box(col color.RGBA, left, top, wide, tall float64) {
	k.part(col, [2]float64{left, top}, [2]float64{left + wide, top}, [2]float64{left + wide, top + tall}, [2]float64{left, top + tall})
}

func (k sketch) line(width float64, along ...[2]float64) {
	screens.Strokes(k.Canvas, theme.Black, width, k.all(along))
}

// grain is a piece of ground coffee: its place and its radius.
type grain [3]float64

func (k sketch) grains(side float64, of []grain) {
	const edge = 1.5
	for _, g := range of {
		screens.Dot(k.Canvas, k.at(side*g[0], g[1]), g[2]*k.unit+edge/2, edge, theme.Black, theme.White)
	}
}

// bean draws a whole bean with its furrow, turned by so many degrees.
func (k sketch) bean(a, b, turned float64) {
	const (
		long, broad  = 17, 17 * .66
		steps        = 32
		end, bend    = .84, .3 // of the furrow, by how long the bean is
		furrow, half = 2.5, 180
	)
	sin, cos := math.Sincos(turned * math.Pi / half)
	at := func(u, v float64) [2]float64 { return k.at(a+u*cos-v*sin, b+u*sin+v*cos) }
	var ring, line [][2]float64
	for i := range steps {
		y, x := math.Sincos(2 * math.Pi * float64(i) / steps)
		ring = append(ring, at(long*x, broad*y))
	}
	for i := range steps + 1 {
		t := 2*float64(i)/steps - 1 // two bows, one the other's turn about the middle
		by := 1 - math.Abs(t)
		x := t * t * end
		x += 2 * by * math.Abs(t) * bend
		y := 2 * by * math.Abs(t) * bend
		if t < 0 {
			x, y = -x, -y
		}
		line = append(line, at(long*x, long*y))
	}
	k.Polygon(ring, theme.Black)
	screens.Strokes(k.Canvas, theme.White, furrow, line)
}

// both is what is drawn at the left and at the right of the middle.
var both = [2]float64{-1, 1}

// flatBurrs draws two rings face to face cut through the middle, of which the lower turns.
func (s *sheet) flatBurrs(mid image.Point, unit float64) {
	const (
		in, out         = 34, 150 // from the middle to a ring's sides
		back, lip, bowl = 56, 9, 26
		hub, hubTall    = 30, 26
		shaft, long     = 9, 40
		lying           = 30
	)
	k := sketch{s, float64(mid.X), float64(mid.Y), unit}
	for _, e := range both {
		k.part(theme.BurrStill, [2]float64{e * in, -back}, [2]float64{e * out, -back}, [2]float64{e * out, -lip}, [2]float64{e * in, -bowl})
		k.part(theme.BurrTurns, [2]float64{e * in, back}, [2]float64{e * out, back}, [2]float64{e * out, lip}, [2]float64{e * in, bowl})
		k.grains(e, []grain{{50, 0, 13}, {82, -1, 9}, {106, 1, 7}, {126, 0, 5}, {142, 0, 4}, {164, 8, 4}, {160, 26, 4}, {170, 44, 4}})
	}
	k.box(theme.BurrTurns, -in, hub, 2*in, hubTall)
	k.box(theme.BurrTurns, -shaft, back, 2*shaft, long)
	for _, b := range [][2]float64{{-14, -76}, {15, -92}, {0, -30}, {-16, -4}, {18, -8}} {
		k.bean(b[0], b[1], lying)
	}
}

// conicalBurrs draws a cone that turns in a ring, cut through the middle.
func (s *sheet) conicalBurrs(mid image.Point, unit float64) {
	const (
		out, top, foot  = 130, 88, 96 // from the middle to a ring's sides
		back            = 56
		tip, tipY, base = 24, -44, 82
		shaft, long     = 9, 40
		lying           = -30
	)
	k := sketch{s, float64(mid.X), float64(mid.Y), unit}
	for _, e := range both {
		k.part(theme.BurrStill, [2]float64{e * out, -back}, [2]float64{e * top, -back}, [2]float64{e * foot, back}, [2]float64{e * out, back})
		k.grains(e, []grain{{66, -20, 13}, {72, 4, 9}, {80, 24, 6}, {86, 42, 4}, {88, 62, 4}, {76, 74, 4}, {94, 80, 4}})
	}
	k.part(theme.BurrTurns, [2]float64{-tip, tipY}, [2]float64{tip, tipY}, [2]float64{base, back}, [2]float64{-base, back})
	k.box(theme.BurrTurns, -shaft, back, 2*shaft, long)
	for _, b := range [][2]float64{{-56, -52}, {54, -54}, {-20, -72}, {22, -80}} {
		k.bean(b[0], b[1], lying)
	}
}

// sketched draws a grinder that no photograph is held of in the middle of r.
func (s *sheet) sketched(r image.Rectangle) {
	const wide, tall, most = 212, 200, 1.5 // the room such a drawing takes; the largest a unit of one is
	unit := min(most, float64(r.Dx())/wide, float64(r.Dy())/tall)
	s.sketchedAt(r, unit)
}

func (s *sheet) sketchedAt(r image.Rectangle, unit float64) {
	const down = 4 // the crank reaches higher than the foot does low
	k := sketch{s, float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y)/2 + down*unit, unit}
	k.handGrinder()
}

// handGrinder is a tube over a cup with a crank and its knob.
func (k sketch) handGrinder() {
	const half, top, cup, tall, rod = 34, -34, 34, 56, 9
	k.box(theme.Grey, -half, top, 2*half, cup-top)
	k.box(theme.White, -half, cup, 2*half, tall)
	k.line(rod, [2]float64{0, top}, [2]float64{0, -60}, [2]float64{82, -72})
	knob := k.at(82, -86)
	const reach = 15
	screens.Dot(k.Canvas, knob, reach*k.unit+partEdge/2, partEdge, theme.BurrTurns, theme.Black)
}
