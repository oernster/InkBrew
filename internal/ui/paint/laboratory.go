package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What a tap on a page of the laboratory asks for.
const (
	LabSee   = LaboratoryActs + iota // the experiment, by its view
	LabLess                          // the knob
	LabMore                          // the knob
	LabHold                          // 1 to hold the ratio, 0 to set both
	LabValue                         // 0 for the first cup, 1 for the second
	LabReset
)

// Laboratory draws the pages of the experiments.
func (p *Painter) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	s := p.head(h)
	switch of.View {
	case application.TheRatio:
		s.labRatio(of)
	case application.TheExtraction:
		s.labExtraction(of)
	case application.TheAmount:
		s.labAmount(of)
	case application.TheDilution:
		s.labDilution(of)
	default:
		s.labCards(of.Cards)
		return s.Finish(h)
	}
	var buttons []atlas.Button
	for _, c := range of.Beside {
		buttons = append(buttons, atlas.Button{Label: c.Name, Act: LabSee, At: int(c.View)})
	}
	buttons = append(buttons, atlas.Button{Label: "Reset", Act: LabReset})
	s.Pressed(s.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// labCards draws the experiments to choose from (FR-071).
func (s *sheet) labCards(of []application.LabCard) {
	const (
		namePx, asksPx, side    = 54, atlas.KeyPx, 20
		nameUp, asksUp, twoUp   = 92, 36, 82 // from the foot of a card; twoUp is the first of two lines
		higher, step, words     = 36, 46, 166
		insideWide, insideTall  = 60, 30
		aboveWide, drawnHighest = 44, 420
	)
	for i, c := range of {
		r := s.g.Laboratory.Cards[i]
		s.Card(r)
		lines := s.Broken(c.Asks, r.Dx()-2*side, asksPx, canvas.Sans)
		up, first := nameUp, asksUp
		if len(lines) > 1 {
			up, first = nameUp+higher, twoUp
		}
		mid := r.Min.X + r.Dx()/2
		s.Shrunk(c.Name, image.Pt(mid, r.Max.Y-up), r.Dx()-side, canvas.SansBold, canvas.Middle, namePx, atlas.LabelPx)
		for k, l := range lines {
			s.Label(l, image.Pt(mid, r.Max.Y-first+k*step), r.Dx()-side, asksPx, canvas.Sans, canvas.Middle)
		}
		art := image.Rect(r.Min.X+insideWide, r.Min.Y+aboveWide, r.Max.X-insideWide, r.Max.Y-words)
		if !s.g.Wide() {
			art = image.Rect(r.Min.X+insideTall, r.Min.Y+insideTall, r.Max.X-insideTall, r.Max.Y-words-higher)
			mid := (art.Min.Y + art.Max.Y) / 2
			art.Min.Y, art.Max.Y = mid-drawnHighest/2, mid+drawnHighest/2
		}
		s.labCardArt(c.View, art)
		s.Spot(r, LabSee, int(c.View))
	}
}

// labCardArt draws what an experiment is about.
func (s *sheet) labCardArt(of application.LaboratoryView, r image.Rectangle) {
	x, y, w, h := float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy())
	switch of {
	case application.TheRatio:
		const parts, lying, standing = 16, 8, 4
		across := lying
		if !s.g.Wide() {
			across = standing
			r = r.Inset(r.Dx() / parts)
		}
		s.labSquares(r, parts, across, "")
	case application.TheExtraction:
		const taken, deep, edge = .18, .3, 20
		x, w = x+edge, w-2*edge
		s.labBoxed(labBox(x, y+h*.1, w, h*deep), labGrounds)
		s.labBoxed(labBox(x, y+h*.1, w*taken, h*deep), labSolid)
		s.labBoxed(labBox(x, y+h*.6, w*taken, h*deep), labSolid)
		s.Dashed([][2]float64{{x + w*taken, y + h*.4}, {x + w*taken, y + h*.6}}, labEdge, atlas.Dashes{On: 12, Off: 9}, theme.Black)
	case application.TheAmount:
		const tall, wide, small, few, many, marked = 340, 850, .543, 12, 20, 10
		k := math.Min(h/tall, w/wide)
		s.labCup(x+w/2-270*k, y+h, k*small, few, marked)
		s.labCup(x+w/2+110*k, y+h, k, many, marked)
	default:
		const widest, share, parts, marked, n = 170, .2, 4, 8, 12
		b, foot := math.Min(w*share, widest), y+h-6
		one := (h - 40) / parts
		for _, g := range []struct {
			mid, high float64
			with      labSurface
			n         int
		}{{.14, one, labDrink, n}, {.5, one * (parts - 1), labPoured, 0}, {.86, one * parts, labDrink, n}} {
			s.labGlass(x+w*g.mid-b/2, foot, b, g.high, h-10, g.with, g.n, marked)
		}
		s.labSigns(r, .62)
	}
}

// labSigns draws a plus and an equals between three glasses.
func (s *sheet) labSigns(r image.Rectangle, down float64) {
	const px = 72
	for at, sign := range map[float64]string{.32: "+", .68: "="} {
		s.Say(sign, image.Pt(r.Min.X+int(at*float64(r.Dx())), r.Min.Y+int(down*float64(r.Dy()))), px, canvas.SansBold, theme.Black, canvas.Middle)
	}
}

// labSquares draws one square of coffee with so many parts in all beside it, the last of them in part:
// so many across at most, more where they would not fit. one stands in the coffee where it has room.
func (s *sheet) labSquares(r image.Rectangle, parts float64, across int, one string) {
	const (
		air, edged, onePx = .08, 40, 36
		hair              = 1e-9
	)
	n := int(math.Ceil(parts - hair))
	w, h := float64(r.Dx()), float64(r.Dy())
	side := func(across int) float64 {
		rows := (n + across - 1) / across
		return math.Min(w/float64(across), h/float64(rows))
	}
	if n < across {
		across = n
	}
	for n > across && side(across+1) > side(across) {
		across++
	}
	each := side(across)
	gap := each * air
	rows := (n + across - 1) / across
	left, top := float64(r.Min.X)+(w-each*float64(across))/2, float64(r.Min.Y)+(h-each*float64(rows))/2
	for k := range n {
		part := math.Min(1, parts-float64(k))
		at := labBox(left+each*float64(k%across), top+each*float64(k/across), math.Max(1, (each-gap)*part), each-gap)
		with := labPoured
		if k == 0 {
			with = labSolid
		}
		if each < edged { // too small for a line round it
			s.labFilled(at, with)
			continue
		}
		s.labBoxed(at, with)
	}
	coffee := labBox(left, top, each-gap, each-gap)
	if px := s.Fitting(one, coffee.Dx()-2*labEdge, canvas.SansBold, onePx, atlas.LeastPx); one != "" && s.WidthOf(one, px, canvas.SansBold) <= coffee.Dx()-2*labEdge {
		s.Say(one, image.Pt(coffee.Min.X+coffee.Dx()/2, coffee.Min.Y+coffee.Dy()/2+screens.LabelDrop(px)), px, canvas.SansBold, theme.White, canvas.Middle)
	}
}
