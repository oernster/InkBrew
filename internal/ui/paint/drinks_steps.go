package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/ui/theme"
)

// The drawings of how a drink is put together: a cup, its milk and its coffee.
const (
	smallWide, smallTall = 190, 136
	milkTall, blackTall  = 36, 46
	smallEdge            = 7
)

// putTogether draws the steps of cà phê sữa đá side by side, not to scale: milk in a cup, coffee dripping on it,
// both poured on ice. What each fill stands for is under them.
func (s *sheet) putTogether(r image.Rectangle, steps []string) {
	const (
		edge, rule, ruleIn         = 4, 3, 24
		numberX, numberDown        = 40, 42
		wordsUp, wordsStep, baseUp = 60, 40, 112
		aside, most                = 24, 2
	)
	s.Panel(r, 0, edge, theme.White, theme.Black)
	each := r.Dx() / len(steps)
	for i, words := range steps {
		x := r.Min.X + each*i
		mid, base := x+each/2, r.Max.Y-baseUp
		if i > 0 {
			s.Fill(image.Rect(x, r.Min.Y+ruleIn, x+rule, r.Max.Y-ruleIn), theme.Rule)
		}
		lines := s.Broken(words, each-aside-aside, atlas.AxisPx, canvas.Sans)
		if len(lines) > most {
			s.Cut = append(s.Cut, words)
		}
		for k, l := range lines {
			s.Label(l, image.Pt(mid, r.Max.Y-wordsUp+wordsStep*k), each-aside, atlas.AxisPx, canvas.Sans, canvas.Middle)
		}
		s.Numbered(image.Pt(x+numberX, r.Min.Y+numberDown), i+1)
		switch i {
		case 0:
			s.smallCup(mid, base, false)
		case 1:
			s.smallCup(mid, base, true)
			s.phinOver(mid, base-smallTall, r.Min.Y)
		default:
			s.onIce(mid, base, r.Min.Y)
		}
	}
	s.putKey(r)
}

// smallCup is a cup with milk in it, coffee on that where there is some.
func (s *sheet) smallCup(mid, base int, coffee bool) {
	const edge = 4
	cup := image.Rect(mid-smallWide/2, base-smallTall, mid+smallWide/2, base)
	if coffee {
		s.Fill(image.Rect(cup.Min.X, base-milkTall-blackTall, cup.Max.X, base-milkTall), theme.Coffee)
	}
	s.filledBox(image.Rect(cup.Min.X, base-milkTall, cup.Max.X, base), milkFill, edge)
	s.openGlass(cup, smallEdge)
}

// phinOver is a phin on the cup whose brim is at rim: hot water over the grounds, drops falling from it.
func (s *sheet) phinOver(mid, rim, top int) {
	const (
		plate, thick      = 260, 10
		wide, tallest     = 160, 150
		over, edge        = 26, 6
		groundsTall, free = 34, 16
		drops, down, step = 3, 12, 18
		round             = 5
	)
	s.Fill(image.Rect(mid-plate/2, rim-thick, mid+plate/2, rim), theme.Black)
	tall := min(tallest, rim-thick-top-over)
	box := image.Rect(mid-wide/2, rim-thick-tall, mid+wide/2, rim-thick)
	s.Panel(box, 0, edge, theme.White, theme.Black)
	s.filledBox(image.Rect(box.Min.X+edge/2, box.Min.Y+free, box.Max.X-edge/2, box.Max.Y-groundsTall), waterFill, 0)
	s.filledBox(image.Rect(box.Min.X, box.Max.Y-groundsTall, box.Max.X, box.Max.Y), groundsFill, edge/2)
	for i := range drops {
		s.Disc(float64(mid), float64(rim+down+step*i), round, theme.Coffee)
	}
}

// onIce is a tall glass of ice with what was stirred poured on it.
func (s *sheet) onIce(mid, base, top int) {
	const (
		wide, over   = 170, 40
		full         = .78
		cube, edge   = .36, 4
		near, stroke = .25, 3
		far          = .7
	)
	glass := image.Rect(mid-wide/2, top+over, mid+wide/2, base)
	tall := float64(glass.Dy())
	s.filledBox(image.Rect(glass.Min.X, base-int(tall*full), glass.Max.X, base), stirredFill, 0)
	side := int(math.Round(wide * cube))
	for _, at := range [][2]float64{{.08, .2}, {.52, .3}, {.2, .48}, {.56, .6}, {.1, .74}} {
		x, y := glass.Min.X+int(wide*at[0]), base-int(tall*(at[1]+.1))-2*edge
		s.Panel(image.Rect(x, y, x+side, y+side), 0, edge, theme.White, theme.Black)
		z := float64(side)
		s.Line(float64(x)+z*near, float64(y)+z*far, float64(x)+z*far, float64(y)+z*near, stroke, theme.Black)
	}
	s.openGlass(glass, smallEdge)
}

// putKey says under the drawings what each fill stands for.
func (s *sheet) putKey(r image.Rectangle) {
	const down, side, up, edge, beside, next, px = 46, 34, 28, 3, 44, 12, 32
	x, y := r.Min.X, r.Max.Y+down
	for _, k := range []struct {
		of   func(x, y float64) color.RGBA
		name string
	}{{milkFill, "milk"}, {plainFill(theme.Coffee), "coffee"}, {groundsFill, "grounds"}, {waterFill, "hot water"}, {stirredFill, "stirred"}} {
		s.filledBox(image.Rect(x, y-up, x+side, y-up+side), k.of, edge)
		x = s.Say(k.name, image.Pt(x+beside, y), px, canvas.Sans, theme.Black, canvas.Start) + next
	}
	s.Label("not to scale", image.Pt(r.Max.X, y), r.Max.X-x, px, canvas.SerifItalic, canvas.End)
}
