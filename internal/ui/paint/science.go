package paint

import (
	"fmt"
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What a tap on a page of the principles or the beliefs asks for.
const (
	SciencePrinciple = ScienceActs + iota // its place in the list
	ScienceBeliefs
	ScienceTry    // the experiment of the principle
	ScienceAlso   // the place among what the principle leads to
	ScienceStudy  // the study beside the belief
	ScienceBeside // the page the belief leads to
)

// Science draws the pages of the principles and the beliefs. page is that of the list, less than
// nought for the one that has the principle last looked at; article says that there is one about what
// is showing and says what came of asking for it.
func (p *Painter) Science(h worded.Head, of application.SciencePage, page int, article bool, says string) atlas.Drawn {
	s := p.head(h)
	switch of.View {
	case application.OnePrinciple:
		if of.Principle.Drawn {
			s.scienceExtraction(of.Principle)
		} else {
			s.sciencePrinciple(p.photographs, of.Principle)
		}
		var own []atlas.Button
		if of.Principle.Try != "" {
			own = append(own, atlas.Button{Label: of.Principle.Try, Act: ScienceTry})
		}
		s.scienceStrip(of.Principle.ScienceStands, own, article, says)
	case application.OneBelief:
		s.scienceBelief(of.Belief)
		var own []atlas.Button
		if of.Belief.Study != "" {
			own = append(own, atlas.Button{Label: of.Belief.Study, Act: ScienceStudy})
		}
		if of.Belief.Leads != "" {
			own = append(own, atlas.Button{Label: of.Belief.Leads, Act: ScienceBeside})
		}
		s.scienceStrip(of.Belief.ScienceStands, own, article && len(own) < 2, says)
	default:
		if page < 0 {
			page = of.Chosen
		}
		page = min(page, len(of.Lists)-1)
		h.Credit = of.Lists[page].Credit
		s.scienceList(p.photographs, of.Lists[page].Groups)
		s.scienceTurning(page, len(of.Lists))
	}
	return s.Finish(h)
}

// scienceStrip draws the buttons between the arrows to the one before and the one after; an arrow that
// leads nowhere is grey.
func (s *sheet) scienceStrip(stands application.ScienceStands, own []atlas.Button, article bool, says string) {
	if !article && len(own) == 0 {
		own = []atlas.Button{{Label: worded.FiguresName, Act: atlas.Behind}}
	}
	n := len(own)
	if article {
		n++
	}
	earlier, later, strip := s.g.Stepped(n)
	s.Arrow(earlier, -1, stands.Before, atlas.Move, -1)
	s.Arrow(later, 1, stands.After, atlas.Move, 1)
	s.Pressed(strip, own...)
	if article {
		s.ReadIt(strip[len(own)], says)
	}
}

// scienceTurning draws the buttons of the list, which go no further than its ends.
func (s *sheet) scienceTurning(page, pages int) {
	const down = 64
	at := s.g.Along(4)
	s.Pressed(at[:1], atlas.Button{Label: "Previous", Act: atlas.Turn, At: page - 1, Idle: page == 0})
	s.Label(fmt.Sprintf("%d of %d", page+1, pages), image.Pt(at[1].Min.X+at[1].Dx()/2, at[1].Min.Y+down), at[1].Dx(), atlas.LongPx, canvas.SansBold, canvas.Middle)
	s.Pressed(at[2:], atlas.Button{Label: "Next", Act: atlas.Turn, At: page + 1, Idle: page == pages-1}, atlas.Button{Label: "Beliefs tested", Act: ScienceBeliefs})
}

// scienceList draws some groups, each with what shows it beside its lines (FR-063).
func (s *sheet) scienceList(from *atlas.Photographs, of []application.PrincipleGroup) {
	const least = atlas.Finger
	at := s.g.Science.List
	lines := 0
	down := func(g application.PrincipleGroup) int { return (len(g.Members) + at.Across - 1) / at.Across }
	for _, g := range of {
		lines += down(g)
	}
	high := (at.Of.Dy() - atlas.HeadBar*len(of) - at.Gap*(len(of)-1)) / lines
	if high < least {
		s.Cut = append(s.Cut, "the lines of the list")
	}
	y := at.Of.Min.Y
	for _, g := range of {
		s.Barred(image.Rect(at.Of.Min.X, y, at.Of.Max.X, y+atlas.HeadBar), fmt.Sprintf("%s, %d", g.Name, len(g.Members)))
		y += atlas.HeadBar
		side := image.Rect(at.Of.Min.X, y, at.Of.Min.X+at.Side, y+high*down(g))
		s.scienceShown(from, g, side)
		each := (at.Of.Max.X - side.Max.X) / at.Across
		for i, m := range g.Members {
			x := side.Max.X + each*(i%at.Across)
			r := image.Rect(x, y+high*(i/at.Across), x+each, y+high*(i/at.Across+1))
			if i%at.Across == at.Across-1 {
				r.Max.X = at.Of.Max.X
			}
			s.scienceLine(m, r)
		}
		y = side.Max.Y + at.Gap
	}
}

// scienceLine draws a principle with its short line under its name.
func (s *sheet) scienceLine(of application.PrincipleRow, r image.Rectangle) {
	const edge, inside, sign, up, down, namePx, linePx = 3, 18, 66, 6, 34, atlas.KeyPx, atlas.AppNamePx
	s.Panel(image.Rect(r.Min.X-edge, r.Min.Y-edge, r.Max.X, r.Max.Y), 0, edge, theme.White, theme.Black) // one line between two
	mid, room := r.Min.Y+r.Dy()/2, r.Dx()-sign
	s.Shrunk(of.Name, image.Pt(r.Min.X+inside, mid-up), room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
	s.Shrunk(of.Line, image.Pt(r.Min.X+inside, mid+down), room, canvas.Sans, canvas.Start, linePx, atlas.LeastPx)
	s.Onward(image.Pt(r.Max.X, mid))
	s.Spot(r, SciencePrinciple, of.At)
}

// scienceShown draws what shows a group: its photograph with a caption, else an emblem.
func (s *sheet) scienceShown(from *atlas.Photographs, of application.PrincipleGroup, r image.Rectangle) {
	const edge, inside, words, drop, highest = 3, 12, 44, 14, 1.6 // highest is the tallest a photograph is beside its width
	s.Panel(r, 0, edge, theme.White, theme.Black)
	if of.Shown == "" {
		s.scienceEmblem(of.ID, r)
		return
	}
	at := r.Inset(inside)
	if most := int(highest * float64(at.Dx())); at.Dy()-words+inside > most { // the caption stays near it
		at.Min.Y = r.Min.Y + (r.Dy()-most-words)/2
		at.Max.Y = at.Min.Y + most + words - inside
	}
	foot := at.Max.Y + inside
	at.Max.Y -= words - inside
	s.Photographs(from, true, false, atlas.Shown{Key: of.Shown, Held: true, Box: at})
	s.Label(of.Caption, image.Pt(r.Min.X+r.Dx()/2, foot-drop), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
}

// scienceEmblem draws what a group with no photograph is about: a bean, a glass of water, a spoon, a
// thermometer.
func (s *sheet) scienceEmblem(id string, r image.Rectangle) {
	w, h := float64(r.Dx()), float64(r.Dy())
	cx, cy := float64(r.Min.X)+w/2, float64(r.Min.Y)+h/2
	switch id {
	case "science-in-the-bean":
		s.emblemBean(cx, cy, w*.26, math.Min(h*.36, w*.42))
	case "science-water":
		b, t := w*.5, math.Min(h*.62, w*.7)
		s.labGlass(cx-b/2, cy+t/2, b, t*.8, t, labPoured, 0, 0)
	case "science-taste":
		s.emblemSpoon(cx, cy, math.Min(h*.24, w*.16))
	case "science-heat":
		s.emblemHeat(cx, cy, math.Min(h*.7, w*.8))
	}
}

// turnedAbout is a point that lies so far from a middle, turned about it by some degrees.
func turnedAbout(cx, cy, degrees float64) func(x, y float64) [2]float64 {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return func(x, y float64) [2]float64 { return [2]float64{cx + x*cos - y*sin, cy + x*sin + y*cos} }
}

// oval are the points round an ellipse about a middle that at places.
func oval(rx, ry float64, at func(x, y float64) [2]float64) (out [][2]float64) {
	const points = 48
	for i := range points {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / points)
		out = append(out, at(rx*cos, ry*sin))
	}
	return out
}

func (s *sheet) emblemBean(cx, cy, rx, ry float64) {
	const slant, edge, seam, steps, bend = 18, 6, 7, 24, .35
	at := turnedAbout(cx, cy, slant)
	body := oval(rx, ry, at)
	s.Polygon(body, theme.Grey)
	s.Edged(body, edge, theme.Black)
	var line [][2]float64
	for i := range steps + 1 { // the seam swings to one side, then to the other
		t := -1 + 2*float64(i)/steps
		line = append(line, at(-rx*bend*math.Sin(math.Pi*t), ry*t))
	}
	screens.Strokes(s.Canvas, theme.Black, seam, line)
}

func (s *sheet) emblemSpoon(cx, cy, r float64) {
	const slant, handle, edge, long, bowl, wide, deep = -35, 12, 7, 3, .9, 1.3, .85
	at := turnedAbout(cx, cy, slant)
	screens.Strokes(s.Canvas, theme.Black, handle, [][2]float64{at(0, 0), at(r*long, 0)})
	body := oval(r*wide, r*deep, func(x, y float64) [2]float64 { return at(x-r*bowl, y) })
	s.Polygon(body, theme.Grey)
	s.Edged(body, edge, theme.Black)
}

func (s *sheet) emblemHeat(cx, cy, tall float64) {
	const (
		bulb, tube, inner, edge = 24, 13, 7, 6
		filled, first, apart    = .1, .36, .15
		marks, from, to, line   = 4, 22, 44, 5
	)
	foot := cy + tall/2 - bulb
	s.Panel(labBox(cx-tube, cy-tall/2, 2*tube, tall-bulb), 0, edge, theme.White, theme.Black)
	s.Disc(cx, foot, bulb+edge/2, theme.Black)
	s.Disc(cx, foot, bulb-edge/2, theme.Warm)
	s.Fill(labBox(cx-inner, cy-tall*filled, 2*inner, foot-cy+tall*filled), theme.Warm)
	for k := range marks {
		y := cy - tall*first + tall*apart*float64(k)
		s.Line(cx+from, y, cx+to, y, line, theme.Black)
	}
}
