package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// labSurface is what a part of a drawing is filled with at each place of the page.
type labSurface func(x, y float64) color.RGBA

// What tells the parts of these drawings apart without their colour (NFR-COLOUR-004).
var (
	labPoured  labSurface = atlas.Patterned(theme.Water, "dashes", 1.3)
	labGrounds labSurface = atlas.Patterned(theme.White, "dots", 1)
	labSolid              = labPlain(theme.Black)
	labDrink              = labPlain(theme.Grey)
	labExcess             = labPlain(theme.Excess)
)

func labPlain(c color.RGBA) labSurface { return func(float64, float64) color.RGBA { return c } }

// labEdge is the line round a part of a drawing.
const labEdge = 4

// labFilled fills a box and leaves it without a line round it; labBoxed draws one along its inside.
func (s *sheet) labFilled(r image.Rectangle, with labSurface) {
	if !r.Empty() {
		s.Paint(r, func(x, y float64) (color.RGBA, bool) { return with(x, y), true })
	}
}

func (s *sheet) labBoxed(r image.Rectangle, with labSurface) {
	s.labFilled(r, with)
	if r.Dx() > labEdge && r.Dy() > labEdge {
		s.Panel(r, 0, labEdge, color.Transparent, theme.Black)
	}
}

// labBox is a rectangle whose sides are no whole numbers.
func labBox(x, y, w, h float64) image.Rectangle {
	return image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+w)), int(math.Round(y+h)))
}

// labExplained are the parts of what stands behind an experiment (FR-071).
func labExplained(of application.LabExplained) []labPassage {
	return []labPassage{
		{Label: "Formula", Formula: of.Formula, Words: of.Letters},
		{Label: "Taken for granted", Words: of.Granted}, {Label: "What it leaves out", Words: of.Leaves},
	}
}

// labSettings draws the knobs of an experiment in their places.
func (s *sheet) labSettings(at []image.Rectangle, of []application.Setting) {
	const narrow = 560 // no room for a long unit
	for i, k := range of {
		shown := k.Stepper
		if k.Brief.Label != "" && at[i].Dx() < narrow {
			shown = k.Brief
		}
		s.Stepper(at[i], shown, atlas.Asks{Act: LabLess, At: int(k.Knob)}, atlas.Asks{Act: LabMore, At: int(k.Knob)})
	}
}

// labAnswer draws what was worked out, larger than anything beside it.
func (s *sheet) labAnswer(r image.Rectangle, label, value string) {
	const edge, inside, between, from, to = 5, 28, 24, 62, atlas.LeastPx
	s.Panel(r, 0, edge, theme.Answer, theme.Black)
	mid := r.Min.Y + r.Dy()/2
	end := s.Say(label, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(atlas.LabelPx)), atlas.LabelPx, canvas.Sans, theme.Black, canvas.Start)
	room := r.Max.X - inside - end - between
	px := s.Fitting(value, room, canvas.SansBold, from, to)
	s.Label(value, image.Pt(r.Max.X-inside, mid+screens.LabelDrop(px)), room, px, canvas.SansBold, canvas.End)
}

// labFigured draws figures under a heading, set to the right of their columns; the marked row stands on
// yellow. It answers where they end.
func (s *sheet) labFigured(r image.Rectangle, of application.FiguresShown, tall int) int {
	const heads, drop, air, headPx, from = 56, 14, 20, 32, 44
	y := r.Min.Y
	if of.Title != "" {
		s.Barred(image.Rect(r.Min.X, y, r.Max.X, y+atlas.HeadBar), of.Title)
		y += atlas.HeadBar
	}
	ends := s.labColumnEnds(r, of.Heads, air)
	wide := func(i int) int { return ends[i+1] - ends[i] - air }
	for i, h := range of.Heads {
		s.Shrunk(h, image.Pt(ends[i+1]-air, y+heads-drop), wide(i), canvas.Sans, canvas.End, headPx, atlas.LeastPx)
	}
	y += heads
	px := min(from, tall-drop)
	for n, row := range of.Rows {
		if n == of.Marked {
			s.Fill(image.Rect(r.Min.X, y, r.Max.X, y+tall), theme.Answer)
		}
		for i, v := range row {
			st := canvas.Sans
			if i > 0 {
				st = canvas.SansBold
			}
			s.Shrunk(v, image.Pt(ends[i+1]-air, y+tall/2+screens.LabelDrop(px)), wide(i), st, canvas.End, px, atlas.LeastPx)
		}
		y += tall
		s.Ruled(r.Min.X, r.Max.X, y)
	}
	return y
}

// labColumnEnds are where the columns of a table end after its left edge: all as wide as each other, else
// each as its heading needs with an equal part of what is over.
func (s *sheet) labColumnEnds(r image.Rectangle, heads []string, air int) []int {
	each, even, over := r.Dx()/len(heads), true, r.Dx()
	needs := make([]int, len(heads))
	for i, h := range heads {
		needs[i] = s.WidthOf(h, atlas.LeastPx, canvas.Sans) + air
		even = even && needs[i] <= each
		over -= needs[i]
	}
	ends := []int{r.Min.X}
	for i := range heads {
		wide := each
		if !even {
			wide = needs[i] + over/len(heads)
		}
		ends = append(ends, ends[i]+wide)
	}
	return ends
}

