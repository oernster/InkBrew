package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// beliefBars tell the bars beside each other apart without a colour (NFR-COLOUR-004).
var beliefBars = []labSurface{labPlain(theme.White), labGrounds, labDrink}

// beliefPx is the size of the words under a chart that takes all the width.
const beliefPx = 39

// scienceBelief draws a belief beside what was found, under which conditions and in whose words
// (FR-065).
func (s *sheet) scienceBelief(of application.BeliefPage) {
	const (
		edge, inside, titlePx, questionPx = 5, 28, atlas.AsidePx, 46
		headUp, wordsUp                   = .36, .18 // of the box
		under, more                       = 64, 12   // from the last rule to the heading of the words; more to a larger one
	)
	at := s.g.Science.Belief
	q := at.Question
	s.Panel(q, 0, edge, theme.Answer, theme.Black)
	high := float64(q.Dy())
	s.Say("What is believed, put as a question", image.Pt(q.Min.X+inside, q.Min.Y+int(headUp*high)), titlePx, canvas.SansBold, theme.Black, canvas.Start)
	s.Shrunk(of.Question, image.Pt(q.Min.X+inside, q.Max.Y-int(wordsUp*high)), q.Dx()-2*inside, canvas.SerifBold, canvas.Start, questionPx, atlas.SmallPx)
	if of.Chart == nil {
		at.Words.TitleY = s.beliefConditions(of, atlas.Column{X: at.Words.X, Room: at.Words.Room, TitleY: at.Words.TitleY}, at.Columns) + under + more
		s.labPassages(beliefPassages(of, true), at.Words)
		return
	}
	s.beliefChart(*of.Chart, at.Chart, at.ChartTall, at.Bars)
	below := at.Chart.Min.Y + at.ChartTall + at.Below
	if at.Columns > 1 { // all of it one under another
		at.Words.TitleY = s.beliefConditions(of, atlas.Column{X: at.Conditions.X, Room: at.Conditions.Room, TitleY: below}, at.Columns) + under
		at.Words.Px = beliefPx
		s.labPassages(beliefPassages(of, true), at.Words)
		return
	}
	beside := atlas.Passage{Column: at.Conditions, Foot: at.Words.Foot, Px: atlas.AsidePx}
	beside.TitleY = s.beliefConditions(of, at.Conditions, at.Columns) + under
	end := s.labPassages([]labPassage{{Label: of.Words.Label, Words: of.Words.Words}}, beside)
	at.Words.TitleY, at.Words.Px = below, atlas.AsidePx
	if end > below-at.Words.Px { // the words beside go on past the chart: the rest keeps to its width
		at.Words.Room = at.Chart.Dx()
	}
	s.labPassages(beliefPassages(of, false), at.Words)
}

// beliefPassages are the words of a belief: each under its heading where the study's own are among them,
// else the others alone, each after its name in a line.
func beliefPassages(of application.BeliefPage, headed bool) (out []labPassage) {
	if headed {
		out = append(out, labPassage{Label: of.Words.Label, Words: of.Words.Words})
	}
	if of.Remark != "" {
		out = append(out, labPassage{Words: of.Remark, Aside: headed})
	}
	for _, w := range of.Others {
		if headed {
			out = append(out, labPassage{Label: w.Heading, Words: w.Words})
		} else {
			out = append(out, labPassage{Words: w.Who + ": " + w.Words})
		}
	}
	return out
}

