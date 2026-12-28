package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// point is a place on the page.
type point = [2]float64

// art draws the app's own drawings of a bean: at is the middle of one and u how large it is, 1 for one
// about 230 pixels across.
type art struct {
	canvas.Canvas
	at point
	u  float64
}

func (a art) to(x, y float64) point { return point{a.at[0] + x*a.u, a.at[1] + y*a.u} }

// The widths of its lines in pixels, whatever its size.
const (
	thin, edged, heavy = 3, 4, 7
)

// The dashes of the parchment.
var (
	inDashes   = screens.Dashes{On: 12, Off: 7}
	smallDashs = screens.Dashes{On: 9, Off: 6}
)

// lines draws a line through some places.
func (a art) lines(width float64, col color.RGBA, of ...point) {
	some := make([][2]float64, len(of))
	for i, p := range of {
		some[i] = a.to(p[0], p[1])
	}
	screens.Strokes(a.Canvas, col, width, some)
}

// round is an ellipse, turned by some degrees.
func (a art) round(x, y, rx, ry, turn float64) (out [][2]float64) {
	const sides, halfTurn = 72, 180
	sin, cos := math.Sincos(turn * math.Pi / halfTurn)
	for i := range sides {
		up, along := math.Sincos(2 * math.Pi * float64(i) / sides)
		out = append(out, a.to(x+rx*along*cos-ry*up*sin, y+rx*along*sin+ry*up*cos))
	}
	return out
}

// oval draws one filled with a line round it.
func (a art) oval(x, y, rx, ry float64, fill color.RGBA, width, turn float64) {
	ring := a.round(x, y, rx, ry, turn)
	a.Polygon(ring, fill)
	screens.Strokes(a.Canvas, theme.Black, width, atlas.Closed(ring))
}

// husk draws the parchment, whose line is dashed.
func (a art) husk(x, y, rx, ry, width float64, d screens.Dashes) {
	ring := a.round(x, y, rx, ry, 0)
	a.Polygon(ring, theme.Parchment)
	screens.Dashed(a.Canvas, atlas.Closed(ring), width, d, theme.Black)
}

// seed is one bean with its furrow, in whichever of black and white reads on it.
func (a art) seed(x, y, r float64, fill color.RGBA, turn, width float64) {
	const flat, long, swing, halfTurn, steps = .66, .84, .15, 180, 16
	a.oval(x, y, r, r*flat, fill, width, turn)
	sin, cos := math.Sincos(turn * math.Pi / halfTurn)
	var furrow []point
	for i := range steps + 1 {
		along := -1 + 2*float64(i)/steps
		px, py := r*long*along, r*swing*math.Sin(along*math.Pi)
		furrow = append(furrow, point{x + px*cos - py*sin, y + px*sin + py*cos})
	}
	col := theme.Black
	if fill == theme.Black {
		col = theme.White
	}
	a.lines(width, col, furrow...)
}

// coated is a bean with what is left on it, cut open.
func (a art) coated(r float64, mucilage, parchment bool) {
	const tall, within, inner, bean = .74, .82, .58, .66
	if mucilage {
		a.oval(0, 0, r, r*tall, theme.Mucilage, edged, 0)
	}
	if parchment {
		a.husk(0, 0, r*within, r*inner, edged, inDashes)
	}
	a.seed(0, 0, r*bean, theme.Seed, 0, edged)
}

// cherry is a whole one cut open: the skin with its pulp, then the mucilage, the parchment and the bean
// twice.
func (a art) cherry(r float64) {
	const tall, down = .84, .33
	a.oval(0, 0, r, r*tall, theme.Skin, edged, 0)
	for _, side := range []float64{-1, 1} {
		y := side * r * down
		a.oval(0, y, r*.72, r*.31, theme.Mucilage, thin, 0)
		a.husk(0, y, r*.62, r*.235, thin, smallDashs)
		a.oval(0, y, r*.5, r*.16, theme.Seed, thin, 0)
	}
}

// vat is an open tank from its left end; what is in it is drawn first.
func (a art) vat(left, top, wide, foot float64) {
	a.lines(heavy, theme.Black, point{left, top}, point{left, foot}, point{left + wide, foot}, point{left + wide, top})
}

// bath is beans in clean water.
func (a art) bath(r float64) {
	corner, end := a.to(-r, -r*.3), a.to(r, r*.62)
	a.Paint(canvas.Bounds([][2]float64{corner, end}), func(x, y float64) (color.RGBA, bool) { return wet(x, y), true })
	a.vat(-r, -r*.7, r*2, r*.62)
	for _, x := range []float64{-.52, .02, .54} {
		a.husk(x*r, r*.2, r*.27, r*.19, thin, smallDashs)
		a.oval(x*r, r*.2, r*.19, r*.11, theme.Seed, thin, 0)
	}
}

// stage draws what is left round a bean, r being how large a coated one is.
func (a art) stage(of application.Shape, r float64) {
	const whole, sticky, dry, bare = 1.2, 1.05, 1.15, .8
	switch of {
	case application.WholeCherry:
		a.cherry(r * whole)
	case application.InMucilage:
		a.coated(r*sticky, true, true)
	case application.InWater:
		a.bath(r)
	case application.InParchment:
		a.coated(r*dry, false, true)
	default:
		a.seed(0, 0, r*bare, theme.Seed, 0, edged)
	}
}

// flame is one of a row of them.
func (a art) flame(x, y, r float64) {
	outline := []point{{0, -1.9}, {.8, -.9}, {1.15, -.2}, {1, .4}, {.55, .85}, {0, 1}, {-.55, .85}, {-1, .4}, {-1.05, -.2}, {-.6, -.95}}
	var ring [][2]float64
	for _, p := range outline {
		ring = append(ring, a.to(x+p[0]*r, y+p[1]*r))
	}
	a.Polygon(ring, theme.Fire)
	screens.Strokes(a.Canvas, theme.Black, thin, atlas.Closed(ring))
}
