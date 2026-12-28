package paint

import (
	"image"
	"strings"

	charted "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// manyBars draws the bars of a study of many values side by side, in two lines where the page is narrow;
// under them what the marked one is with what all of them share. A tap on a bar marks it.
func (s *sheet) manyBars(of application.StudyPage, at layout.ManyBars) {
	const (
		down, axis, under = 36, 90, 90 // the chart under its title; the room of its scale; from one line of bars to the next
		stepperTall       = 108
		toFacts, factStep = 46, 62
		wordsDown         = 36
		signRoom          = 24
		roomFor           = 4 // figures under the bars where these are as tall as they may be
	)
	narrow := at.Words.X == at.Under.X
	top := at.Chart.TitleY + down
	if narrow { // the sign over a bar at the right would stand in the words over it
		top, at.Tall = top+signRoom, at.Tall-signRoom/at.Lines
	} else {
		at.Tall -= factStep * max(0, len(of.Shared)-roomFor)
	}
	each := (len(of.Bars) + at.Lines - 1) / at.Lines
	y := top
	for from := 0; from < len(of.Bars); from += each {
		s.upright(of, from, min(from+each, len(of.Bars)), screens.Rect(at.Chart.X+axis, y, at.Chart.Room-axis, at.Tall), each)
		y += at.Tall + under
	}
	s.Stepper(screens.Rect(at.Under.X, y, at.Under.Room, stepperTall), of.Marked, atlas.Asks{Act: SeeBarBeside, At: -1}, atlas.Asks{Act: SeeBarBeside, At: 1})
	facts := y + stepperTall + toFacts
	if narrow {
		s.halvesAndSaid(of.Shared, of.Words, atlas.Column{X: at.Under.X, Room: at.Under.Room, TitleY: facts}, factStep, atlas.KeyPx)
		return
	}
	s.Rows(of.Shared, at.Under, facts, factStep, s.g.End(), atlas.SmallPx)
	s.wordsIn(paragraphs(of.Words), atlas.Column{X: at.Words.X, Room: at.Words.Room, TitleY: y + wordsDown}, atlas.AsidePx)
}

// upright draws some of the bars in r, each as wide as each of so many would be. What a group of them shares
// stands under its first; not where the bars are sorted by what they say.
func (s *sheet) upright(of application.StudyPage, from, to int, r image.Rectangle, each int) {
	const (
		grid, aside, drop = 2, 14, 12
		share, edge       = .72, 3
		line, cap         = 4, 7
		over, wing, high  = 14, 18, 30 // the sign over the marked bar
		tick, axis        = 52, 5
	)
	wide := float64(r.Dx()) / float64(each)
	r.Max.X = r.Min.X + int(wide*float64(to-from))
	on := atlas.Scales{Box: r, Across: charted.Scale{To: float64(each)}, Up: of.Scale}
	y := func(v float64) float64 { return on.To([2]float64{0, v})[1] }
	for _, m := range of.Scale.Marks {
		at := int(y(m.At))
		s.Fill(image.Rect(r.Min.X, at-grid/2, r.Max.X, at+grid/2), theme.Rule)
		s.Say(m.Label, image.Pt(r.Min.X-aside, at+drop), atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	}
	for i := from; i < to; i++ {
		b := of.Bars[i]
		left := float64(r.Min.X) + wide*float64(i-from)
		mid, half := left+wide/2, wide*share/2
		fill := b.Fill
		if i == of.Chosen && fill == application.PlainBar {
			fill = application.HotBar
		}
		s.filledBox(image.Rect(int(mid-half), min(int(y(b.At)), r.Max.Y-edge), int(mid+half), r.Max.Y), sideFill[fill], edge)
		if b.High > b.Low {
			s.Line(mid, y(b.Low), mid, y(b.High), line, theme.Black)
			for _, v := range []float64{b.Low, b.High} {
				s.Line(mid-cap, y(v), mid+cap, y(v), line, theme.Black)
			}
		}
		if i == of.Chosen {
			tip := y(b.High) - over
			s.Polygon([][2]float64{{mid, tip}, {mid - wing, tip - high}, {mid + wing, tip - high}}, theme.Black)
		}
		s.Spot(image.Rect(int(left), r.Min.Y, int(left+wide), r.Max.Y), SeeBar, i)
		if b.Group != "" && !of.MostFirst && (i == from || b.Group != of.Bars[i-1].Group) {
			s.Line(left, float64(r.Max.Y), left, float64(r.Max.Y+tick), line, theme.Black)
			before := ""
			if i > from {
				before = of.Bars[i-1].Group
			}
			s.groupUnder(of.Bars[i:to], before, image.Pt(int(left), r.Max.Y), wide)
		}
	}
	s.Line(float64(r.Min.X), float64(r.Min.Y), float64(r.Min.X), float64(r.Max.Y), axis, theme.Black)
	s.Line(float64(r.Min.X), float64(r.Max.Y), float64(r.Max.X), float64(r.Max.Y), axis, theme.Black)
}

// groupUnder names the group that the first of some bars belongs to in the room under those of it, with no
// more than tells it from the group before.
func (s *sheet) groupUnder(of []application.StudyBar, before string, at image.Point, wide float64) {
	const aside, down, gap = 8, 32, 6
	n := 1
	for n < len(of) && of[n].Group == of[0].Group {
		n++
	}
	name := of[0].Group
	for {
		first, rest, more := strings.Cut(name, ", ")
		if gone, left, _ := strings.Cut(before, ", "); !more || gone != first {
			break
		} else {
			name, before = rest, left
		}
	}
	if strings.HasPrefix(of[0].Name, name) {
		name = of[0].Name // the mark of its first has that of the group in it
	}
	s.InTwo(name, image.Pt(at.X+aside, at.Y+down), int(wide*float64(n))+gap-aside-aside, atlas.AxisPx, canvas.SansBold, canvas.Start)
}
