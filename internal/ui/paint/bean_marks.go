package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/screens"

	"inkbrew/internal/ui/theme"
)

// marks are the steps that are drawn in a few marks, by their IDs; each is about 230 across and 120
// high.
var marks = map[string]func(art){
	"natural":       func(a art) { a.cherry(72) },
	"washed":        func(a art) { a.coated(84, false, true) },
	"honey":         func(a art) { a.coated(72, true, true) },
	"wet-hulled":    func(a art) { a.coated(92, false, false) },
	"fermentation":  art.fermentation,
	"drying":        art.drying,
	"hulling":       art.hulling,
	"sorting":       art.sorting,
	"grading":       art.grading,
	"roasting":      art.roasting,
	"roast-colour":  art.colours,
	"first-crack":   func(a art) { a.crack(false) },
	"second-crack":  func(a art) { a.crack(true) },
	"roast-profile": art.profile,
}

// fermentation is a tank with beans under what is left of the pulp and bubbles over them.
func (a art) fermentation() {
	const left, wide, top, full, foot = -90, 180, -54, -24, 54
	corner, end := a.to(left, full), a.to(left+wide, foot)
	a.Fill(screens.Rect(int(corner[0]), int(corner[1]), int(end[0]-corner[0]), int(end[1]-corner[1])), theme.Mucilage)
	a.vat(left, top, wide, foot)
	for _, b := range [][3]float64{{-58, 26, 22}, {4, 30, 22}, {60, 22, 22}} {
		a.seed(b[0], b[1], b[2], theme.White, 0, thin)
	}
	for _, b := range [][3]float64{{-66, -22, 9}, {-30, -40, 7}, {14, -26, 10}, {48, -46, 8}} {
		a.oval(b[0], b[1], b[2], b[2], theme.White, thin, 0)
	}
}

// drying is beans on a floor under the sun.
func (a art) drying() {
	const x, y, round, rays, from, to, ray = 66, -30, 22, 8, 30, 42, 5
	a.oval(x, y, round, round, theme.Mucilage, edged, 0)
	for i := range rays {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / rays)
		a.lines(ray, theme.Black, point{x + from*cos, y + from*sin}, point{x + to*cos, y + to*sin})
	}
	for _, x := range []float64{-78, -26, 26, 78} {
		a.seed(x, 30, 22, theme.White, 0, thin)
	}
	a.lines(heavy, theme.Black, point{-110, 48}, point{110, 48})
}

// hulling is a bean between the halves of its parchment.
func (a art) hulling() {
	const out, half, swing, steps = 76, 44, 26, 12
	for _, side := range []float64{-1, 1} {
		var shell [][2]float64
		for i := range steps + 1 {
			along := -1 + 2*float64(i)/steps
			shell = append(shell, a.to(side*(out+swing*(1-along*along)), half*along))
		}
		screens.Dashed(a.Canvas, shell, edged, inDashes, theme.Black)
	}
	a.seed(0, 0, 50, theme.Seed, 0, edged)
}

// sorting is a sieve with the large beans on it and the small under it.
func (a art) sorting() {
	const wide, line, on, off = 110, 9, 26, 18
	for _, b := range [][2]float64{{-70, 30}, {0, 27}, {66, 30}} {
		a.seed(b[0], -32, b[1], theme.Seed, 0, thin)
	}
	screens.Dashed(a.Canvas, [][2]float64{a.to(-wide, 0), a.to(wide, 0)}, line, screens.Dashes{On: on * a.u, Off: off * a.u}, theme.Black)
	for _, x := range []float64{-48, 40} {
		a.seed(x, 34, 17, theme.Seed, 0, thin)
	}
}

// grading is three sizes, each measured.
func (a art) grading() {
	const up, line, tick, width = -6, 42, 9, 5
	for _, b := range [][2]float64{{-66, 38}, {16, 29}, {82, 21}} {
		x, r := b[0], b[1]
		a.seed(x, up, r, theme.Seed, 0, thin)
		a.lines(width, theme.Black, point{x - r, line}, point{x + r, line})
		for _, end := range []float64{x - r, x + r} {
			a.lines(width, theme.Black, point{end, line - tick}, point{end, line + tick})
		}
	}
}

// roasting is a drum of beans over a fire.
func (a art) roasting() {
	const up, round, wall, bean = -12, 44, 6, 15
	a.oval(0, up, round, round, theme.White, wall, 0)
	for _, b := range [][3]float64{{-16, -4, 20}, {14, 6, -30}, {0, -28, 0}} {
		a.seed(b[0], up+b[1], bean, theme.Half, b[2], thin)
	}
	for _, x := range []float64{-40, 0, 40} {
		a.flame(x, 54, 12)
	}
}

// colours are a bean from green to the darkest.
func (a art) colours() {
	const upright, bean, first, apart = 90, 27, -90, 60
	for i, hue := range theme.Roasts {
		a.seed(first+apart*float64(i), 0, bean, hue, upright, thin)
	}
}

// crack is a bean that has split, with the sound of it; the second is darker, with more of both.
func (a art) crack(second bool) {
	const down, bean, line, split = 6, 58, 6, 5
	hue, ink, sounds := theme.Roasts[2], theme.Black, []float64{-1.9, -1.2}
	if second {
		hue, ink, sounds = theme.Black, theme.White, []float64{-2.5, -2, -1.57, -1.1, -.6}
	}
	a.seed(0, down, bean, hue, 0, edged)
	for _, way := range sounds {
		sin, cos := math.Sincos(way)
		a.lines(line, theme.Black, point{70 * cos, 56 * sin}, point{94 * cos, 78*sin + down})
	}
	a.lines(split, ink, point{-20, -28}, point{-8, -12}, point{-20, -2})
	if second {
		a.lines(split, ink, point{22, 40}, point{12, 22}, point{24, 10})
	}
}

// profile is a roast by its moments.
func (a art) profile() {
	const width, dot = 6, 9
	a.lines(width, theme.Black, point{-92, -54}, point{-92, 52}, point{96, 52})
	for _, b := range [][2]float64{{-74, -26}, {-48, 28}, {-4, -2}, {40, -32}, {82, -46}} {
		a.oval(b[0], b[1], dot, dot, theme.Measured[1], thin, 0)
	}
}

// layer is what the key of the drawings names: how it is filled and whether its line is dashed.
type layer struct {
	name   string
	fill   color.RGBA
	dashed bool
}

var layers = []layer{{"skin and pulp", theme.Skin, false}, {"mucilage", theme.Mucilage, false}, {"parchment", theme.Parchment, true}, {"bean", theme.Seed, false}}
