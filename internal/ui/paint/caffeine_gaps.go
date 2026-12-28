package paint

import (
	"image"

	charted "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// Gaps draws a card for each drink of which little or nothing sound was measured (FR-061).
func (p *Painter) Gaps(h charted.Head, of []application.GapRow) atlas.Drawn {
	const (
		heading, headingY   = "Little or no sound measurement was found for these.", 206
		largest, middled    = 46, atlas.LongPx
		wayTall, apart, gap = 78, 12, 16
		wordsPx             = 37
	)
	s := p.head(h)
	x, w := s.g.Across()
	s.Label(heading, image.Pt(x, headingY), w, atlas.LongPx, canvas.SansBold, canvas.Start)
	for i, g := range of {
		at := p.g.Caffeine.Gaps[i]
		s.Card(at.Card)
		s.pot(at.Pot, i)
		px, anchor := largest, canvas.Start
		if at.Middled {
			px, anchor = middled, canvas.Middle
		}
		s.Shrunk(g.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room, canvas.SansBold, anchor, px, atlas.AxisPx)
		down := (len(g.Ways) + at.Across - 1) / at.Across
		ways := image.Rect(at.Ways.Min.X, at.Ways.Max.Y-down*(wayTall+apart)+apart, at.Ways.Max.X, at.Ways.Max.Y)
		s.Flowed(paragraphs(g.Words), atlas.Flow{Beside: at.Words, Foot: ways.Min.Y - gap}, wordsPx, atlas.AxisPx)
		for k, r := range atlas.Grid(ways, min(at.Across, len(g.Ways)), down, apart) {
			s.Linked(r, g.Ways[k], SeeGapWay, g.At+k)
		}
	}
	s.Pressed(s.g.Along(2), atlas.Button{Label: "All studies", Act: SeeStudies}, atlas.Button{Label: "Through an espresso", Act: SeeEspresso})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// inked is a line or a filled shape of a pot in units of its own: across from its middle and up from its
// foot. One of no fill is a line alone.
type inked struct {
	of     [][2]float64
	wide   float64
	filled fill
	dashed bool
}

// fill is what a shape of a pot is filled with.
type fill int

const (
	unfilled fill = iota
	inWhite
	inGrey
	inBlack
)

// pots are what each of those drinks is made with, in outline: a Moka pot, a cezve and a filter over a cup.
var pots = [][]inked{
	{
		{of: [][2]float64{{-95, 0}, {95, 0}, {70, 140}, {-70, 140}}, wide: 6, filled: inGrey},
		{of: [][2]float64{{-70, 150}, {70, 150}, {95, 285}, {-70, 285}, {-118, 262}}, wide: 6, filled: inWhite},
		{of: [][2]float64{{-78, 288}, {98, 288}, {20, 312}, {-10, 312}}, wide: 6, filled: inBlack},
		{of: [][2]float64{{94, 265}, {146, 265}, {146, 160}}, wide: 16},
		{of: [][2]float64{{-72, 145}, {72, 145}}, wide: 12},
	},
	{
		{of: [][2]float64{{-95, 20}, {-70, 0}, {70, 0}, {95, 20}, {58, 170}, {82, 215}, {-100, 215}, {-58, 170}}, wide: 6, filled: inGrey},
		{of: [][2]float64{{62, 185}, {165, 300}}, wide: 18},
	},
	{
		{of: [][2]float64{{-120, 300}, {120, 300}, {24, 170}, {-24, 170}}, wide: 6, filled: inWhite},
		{of: [][2]float64{{-92, 262}, {92, 262}, {24, 170}, {-24, 170}}, wide: 4, filled: inGrey},
		{of: [][2]float64{{0, 164}, {0, 128}}, wide: 5, dashed: true},
		{of: [][2]float64{{-85, 120}, {85, 120}, {62, 0}, {-62, 0}}, wide: 6, filled: inWhite},
		{of: append(bent([2]float64{82, 100}, [2]float64{142, 100}, [2]float64{132, 60}), bent([2]float64{132, 60}, [2]float64{122, 30}, [2]float64{72, 32})...), wide: 10},
	},
}

// bent is a line from one place to another that a third pulls towards itself.
func bent(from, pull, to [2]float64) (out [][2]float64) {
	const steps = 12
	for i := range steps + 1 {
		t := float64(i) / steps
		a, b, c := (1-t)*(1-t), 2*t*(1-t), t*t
		out = append(out, [2]float64{a*from[0] + b*pull[0] + c*to[0], a*from[1] + b*pull[1] + c*to[1]})
	}
	return out
}

// pot draws one of them in the middle of r, its foot on that of r.
func (s *sheet) pot(r image.Rectangle, i int) {
	const wide, tall = 300, 320
	k := min(float64(r.Dx())/wide, float64(r.Dy())/tall)
	for _, part := range pots[i] {
		var line [][2]float64
		for _, p := range part.of {
			line = append(line, [2]float64{float64(r.Min.X+r.Max.X)/2 + p[0]*k, float64(r.Max.Y) - p[1]*k})
		}
		switch part.filled {
		case unfilled:
			if part.dashed {
				s.Dashed(line, part.wide, atlas.Dashes{On: 10, Off: 8}, theme.Black)
				continue
			}
		case inWhite:
			s.Polygon(line, theme.White)
		case inGrey:
			s.Polygon(line, theme.Shaded)
		case inBlack:
			s.Polygon(line, theme.Black)
		}
		if part.filled != unfilled {
			line = atlas.Closed(line)
		}
		screens.Strokes(s.Canvas, theme.Black, part.wide, line)
	}
}
