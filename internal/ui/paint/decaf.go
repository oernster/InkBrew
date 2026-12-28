package paint

import (
	"image"
	"image/color"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What a tap on the page of the processes asks for.
const (
	DecafWay     atlas.Act = DecafActs + iota // the process
	DecafFirst                                // the first process sold
	DecafStudies                              // every study of caffeine
	DecafMissing                              // what is not known
)

// Decaf draws the page of how caffeine is taken out (FR-062).
func (p *Painter) Decaf(h worded.Head, of application.DecafPage) atlas.Drawn {
	const (
		edge             = 3
		nameDown, namePx = 48, 40
		wordsDown        = 100
		inside           = 24
		mostLines        = 6
		onward           = 28 // what the sign of a way on takes of the title's room
		key              = "Grey: green beans. White marks: caffeine. Not to scale."
	)
	s, at := p.head(h), p.g.Decaf
	s.Barred(at.Bar, "Before roasting")
	for i, w := range of.Processes {
		r := at.Ways[i]
		s.Panel(r, 0, edge, theme.White, theme.Black)
		s.vessels(image.Rect(r.Min.X, r.Min.Y, r.Min.X+at.Side, r.Max.Y), w.Solvents)
		x, room := r.Min.X+at.Side, r.Dx()-at.Side-inside
		s.Shrunk(w.Name, image.Pt(x, r.Min.Y+nameDown), room-onward, canvas.SansBold, canvas.Start, namePx, atlas.AxisPx)
		s.Para(w.Told, image.Pt(x, r.Min.Y+wordsDown), room, mostLines, at.Px, at.Step)
		s.Onward(image.Pt(r.Max.X, r.Min.Y+nameDown-screens.LabelDrop(namePx)))
		s.Spot(r, DecafWay, i)
	}
	s.Label(key, at.Key, at.Bar.Dx(), atlas.AxisPx, canvas.Sans, canvas.Start)
	s.left(at.Left, of)
	own := []atlas.Button{{Label: "All studies", Act: DecafStudies}, {Label: "What is missing", Act: DecafMissing}}
	if of.First.Name != "" {
		own = append(own, atlas.Button{Label: of.First.Name, Act: DecafFirst})
	}
	s.Pressed(s.g.Along(len(own)), own...)
	return s.Finish(h)
}

// vessels draws what a process is done in: a vessel for each solvent with its formula under it.
func (s *sheet) vessels(r image.Rectangle, of []application.Solvent) {
	const (
		one, several = 180, 130
		apart, down  = 20, 22
		words, up    = 88, 22 // under the vessels
	)
	wide := one
	if len(of) > 1 {
		wide = several
	}
	x := r.Min.X + (r.Dx()-len(of)*(wide+apart)+apart)/2
	for _, w := range of {
		s.vessel(image.Rect(x, r.Min.Y+down, x+wide, r.Max.Y-words+down), theme.Solvents[w.Formula])
		s.Label(w.Formula, image.Pt(x+wide/2, r.Max.Y-up), wide+apart, atlas.AxisPx, canvas.Sans, canvas.Middle)
		x += wide + apart
	}
}

// vessel draws one: green beans at its foot, what they lose over them.
func (s *sheet) vessel(r image.Rectangle, liquid color.RGBA) {
	const (
		edge, line       = 6, 4
		beans, across    = 6, 3
		beanWide         = .11 // of the vessel, from the middle of a bean
		beanTall         = 16
		first, apart     = .2, .3 // of the vessel
		foot, over       = 28, 42
		marks, round     = 8, 8
		markEdge         = 3
		aside, top, rest = 10, 8, 100 // the room of the marks
	)
	s.Panel(r, 0, edge, liquid, theme.Black)
	x, w := float64(r.Min.X), float64(r.Dx())
	for k := range beans {
		cx, cy := x+w*(first+apart*float64(k%across)), float64(r.Max.Y-foot-over*(k/across))
		s.Polygon(ellipse(cx, cy, w*beanWide+line/2, beanTall+line/2), theme.Black)
		s.Polygon(ellipse(cx, cy, w*beanWide-line/2, beanTall-line/2), theme.GreenBeans)
	}
	area := image.Rect(r.Min.X+aside, r.Min.Y+top, r.Max.X-aside, r.Max.Y-rest)
	columns := marks / 2
	if area.Dy() > area.Dx() {
		columns = 2
	}
	for _, box := range atlas.Grid(area, columns, marks/columns, 0) {
		cx, cy := float64(box.Min.X+box.Max.X)/2, float64(box.Min.Y+box.Max.Y)/2
		s.Disc(cx, cy, round+markEdge/2, theme.Black)
		s.Disc(cx, cy, round-markEdge/2, theme.CaffeineInBeans)
	}
}

// ellipse is one that lies level.
func ellipse(cx, cy, wide, tall float64) (out [][2]float64) {
	const steps = 40
	for i := range steps {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / steps)
		out = append(out, [2]float64{cx + wide*cos, cy + tall*sin})
	}
	return out
}

// left draws what is left of the caffeine: the values of the food tables, that it is never none and what a
// study found.
func (s *sheet) left(r image.Rectangle, of application.DecafPage) {
	const (
		title, unit     = "What is left", "Caffeine in 100 g of instant powder, as printed"
		unitDown        = 50
		unitPx, unitBy  = 36, 46
		most            = 2
		barTall, apart  = 46, 10
		nameWide, after = 270, 14
		names           = 470 // what the names and the figures take beside the longest bar
		edge, valuePx   = 4, 38
		under, between  = 18, 44
		sentence        = 48
		toStudy         = 16
	)
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), title)
	x, y := r.Min.X, r.Min.Y+atlas.HeadBar+unitDown
	if len(of.Left) > 0 {
		y = s.Para(unit, image.Pt(x, y), r.Dx(), most, unitPx, unitBy) + apart
	}
	highest := 0.
	for _, t := range of.Left {
		highest = max(highest, t.Regular.Value, t.Less.Value)
	}
	for _, t := range of.Left {
		s.Label(t.Table, image.Pt(x, y), r.Dx(), unitPx, canvas.SansBold, canvas.Start)
		y += under
		for _, v := range []struct {
			name string
			of   application.DecafValue
			fill color.RGBA
		}{{"regular", t.Regular, theme.Regular}, {"decaffeinated", t.Less, theme.Decaffeinated}} {
			foot := y + barTall - after + 2
			s.Label(v.name, image.Pt(x, foot), nameWide, unitPx, canvas.Sans, canvas.Start)
			long := int(v.of.Value / highest * float64(r.Dx()-names))
			s.Panel(image.Rect(x+nameWide, y, x+nameWide+long, y+barTall), 0, edge, v.fill, theme.Black)
			s.Label(v.of.Printed+" mg", image.Pt(x+nameWide+long+after, foot), names-nameWide-after, valuePx, canvas.SansBold, canvas.Start)
			y += barTall + apart
		}
		y += between
	}
	lines := (r.Max.Y - y) / sentence
	y = s.Para(of.Never, image.Pt(x, y), r.Dx(), lines, valuePx, sentence)
	if of.Study != "" {
		s.Flowed([]atlas.Said{{Words: of.Study}}, atlas.Flow{Beside: atlas.Column{X: x, Room: r.Dx(), TitleY: y + toStudy}, Foot: r.Max.Y}, valuePx, atlas.AxisPx)
	}
}

// DecafTold draws the page of one of the subjects of decaffeination (FR-062).
func (p *Painter) DecafTold(h worded.Head, of application.PlantTold, says string) atlas.Drawn {
	return p.told(h, of, DecafTold, says)
}
