package paint

import (
	"fmt"
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// joinedWords are sentences one after another.
func joinedWords(of []string) string { return strings.Join(of, " ") }

// Degree draws a degree of roast large, what is told of near it and all eleven, each of which a tap
// shows; says is what came of asking for the article.
func (p *Painter) Degree(h worded.Head, of application.DegreePage, says string) atlas.Drawn {
	const (
		heatPx, apart, line, up, namePx, sayPx = 84, 44, 4, 66, 42, 38
		nameDown, sayDown, sayStep, most       = 74, 132, 50, 2
		edge, onEdge, tilePx, first, step      = 3, 14, atlas.AxisPx, 40, 38
	)
	s, g := p.head(h), p.g.Bean.Degree
	big := atlas.Shown{Key: of.Shot, Held: true, Box: g.Photo}
	s.Photographs(p.photographs, false, true, big)
	s.Outline(g.Photo, edge, theme.Black)

	x, y := g.Words.X, g.Words.TitleY
	end := s.Label(of.Fahrenheit, image.Pt(x, y), g.Words.Room, heatPx, canvas.SansBold, canvas.Start) + apart
	s.Fill(screens.Rect(end, y-up, line, up+line), theme.Black)
	s.Label(of.Celsius, image.Pt(end+apart, y), g.Words.X+g.Words.Room-end-apart, heatPx, canvas.SansBold, canvas.Start)
	s.Shrunk(of.Name, image.Pt(x, y+nameDown), g.Words.Room, canvas.Sans, canvas.Start, namePx, atlas.LeastPx)
	y = s.Para(of.NotTheSame, image.Pt(x, y+sayDown), g.Words.Room, most, sayPx, sayStep)
	s.Para(of.Coffee, image.Pt(x, y), g.Words.Room, most, sayPx, sayStep)
	s.Passages([]string{of.Worked}, 1, g.Worked)
	if len(of.Near) > 0 {
		s.Barred(g.Bar, "Near this temperature")
		s.Passages(of.Near, len(of.Near), g.Near)
	}

	var tiles []atlas.Shown
	for i, d := range of.All {
		tiles = append(tiles, atlas.Shown{Key: d.Shot, Held: true, Box: g.All[i]})
	}
	s.Photographs(p.photographs, true, true, tiles...)
	for i, d := range of.All {
		r, wide, style := g.All[i], edge, canvas.Sans
		if d.On {
			wide, style = onEdge, canvas.SansBold
		}
		s.Outline(r, wide, theme.Black)
		for n, words := range []string{d.Fahrenheit, d.Celsius} {
			s.Label(words, image.Pt((r.Min.X+r.Max.X)/2, r.Max.Y+first+step*n), r.Dx(), tilePx, style, canvas.Middle)
		}
		s.Spot(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y+first+step), SeeDegree, i)
	}

	s.Arrow(g.Earlier, -1, of.Less, atlas.Move, -1)
	s.Arrow(g.Later, 1, of.More, atlas.Move, 1)
	s.Label(of.Place, image.Pt(g.Place.X, g.Place.TitleY), g.Place.Room, atlas.LongPx, canvas.SansBold, canvas.Middle)
	s.Choice(g.Roasts, "The roasts, measured", false, SeeRoasts, 0)
	s.ReadIt(g.Article, says)
	return s.Finish(h)
}

// How the lines of the roasts are drawn: they only join the points.
var joins = screens.Dashes{On: 14, Off: 12}

const joinWide = 5

