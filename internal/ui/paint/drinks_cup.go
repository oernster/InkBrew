package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/things"
	"inkbrew/internal/ui/theme"
)

// foamFill is milk full of bubbles, at each place of the page.
func foamFill(x, y float64) color.RGBA {
	const cell, line = 34, 3
	at := func(v float64) float64 { return math.Mod(v, cell) / cell }
	for _, b := range []struct{ x, y, r float64 }{{.3, .3, .22}, {.75, .76, .14}} {
		if far := math.Hypot(at(x)-b.x, at(y)-b.y) - b.r; math.Abs(far) < line/2./cell {
			return theme.Black
		}
	}
	return theme.Milk
}

// slantedFill is a ground with lines that rise to the right, so far apart.
func slantedFill(under, ink color.RGBA, cell float64) filling {
	const line = 5.6
	return func(x, y float64) color.RGBA {
		if math.Mod(x+y, cell) < line {
			return ink
		}
		return under
	}
}

// The patterns of what a cup is filled with. A key fills its samples with them too.
var (
	milkFill    = slantedFill(theme.Milk, theme.MilkLine, 22)
	stirredFill = slantedFill(theme.Stirred, theme.OnStirred, 20)
	groundsFill = patterned(theme.White, "dots", .8)
	waterFill   = patterned(theme.Water, "level", 1.7)
)

// filling is the colour of a box or of a part of a drink at each of its places.
type filling = func(x, y float64) color.RGBA

func patterned(of color.RGBA, as cutaway.Pattern, grain float64) filling {
	return atlas.Patterned(of, as, grain)
}

func plainFill(of color.RGBA) filling {
	return func(float64, float64) color.RGBA { return of }
}

// inCup is what each part of a drink is drawn as.
var inCup = map[things.Fill]filling{
	things.OfCoffee: plainFill(theme.Coffee), things.OfEspresso: plainFill(theme.Coffee), things.OfMilk: plainFill(theme.Milk), things.OfFoam: foamFill,
}

// filledBox fills a box with a pattern under a line of a width round it; 0 for none.
func (s *sheet) filledBox(r image.Rectangle, of filling, edge int) {
	s.Paint(r, func(x, y float64) (color.RGBA, bool) { return of(x, y), true })
	if edge > 0 {
		s.Panel(r.Inset(-edge/2), 0, float64(edge), color.Transparent, theme.Black)
	}
}

// openGlass draws the sides and the foot of a glass.
func (s *sheet) openGlass(r image.Rectangle, wide float64) {
	screens.Strokes(s.Canvas, theme.Black, wide, [][2]float64{
		{float64(r.Min.X), float64(r.Min.Y)}, {float64(r.Min.X), float64(r.Max.Y)}, {float64(r.Max.X), float64(r.Max.Y)}, {float64(r.Max.X), float64(r.Min.Y)},
	})
}

// cupOf draws a glass filled by the proportions of a source, each part numbered and named beside it. Its sides
// are straight, so that height stands for volume.
func (s *sheet) cupOf(r image.Rectangle, of *application.DrinkCup, others string) {
	const (
		titleX, titleDown     = 24, 54
		left, down, wide      = 50, 96, 330
		under, free, thin     = 40, 26, 30 // below the glass, over the drink and a layer of no amount
		edge, glass           = 4, 10
		numberX, nameX        = 150, 42
		noteX, noteDown, step = 420, 160, 46
		drawnGap, most        = 20, 7
	)
	s.Panel(r, 0, edge, theme.White, theme.Black)
	s.Label("The proportions, drawn", image.Pt(r.Min.X+titleX, r.Min.Y+titleDown), wide+wide, atlas.SmallPx, canvas.SansBold, canvas.Start)
	cup := image.Rect(r.Min.X+left, r.Min.Y+down, r.Min.X+left+wide, r.Max.Y-under)
	all, layers := 0., 0
	for _, part := range of.Parts {
		if all += part.Share; part.Share == 0 {
			layers++
		}
	}
	each := float64(cup.Dy()-free-layers*thin) / all
	s.glassHandle(cup)
	floor, mids := cup.Max.Y, make([]int, len(of.Parts))
	for i, part := range of.Parts {
		tall := thin
		if part.Share > 0 {
			tall = int(part.Share * each)
		}
		s.filledBox(image.Rect(cup.Min.X, floor-tall, cup.Max.X, floor), inCup[part.Fill], edge)
		mids[i] = floor - tall/2
		floor -= tall
	}
	s.openGlass(cup, glass)
	x := cup.Max.X + numberX
	s.cupNames(of, mids, cup, x)
	at := image.Pt(x+noteX, r.Min.Y+noteDown)
	room := r.Max.X - titleX - at.X
	if of.Drawn != "" {
		at.Y = s.Para(of.Drawn, at, room, 1, atlas.AsidePx, step) + drawnGap
	}
	s.Para(others, at, room, most, atlas.AsidePx, step)
}

// glassHandle draws the handle of a glass at its right side.
func (s *sheet) glassHandle(cup image.Rectangle) {
	const down, out, round, share, wide, inside = 70, 40, 50, .34, 18, 8
	x, y, tall := float64(cup.Max.X), float64(cup.Min.Y+down), float64(cup.Dy())*share
	line := [][2]float64{{x, y}}
	line = append(line, atlas.Arc(x+out, y+round, round, -90, 0)...)
	line = append(line, atlas.Arc(x+out, y+round+tall, round, 0, 90)...)
	line = append(line, [2]float64{x, y + round + tall + round})
	screens.Strokes(s.Canvas, theme.Black, wide, line)
	screens.Strokes(s.Canvas, theme.White, inside, line)
}

// cupNames numbers the parts from the top and names them at x, no two nearer than their words let them be. mids
// are the middles of the parts.
func (s *sheet) cupNames(of *application.DrinkCup, mids []int, cup image.Rectangle, x int) {
	const (
		far, line, dot, ring    = .8, 4, 8, 4 // how far across the glass a leader starts
		apart, lowest           = 104, 44
		nameX, room             = 42, 370
		namePx, least, nameStep = atlas.LabelPx, atlas.AxisPx, 44
		notePx, noteDown        = atlas.AsidePx, 42
	)
	last := len(mids) - 1
	ys := append([]int(nil), mids...)
	ys[0] = min(ys[0], cup.Max.Y-lowest)
	for i := range last {
		ys[i+1] = min(ys[i+1], ys[i]-apart)
	}
	from := float64(cup.Min.X) + float64(cup.Dx())*far
	for i, part := range of.Parts {
		mid, y := float64(mids[i]), ys[i]
		col := theme.Black
		if part.Fill == things.OfCoffee || part.Fill == things.OfEspresso {
			col = theme.Grey
		}
		s.Line(from, mid, float64(x), float64(y), line, col)
		s.Disc(from, mid, dot+ring/2, theme.Black)
		s.Disc(from, mid, dot-ring/2, theme.White)
		s.Numbered(image.Pt(x, y), last-i+1)
		name, px := s.InLines(part.Name, room, namePx, least, 2)
		at := image.Pt(x+nameX, y-(len(name)-1)*nameStep/2-line)
		for _, l := range name {
			s.Label(l, at, room, px, canvas.SansBold, canvas.Start)
			at.Y += nameStep
		}
		s.Label(part.Note, image.Pt(at.X, at.Y-nameStep+noteDown+line), room, notePx, canvas.Sans, canvas.Start)
	}
}