// beliefConditions draws how the values were measured, in so many columns: each name with its value at
// the other end of the line, on more than one where it has several and no room. It answers the last rule.
func (s *sheet) beliefConditions(of application.BeliefPage, at atlas.Column, columns int) (end int) {
	const down, apart, step, rule, between, more = 58, 50, 62, 20, 24, 46
	if of.Under == "" {
		return at.TitleY - down
	}
	s.Say(of.Under, image.Pt(at.X, at.TitleY), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Start)
	each := (at.Room - (columns-1)*apart) / columns
	most := (len(of.Conditions) + columns - 1) / columns
	y := 0
	for i, r := range of.Conditions {
		if i%most == 0 {
			y = at.TitleY + down
		}
		x := at.X + (i/most)*(each+apart)
		name := s.WidthOf(r.Label, atlas.KeyPx, canvas.Sans)
		s.Label(r.Label, image.Pt(x, y), each, atlas.KeyPx, canvas.Sans, canvas.Start)
		room, some := each-name-between, []string{r.Value}
		if s.WidthOf(r.Value, atlas.AxisPx, canvas.SansBold) > room {
			some = strings.SplitAfter(r.Value, "; ")
		}
		for j, v := range some {
			if j > 0 {
				y += more
			}
			s.Shrunk(strings.TrimSpace(v), image.Pt(x+each, y), room, canvas.SansBold, canvas.End, atlas.KeyPx, atlas.LeastPx)
		}
		s.Ruled(x, x+each, y+rule)
		end = max(end, y+rule)
		y += step
	}
	return end
}

// beliefChart draws the values of a study beside each other, each with a thin line as long as it was
// spread.
func (s *sheet) beliefChart(of application.BeliefChart, r image.Rectangle, tall, axis int) {
	const (
		titleDown, wide, nameDown = 48, .76, 46
		spread, foot              = 6, 24
		base, aside, drop         = 5, 14, 12
		plate, plateUp, plateIn   = 62, 90, 14
		valueDown, right          = 45, 8
	)
	s.Shrunk(of.Title, image.Pt(r.Min.X, r.Min.Y), r.Dx(), canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.LeastPx)
	at := atlas.Scales{Box: image.Rect(r.Min.X+axis, r.Min.Y+titleDown, r.Max.X-right, r.Min.Y+titleDown+tall), Across: worded.Scale{To: float64(len(of.Bars))}, Up: of.Scale}
	for _, m := range of.Scale.Marks { // a fine line at each mark, no box about them
		y := int(at.To([2]float64{0, m.At})[1])
		s.Ruled(at.Box.Min.X, at.Box.Max.X, y)
		s.Shrunk(m.Label, image.Pt(at.Box.Min.X-aside, y+drop), axis-aside, canvas.Sans, canvas.End, atlas.AxisPx, atlas.LeastPx)
	}
	for i, b := range of.Bars {
		middle := float64(i) + .5
		up := func(v float64) [2]float64 { return at.To([2]float64{middle, v}) }
		from, to := at.To([2]float64{middle - wide/2, b.Value}), at.To([2]float64{middle + wide/2, 0})
		s.labBoxed(image.Rect(int(from[0]), int(from[1]), int(to[0]), int(to[1])), beliefBars[i%len(beliefBars)])
		low, high := up(b.Value-b.Spread), up(b.Value+b.Spread)
		s.Line(low[0], low[1], high[0], high[1], spread, theme.Black)
		for _, e := range [][2]float64{low, high} {
			s.Line(e[0]-foot, e[1], e[0]+foot, e[1], spread, theme.Black)
		}
		says := image.Rect(int(from[0])+plateIn, int(to[1])-plateUp, int(to[0])-plateIn, int(to[1])-plateUp+plate)
		s.Panel(says, 0, 3, theme.White, theme.Black)
		s.Shrunk(b.Says, image.Pt(says.Min.X+says.Dx()/2, says.Min.Y+valueDown), says.Dx()-plateIn, canvas.SansBold, canvas.Middle, atlas.KeyPx, atlas.LeastPx)
		s.Shrunk(b.Name, image.Pt(says.Min.X+says.Dx()/2, at.Box.Max.Y+nameDown), at.Box.Dx()/len(of.Bars), canvas.SansBold, canvas.Middle, atlas.KeyPx, atlas.LeastPx)
	}
	s.Line(float64(at.Box.Min.X), float64(at.Box.Max.Y), float64(at.Box.Max.X), float64(at.Box.Max.Y), base, theme.Black)
}