// roastMark draws the mark of a roast, a shape of its own.
func (s *sheet) roastMark(at point, roast int, r float64) {
	shapes := [][]point{nil, {{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}, {{0, -1.35}, {1.35, 0}, {0, 1.35}, {-1.35, 0}}, {{0, -1.3}, {1.25, .95}, {-1.25, .95}}}
	a := art{s.Canvas, at, r}
	ring := a.round(0, 0, 1, 1, 0)
	if of := shapes[roast]; of != nil {
		ring = nil
		for _, p := range of {
			ring = append(ring, a.to(p[0], p[1]))
		}
	}
	s.Polygon(ring, theme.Measured[roast])
	screens.Strokes(s.Canvas, theme.Black, edged, atlas.Closed(ring))
}

// Roasts draws the four measured roasts (FR-037).
func (p *Painter) Roasts(h worded.Head, of application.RoastsPage) atlas.Drawn {
	const titlePx = 40
	s, g := p.head(h), p.g.Bean.Roasts
	s.Label("Temperature in °C against minutes from the start", image.Pt(g.Title.X, g.Title.TitleY), g.Title.Room, titlePx, canvas.SansBold, canvas.Start)
	s.roastChart(g.Chart, of)
	named := !g.Coffees.Empty()
	if named {
		s.roastKeys(g.Coffees, g.Moments, of)
	}
	s.roastTable(g.Table, g.First, g.Step, of, named)

	const px, step, most = atlas.AxisPx, 43, 3
	y := g.Foot.TitleY
	if !named {
		var some []string
		for i, m := range of.Moments {
			some = append(some, fmt.Sprintf("%d %s", i+1, m))
		}
		y = s.Para("Moments: "+strings.Join(some, "; ")+".", image.Pt(g.Foot.X, y), g.Foot.Room, most, px, step)
	}
	s.Para(of.Joined+" "+of.TheRoaster, image.Pt(g.Foot.X, y), g.Foot.Room, most, px, step)
	s.Pressed(p.g.Along(2), atlas.Button{Label: "Eleven degrees of roast", Act: SeeDegrees}, atlas.Button{Label: "The roast profile", Act: SeeProfile})
	return s.Finish(h)
}

// roastChart draws the points of the roasts, those of one joined by dashes, with the number of each
// moment near them.
func (s *sheet) roastChart(r image.Rectangle, of application.RoastsPage) {
	const px, beside, drop, down, rule, mark = atlas.AxisPx, 16, 12, 46, 2, 14
	at := func(minutes, celsius float64) point {
		return point{
			float64(r.Min.X) + (minutes-of.Across.From)/(of.Across.To-of.Across.From)*float64(r.Dx()),
			float64(r.Max.Y) - (celsius-of.Up.From)/(of.Up.To-of.Up.From)*float64(r.Dy()),
		}
	}
	for _, m := range of.Up.Marks {
		y := int(at(of.Across.From, m.At)[1])
		s.Fill(image.Rect(r.Min.X, y-rule/2, r.Max.X, y+rule/2), theme.Rule)
		s.Say(m.Label, image.Pt(r.Min.X-beside, y+drop), px, canvas.Sans, theme.Black, canvas.End)
	}
	for _, m := range of.Across.Marks {
		x := int(at(m.At, of.Up.From)[0])
		s.Fill(image.Rect(x-rule/2, r.Min.Y, x+rule/2, r.Max.Y), theme.Rule)
		s.Say(m.Label, image.Pt(x, r.Max.Y+down), px, canvas.Sans, theme.Black, canvas.Middle)
	}
	s.Outline(r, edged, theme.Black)
	for i, l := range of.Lines {
		var line [][2]float64
		for _, v := range l.Points {
			line = append(line, at(v.Minutes, v.Celsius))
		}
		s.Dashed(line, joinWide, joins, theme.Measured[i])
	}
	middle := make([]point, len(of.Moments))
	for i, l := range of.Lines {
		for n, v := range l.Points {
			p := at(v.Minutes, v.Celsius)
			s.roastMark(p, i, mark)
			middle[n][0] += p[0] / float64(len(of.Lines))
			middle[n][1] += p[1] / float64(len(of.Lines))
		}
	}
	// Beside the points of each moment, clear of the lines to the next.
	aside := []image.Point{{70, 14}, {100, 26}, {-70, -36}, {-50, -48}, {0, -50}}
	for i, m := range middle {
		s.Numbered(image.Pt(int(m[0]), int(m[1])).Add(aside[i]), i+1)
	}
}

// roastKeys names the coffees by their marks and the moments by their numbers.
func (s *sheet) roastKeys(coffees, moments image.Rectangle, of application.RoastsPage) {
	const step, down, drop, px, mark, from, to, words, number, name = 64, 40, 13, atlas.KeyPx, 14, 8, 92, 112, 34, 80
	s.Barred(screens.Rect(coffees.Min.X, coffees.Min.Y, coffees.Dx(), atlas.HeadBar), "The four coffees")
	for i, l := range of.Lines {
		x, y := coffees.Min.X, coffees.Min.Y+atlas.HeadBar+down+step*i
		s.Dashed([][2]float64{{float64(x + from), float64(y)}, {float64(x + to), float64(y)}}, joinWide, joins, theme.Measured[i])
		s.roastMark(point{float64(x + (from+to)/2), float64(y)}, i, mark)
		s.Shrunk(l.Name, image.Pt(x+words, y+drop), coffees.Dx()-words, canvas.Sans, canvas.Start, px, atlas.LeastPx)
	}
	s.Barred(screens.Rect(moments.Min.X, moments.Min.Y, moments.Dx(), atlas.HeadBar), "The five moments")
	for i, m := range of.Moments {
		x, y := moments.Min.X, moments.Min.Y+atlas.HeadBar+down+step*i
		s.Numbered(image.Pt(x+number, y), i+1)
		s.Shrunk(m, image.Pt(x+name, y+drop), moments.Dx()-name, canvas.Sans, canvas.Start, px, atlas.LeastPx)
	}
}

// roastTable draws each point as it is printed: a coffee to a line, else to two where the page is
// narrow.
func (s *sheet) roastTable(r image.Rectangle, first, step int, of application.RoastsPage, oneLine bool) {
	const headDown, headUnder, px, lineUp, under, drop = 32, 30, atlas.AxisPx, 12, 14, 12
	s.Barred(screens.Rect(r.Min.X, r.Min.Y, r.Dx(), atlas.HeadBar), "Minutes and seconds, then °C, as printed")
	top := r.Min.Y + atlas.HeadBar
	wide := (r.Dx() - first) / len(of.Moments)
	mid := func(i int) int { return r.Min.X + first + wide*i + wide/2 }
	for i := range of.Moments {
		s.Numbered(image.Pt(mid(i), top+headDown), i+1)
	}
	top += headDown + headUnder
	if !oneLine {
		top += headUnder - lineUp
	}
	for c, l := range of.Lines {
		y := top + step*c
		foot := y + step
		if oneLine {
			s.roastMark(point{float64(r.Min.X + 20), float64(foot - under - lineUp)}, c, 11)
			s.Label(l.Name, image.Pt(r.Min.X+50, foot-under), first-60, px, canvas.SansBold, canvas.Start)
		} else {
			s.roastMark(point{float64(r.Min.X + 22), float64(y + step/2 - drop)}, c, 13)
			s.Label(l.From, image.Pt(r.Min.X+54, y+step/2-drop/2), first-60, atlas.KeyPx, canvas.SansBold, canvas.Start)
			s.Label(l.Sort, image.Pt(r.Min.X+54, foot-under), first-60, px, canvas.Sans, canvas.Start)
		}
		for i, v := range l.Points {
			if oneLine {
				s.Label(v.Time+", "+v.Heat, image.Pt(mid(i), foot-under), wide, px, canvas.Sans, canvas.Middle)
				continue
			}
			s.Label(v.Time, image.Pt(mid(i), y+step/2-drop/2), wide, px, canvas.Sans, canvas.Middle)
			s.Label(v.Heat, image.Pt(mid(i), foot-under), wide, px, canvas.SansBold, canvas.Middle)
		}
		s.Ruled(r.Min.X, r.Max.X, foot)
	}
}
