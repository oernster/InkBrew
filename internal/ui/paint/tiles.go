package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// hundred is what the parts of a drawing's room are given in.
const hundred = 100

// wet is water on a tile, dotted so that it is told from what stands beside it.
var wet = atlas.Patterned(theme.Water, "dots", .9)

// tile draws what a subject is about.
func (p *Painter) tile(s *sheet, of application.Subject, r image.Rectangle, page application.FrontPage) {
	const apart = 12
	switch of {
	case application.World:
		s.worldTile(r, page.Grown)
	case application.Caffeine:
		if page.Molecule != nil {
			s.moleculeTile(r, page.Molecule)
		}
	case application.Science:
		s.scienceTile(r)
	case application.History:
		s.historyTile(r, page.Years)
	case application.Laboratory:
		s.laboratoryTile(r)
	default:
		s.InRows(p.photographs, page.Faces[of], r, apart)
	}
}

// worldTile shows the countries that grow coffee, on a map with no frame.
func (s *sheet) worldTile(r image.Rectangle, of application.WorldTile) {
	const wider, border = 10, 1
	r = image.Rect(r.Min.X-wider, r.Min.Y, r.Max.X+wider, r.Max.Y)
	m := of.On(r.Size())
	plot.Countries(s.Canvas, r, m.Frame, m.Outlines, border, func(code string) color.RGBA {
		if m.Counts[code] > 0 {
			return theme.Grown
		}
		return theme.White
	})
}

// historyTile shows a mark for each moment.
func (s *sheet) historyTile(r image.Rectangle, years []int) {
	const (
		aside, down, tall = 4, 66, 42 // the last two in hundredths of the height
		low, high         = 1400, 2025
		wide, line        = 4, 5
		tick, wordsDown   = 14, 50
	)
	x, w := float64(r.Min.X+aside), float64(r.Dx()-aside-aside)
	y := float64(r.Min.Y + r.Dy()*down/hundred)
	at := func(year int) float64 { return x + float64(year-low)/(high-low)*w }
	for _, v := range years {
		s.Line(at(v), y-float64(r.Dy()*tall/hundred), at(v), y, wide, theme.Dated)
	}
	s.Line(x, y, x+w, y, line, theme.Black)
	for _, v := range []struct {
		year int
		name string
		a    canvas.Anchor
	}{{low, "1400", canvas.Start}, {1700, "1700", canvas.Middle}, {2000, "2000", canvas.End}} {
		s.Line(at(v.year), y, at(v.year), y+tick, line, theme.Black)
		s.Say(v.name, image.Pt(int(at(v.year)), int(y)+wordsDown), atlas.LeastPx, canvas.Sans, theme.Black, v.a)
	}
}

// scienceTile shows a ground of coffee in water with what the water takes out of it.
func (s *sheet) scienceTile(r image.Rectangle) {
	const (
		edge, round, arrows = 4, .3, 6
		from, wider         = 1.12, 1.05 // how far out an arrow starts, along and aside
		long, short, aside  = 1.5, 1.25, .7
		line, head, broad   = 5, 24, .42
	)
	sides := []float64{1, .93, 1.05, .96, 1, .9, 1.06, .94, 1, .95} // how far out each corner of the ground is
	wide, tall := 10, r.Dy()*8/hundred
	r = image.Rect(r.Min.X+wide, r.Min.Y+tall, r.Max.X-wide, r.Max.Y-tall)
	s.Panel(r, 0, edge, theme.Water, theme.Black)
	cx, cy, of := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2, float64(r.Dy())*round
	var ground [][2]float64
	for i, k := range sides {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(sides)))
		ground = append(ground, [2]float64{cx + of*k*cos, cy + of*k*sin})
	}
	s.Polygon(ground, theme.Black)
	for i := range arrows {
		sin, cos := math.Sincos(2*math.Pi*float64(i)/arrows + math.Pi/arrows)
		out := long
		if i%3 == 1 { // straight up and down there is less room
			out = short
		}
		a := [2]float64{cx + of*from*wider*cos, cy + of*from*sin}
		b := [2]float64{cx + (of*(out+aside*math.Abs(cos))+14)*cos, cy + (of*out+14)*sin}
		tip, base := atlas.Tipped(a, b, min(head, math.Hypot(b[0]-a[0], b[1]-a[1])/2), broad)
		s.Line(a[0], a[1], base[0], base[1], line, theme.Black)
		s.Polygon(tip, theme.Black)
	}
}

// laboratoryTile shows one of coffee to fifteen of water, then a cup made longer with water.
func (s *sheet) laboratoryTile(r image.Rectangle) {
	const (
		edge, glassEdge, along    = 4, 6, 4
		tallest, share, widest    = 4.2, .42, 4.4 // a square of so much of the height or of the width
		left, words, px           = .04, 18, 40
		glass, tall, first, apart = .13, .86, .6, .22 // of the width but for tall
		coffee, more              = .42, .4           // of a glass
	)
	w, h := float64(r.Dx()), float64(r.Dy())
	side := math.Min(h/tallest, w*share/widest)
	x, y := float64(r.Min.X)+w*left, float64(r.Min.Y)+(h-side*along)/2
	box := func(x, y, w, h float64) image.Rectangle {
		return image.Rect(int(x+.5), int(y+.5), int(x+w+.5), int(y+h+.5))
	}
	full := func(r image.Rectangle) {
		s.Paint(r, func(x, y float64) (color.RGBA, bool) { return wet(x, y), true })
	}
	for i := range along * along {
		at := box(x+side*float64(i%along), y+side*float64(i/along), side, side)
		if i == 0 {
			s.Fill(at.Inset(-edge/2), theme.Black)
			continue
		}
		full(at)
		s.Panel(at.Inset(-edge/2), 0, edge, color.Transparent, theme.Black)
	}
	beside := int(x + side*along + words)
	for name, down := range map[string]float64{"1": .72, "15": 2.9} {
		s.Say(name, image.Pt(beside, int(y+side*down)), px, canvas.SansBold, theme.Black, canvas.Start)
	}
	for i, water := range []float64{0, more} {
		x, tall := float64(r.Min.X)+w*(first+apart*float64(i)), h*tall
		top := float64(r.Min.Y) + (h-tall)/2
		foot := top + tall
		if water > 0 {
			full(box(x, foot-tall*(coffee+water), w*glass, tall*water))
		}
		s.Fill(box(x, foot-tall*coffee, w*glass, tall*coffee), theme.Black)
		s.Polyline([][2]float64{{x, top}, {x, foot}, {x + w*glass, foot}, {x + w*glass, top}}, glassEdge, func(int) color.Color { return theme.Black })
	}
}