// labMarks spreads so many marks evenly over a place, as large as they may be; inside is how far its
// sides lean in at a part of its height. It answers false where they would be too small to see.
func (s *sheet) labMarks(n int, x, y, w, h float64, most float64, inside func(part float64) float64) bool {
	const share, least, edge = .38, 4, 3 // share is that of a mark's own room
	if n == 0 {
		return true
	}
	mean := w - 2*inside(.5)
	across := marksAcross(n, math.Sqrt(float64(n)*mean/h))
	rows := (n + across - 1) / across
	r := math.Min(most, share*math.Min(mean/float64(across), h/float64(rows)))
	if r < least {
		return false
	}
	for i, from := 0, 0; i < rows; i++ {
		to := n * (i + 1) / rows
		part := (float64(i) + .5) / float64(rows)
		lean, many := inside(part), to-from
		for k := range many {
			cx := x + lean + (w-2*lean)*(float64(k)+.5)/float64(many)
			s.Disc(cx, y+h*part, r, theme.Black)
			s.Disc(cx, y+h*part, r-math.Min(edge, r/2), theme.White)
		}
		from = to
	}
	return true
}

// marksAcross is how many of n marks stand in a row, near an ideal number: one that leaves no row
// short where there is one.
func marksAcross(n int, ideal float64) int {
	const narrow, wide, short = .7, 1.4, 1 // short is what a row that is not full counts against it
	best, least := 1, math.Inf(1)
	for c := max(1, int(ideal*narrow)); c <= min(n, int(math.Ceil(ideal*wide))); c++ {
		off := math.Abs(math.Log(float64(c) / ideal))
		if n%c != 0 {
			off += short
		}
		if off < least {
			best, least = c, off
		}
	}
	return best
}

func labUpright(float64) float64 { return 0 }

// labCup draws a full cup that stands on foot about mid, so many times its first size.
func (s *sheet) labCup(mid, foot, size float64, n int, most float64) {
	const mouth, base, tall, edge, handle, thin, inside, brim = 190, 130, 330, 6, 14, .7, 10, 8
	top, low, high := mouth*size, base*size, tall*size
	y := foot - high
	from := [2]float64{mid + top*.92, y + high*.2}
	s.Polyline(labBent(from, [][4]float64{{120, -10, 100, 90}, {-20, 90, -128, 80}}, size), handle*max(size, thin), func(int) color.Color { return theme.Black })
	body := [][2]float64{{mid - top, y}, {mid + top, y}, {mid + low, foot}, {mid - low, foot}}
	s.Polygon(body, theme.Grey)
	s.Edged(body, edge, theme.Black)
	s.labMarks(n, mid-top, y+brim, 2*top, high-2*brim, most, func(part float64) float64 { return (top-low)*part + inside })
}

// labBent is a line of curves from a place: of each how far its control and its end lie from where it
// starts.
func labBent(from [2]float64, of [][4]float64, size float64) (out [][2]float64) {
	const steps = 12
	out = append(out, from)
	for _, c := range of {
		for i := range steps {
			t := float64(i+1) / steps
			by := func(control, end float64) float64 { return (2*t*(1-t)*control + t*t*end) * size }
			out = append(out, [2]float64{from[0] + by(c[0], c[2]), from[1] + by(c[1], c[3])})
		}
		from = out[len(out)-1]
	}
	return out
}

// labGlass draws a straight glass so tall, filled so high. It answers whether its marks could be drawn.
func (s *sheet) labGlass(x, foot, w, high, tall float64, with labSurface, n int, most float64) (seen bool) {
	const wall, level, air = 7, 4, 6
	s.labFilled(labBox(x, foot-high, w, high), with)
	seen = s.labMarks(n, x+air, foot-high, w-2*air, high, most, labUpright)
	if high > 0 {
		s.Line(x, foot-high, x+w, foot-high, level, theme.Black)
	}
	s.Polyline([][2]float64{{x, foot - tall}, {x, foot}, {x + w, foot}, {x + w, foot - tall}}, wall, func(int) color.Color { return theme.Black })
	return seen
}

// labKeyed draws what the parts of a drawing are, beside each other from x on; it answers where they
// end.
func (s *sheet) labKeyed(at image.Point, px, room int, of ...labKey) {
	const side, up, beside, apart = 40, 33, 54, 34
	wide := func(px int) (w int) {
		for _, k := range of {
			w += beside + s.WidthOf(k.says, px, canvas.Sans) + apart
		}
		return w - apart
	}
	for px > atlas.LeastPx && wide(px) > room {
		px--
	}
	if wide(px) > room {
		s.Cut = append(s.Cut, "the key of "+of[0].says)
	}
	for _, k := range of {
		s.labBoxed(image.Rect(at.X, at.Y-up, at.X+side, at.Y-up+side), k.with)
		at.X = s.Say(k.says, image.Pt(at.X+beside, at.Y), px, canvas.Sans, theme.Black, canvas.Start) + apart
	}
}

// labKey is a part of a drawing with its name.
type labKey struct {
	with labSurface
	says string
}
