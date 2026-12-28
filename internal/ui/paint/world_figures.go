package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// kindOf is the colour of each kind of figure.
func kindOf(k application.Kind) color.RGBA {
	switch k {
	case application.Planted:
		return theme.Planted
	case application.Yielded:
		return theme.Yielded
	case application.Exported:
		return theme.Exported
	}
	return theme.Harvested
}

// notOfficial is the ground of a bar whose figure is not official.
var notOfficial = atlas.Patterned(theme.White, slanting, ground)

// bars draws a bar for each year that has a figure: plain where that is official, hatched where it is
// not. A year with none stays empty. It answers where a value of a year stands.
func (s *sheet) bars(r image.Rectangle, of application.Bars, hue color.RGBA) func(year int, value float64) [2]float64 {
	const (
		labels, foot, head = 170, 44, 14
		px, drop, beside   = atlas.LeastPx, 11, 14
		rule, line, tick   = 2, 4, 10
		wordsDown          = 42
		apart, edge        = 3, 1.5
	)
	left, base := float64(r.Min.X+labels), float64(r.Max.Y-foot)
	tall, each := base-float64(r.Min.Y+head), float64(r.Dx()-labels)/(of.Across.To-of.Across.From+1)
	at := func(year int, value float64) [2]float64 {
		return [2]float64{left + each*(float64(year)-of.Across.From+.5), base - tall*value/of.Up.To}
	}
	for i, m := range of.Up.Marks {
		y, col, wide := at(0, m.At)[1], color.Color(theme.Rule), rule
		if i == 0 {
			col, wide = theme.Black, line
		}
		s.Fill(screens.Rect(int(left), int(y)-wide/2, int(float64(r.Max.X)-left), wide), col)
		s.Label(m.Label, image.Pt(int(left)-beside, int(y)+drop), labels-beside, px, canvas.Sans, canvas.End)
	}
	for _, b := range of.Years {
		top := at(b.Year, b.Value)
		box := image.Rect(int(top[0]-each/2+apart/2), int(top[1]+.5), int(top[0]+each/2-apart/2+.5), int(base))
		if box.Dy() < 1 {
			continue
		}
		s.yearBar(box, hue, b.Official, edge)
	}
	last := len(of.Across.Marks) - 1
	for i, m := range of.Across.Marks {
		x, a := at(int(m.At), 0)[0], canvas.Middle
		if i == last {
			a = canvas.End
		}
		s.Line(x, base, x, base+tick, line, theme.Black)
		s.Say(m.Label, image.Pt(int(x), int(base)+wordsDown), px, canvas.Sans, theme.Black, a)
	}
	return at
}

// yearBar fills one with its colour, else with the hatching of a figure that is not official.
func (s *sheet) yearBar(box image.Rectangle, hue color.RGBA, official bool, edge float64) {
	s.Panel(box, 0, edge, hue, theme.Black)
	if !official {
		s.Paint(box.Inset(1), func(x, y float64) (color.RGBA, bool) { return notOfficial(x, y), true })
	}
}

// What the bars of a chart mean.
const (
	everyYear = "official in every year"
	noBar     = "no bar: not known"
)

// legend is one of the things a chart's key names; one with no bar beside it is words alone.
type legend struct {
	words    string
	hue      *color.RGBA
	official bool
}

// legends draws them in a line no longer than room, as large as they may be; it answers where they
// end.
func (s *sheet) legends(at image.Point, room int, of ...legend) int {
	const wide, tall, up, edge, toWords, close, px = 40, 36, 30, 3, 54, 24, atlas.AxisPx
	apart := 40
	asks := func(px int) (all int) {
		for _, l := range of {
			if all += s.WidthOf(l.words, px, canvas.Sans) + apart; l.hue != nil {
				all += toWords
			}
		}
		return all - apart
	}
	size := px
	for size > atlas.LeastPx && asks(size) > room {
		size--
	}
	if asks(size) > room {
		apart = close
	}
	if asks(size) > room {
		s.Cut = append(s.Cut, "the key of a chart")
	}
	for _, l := range of {
		if l.hue != nil {
			s.yearBar(screens.Rect(at.X, at.Y-up, wide, tall), *l.hue, l.official, edge)
			at.X += toWords
		}
		at.X = s.Say(l.words, at, size, canvas.Sans, theme.Black, canvas.Start) + apart
	}
	return at.X
}

// barKey says of a chart only what is on it.
func (s *sheet) barKey(at image.Point, room int, of application.Bars) {
	hue := kindOf(of.Kind)
	every := int(of.Across.To-of.Across.From)+1 == len(of.Years)
	if every && of.Every {
		s.legends(at, room, legend{everyYear, &hue, true})
		return
	}
	var some []legend
	plain, hatched := false, false
	for _, b := range of.Years {
		plain, hatched = plain || b.Official, hatched || !b.Official
	}
	if plain {
		some = append(some, legend{"official", &hue, true})
	}
	if hatched {
		some = append(some, legend{"not official", &hue, false})
	}
	if !every {
		some = append(some, legend{words: noBar})
	}
	s.legends(at, room, some...)
}

// Figures draws the charts of all that is known of a country by year.
func (p *Painter) Figures(h worded.Head, of application.FiguresPage, article bool, says string) atlas.Drawn {
	const (
		titlePx, lastPx, underPx  = 42, 36, 32
		titleDown, underDown, top = 40, 82, 98
		foot, clear               = 24, 30
		emptyDown                 = 150
	)
	s, g := p.head(h), p.g.World.Figures
	for i, b := range of.Panels {
		r := g.Panels[i]
		end := s.Label(b.Title, image.Pt(r.Min.X, r.Min.Y+titleDown), r.Dx(), titlePx, canvas.SansBold, canvas.Start)
		last, newest := b.Last, b.Newest
		if newest == "" && s.WidthOf(last, atlas.LeastPx, canvas.Sans) > r.Max.X-end-clear {
			last, newest = "", last // the line under it has more room
		}
		s.Shrunk(last, image.Pt(r.Max.X, r.Min.Y+titleDown), r.Max.X-end-clear, canvas.Sans, canvas.End, lastPx, atlas.LeastPx)
		if len(b.Years) == 0 {
			s.Label("FAO gives no figure for any year.", image.Pt(r.Min.X, r.Min.Y+emptyDown), r.Dx(), lastPx, canvas.Sans, canvas.Start)
			continue
		}
		s.Label(b.Unit, image.Pt(r.Min.X, r.Min.Y+underDown), r.Dx(), underPx, canvas.Sans, canvas.Start)
		s.Label(newest, image.Pt(r.Max.X, r.Min.Y+underDown), r.Dx(), underPx, canvas.Sans, canvas.End)
		s.bars(image.Rect(r.Min.X, r.Min.Y+top, r.Max.X, r.Max.Y-foot), b, kindOf(b.Kind))
	}
	x, w := p.g.Across()
	plain := theme.White
	s.legends(image.Pt(x, g.Key), w, legend{"a plain bar: official", &plain, true}, legend{"a hatched bar: not official", &plain, false}, legend{words: noBar})
	s.Footed([]atlas.Button{{Label: "Its map", Act: SeeMap}}, article, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}
