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

// The line of the exports: its width and that of the white under it, then a dash and the white after it
// as they are seen.
const soldWide, soldClear, soldDash, soldGap = 7, 12, 18, 7

// sold are its dashes. Their round ends reach half the width of the line into the white on each side.
var sold = screens.Dashes{On: soldDash - soldWide, Off: soldGap + soldWide}

// Fit draws a large harvest beside hardly any exports, with no word on why (FR-026).
func (p *Painter) Fit(h worded.Head, of application.FitPage) atlas.Drawn {
	const saysPx, leastPx, titleUp, titlePx, keyPx = 42, 34, 26, 40, atlas.AxisPx
	s, g := p.head(h), p.g.World.Fit
	s.fitFigure(g.Figures[0], "Harvest, "+of.Year, of.Harvest)
	s.fitFigure(g.Figures[1], "Exports of green coffee, "+of.Year, of.Exports)
	if of.Says != "" {
		s.Shrunk(of.Says, image.Pt(g.Says.X, g.Says.TitleY), g.Says.Room, canvas.Sans, canvas.Start, saysPx, leastPx)
	}
	s.Label("Harvest and exports through time, tonnes", image.Pt(g.Chart.Min.X, g.Chart.Min.Y-titleUp), g.Chart.Dx(), titlePx, canvas.SansBold, canvas.Start)
	s.soldLine(of, s.bars(g.Chart, of.Crop, theme.Harvested))

	hue := theme.Harvested
	at := image.Pt(g.Chart.Min.X, g.Key[0])
	x := s.legends(at, g.Chart.Dx(), legend{"official", &hue, true}, legend{"not official", &hue, false}, legend{words: noBar})
	words := "exports"
	if len(g.Key) > 1 {
		x, at.Y = g.Chart.Min.X, g.Key[1]
		words = "dashed line and dots: exports, broken where not known"
	}
	const long, up, toWords = 84, 12, 100
	s.Dashed([][2]float64{{float64(x), float64(at.Y - up)}, {float64(x + long), float64(at.Y - up)}}, soldWide, sold, theme.Sold)
	s.Label(words, image.Pt(x+toWords, at.Y), g.Chart.Max.X-x-toWords, keyPx, canvas.Sans, canvas.Start)

	s.fitTable(g.Table, of.Rows[:min(len(of.Rows), g.Rows)], g.Rows)
	s.Footed([]atlas.Button{{Label: "Its map", Act: SeeMap}, {Label: "Area and yield", Act: SeeAllFigures}}, false, "")
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// fitFigure draws one of the two large.
func (s *sheet) fitFigure(r image.Rectangle, title string, of application.Cell) {
	const titleDown, valueDown, flagDown, inside = 56, 134, 184, 20
	const titlePx, valuePx, flagPx = atlas.KeyPx, 68, 36
	s.Card(r)
	mid, room := (r.Min.X+r.Max.X)/2, r.Dx()-inside
	s.Shrunk(title, image.Pt(mid, r.Min.Y+titleDown), room, canvas.Sans, canvas.Middle, titlePx, atlas.LeastPx)
	s.Label(of.Value, image.Pt(mid, r.Min.Y+valueDown), room, valuePx, canvas.SansBold, canvas.Middle)
	flag := of.Flag
	if flag == "" && of.Value != application.NotKnown {
		flag = "official"
	}
	s.Label(flag, image.Pt(mid, r.Min.Y+flagDown), room, flagPx, canvas.SerifItalic, canvas.Middle)
}

// soldLine draws the exports over the bars: broken where they are not known, with dots where a piece
// is too short to read as a line.
func (s *sheet) soldLine(of application.FitPage, at func(year int, value float64) [2]float64) {
	const short, dot, edge = 3, 8, 2
	var run [][2]float64
	draw := func() {
		if len(run) > 1 {
			s.Polyline(run, soldClear, func(int) color.Color { return theme.White })
			s.Dashed(run, soldWide, sold, theme.Sold)
		}
		if len(run) < short {
			for _, v := range run {
				s.Disc(v[0], v[1], dot+edge, theme.Black)
				s.Disc(v[0], v[1], dot, theme.Sold)
			}
		}
		run = nil
	}
	before := 0
	for _, b := range of.Out.Years {
		if b.Year != before+1 {
			draw()
		}
		run, before = append(run, at(b.Year, min(b.Value, of.Crop.Up.To))), b.Year
	}
	draw()
}

// fitTable draws the years with both figures; rows is how many lines there is room for.
func (s *sheet) fitTable(r image.Rectangle, of []application.FitRow, rows int) {
	const headDown, lineDown, line, headPx, px, flagPx = 38, 54, 4, atlas.KeyPx, 40, atlas.LeastPx
	const share, whole = 58, 100 // where the harvest ends
	const drop, up, flagDown, least = 14, 18, 30, 80
	harvest := r.Min.X + r.Dx()*share/whole
	s.Label("Year", image.Pt(r.Min.X, r.Min.Y+headDown), r.Dx(), headPx, canvas.SansBold, canvas.Start)
	s.Label("Harvest, t", image.Pt(harvest, r.Min.Y+headDown), r.Dx(), headPx, canvas.SansBold, canvas.End)
	s.Label("Exports, t", image.Pt(r.Max.X, r.Min.Y+headDown), r.Dx(), headPx, canvas.SansBold, canvas.End)
	top := r.Min.Y + lineDown
	s.Fill(screens.Rect(r.Min.X, top-line/2, r.Dx(), line), theme.Black)
	tall := (r.Max.Y - top) / rows
	for i, row := range of {
		mid := top + tall*i + tall/2
		s.Say(row.Year, image.Pt(r.Min.X, mid+drop), px, canvas.Sans, theme.Black, canvas.Start)
		for end, c := range map[int]application.Cell{harvest: row.Harvest, r.Max.X: row.Exports} {
			switch {
			case c.Flag == "":
				s.Say(c.Value, image.Pt(end, mid+drop), px, canvas.Sans, theme.Black, canvas.End)
			case tall >= least:
				s.Say(c.Value, image.Pt(end, mid+drop-up), px, canvas.Sans, theme.Black, canvas.End)
				s.Say(c.Flag, image.Pt(end, mid+flagDown), flagPx, canvas.SerifItalic, theme.Black, canvas.End)
			default:
				before := s.WidthOf(c.Value, px, canvas.Sans) + drop
				s.Say(c.Value, image.Pt(end, mid+drop), px, canvas.Sans, theme.Black, canvas.End)
				s.Label(c.Flag, image.Pt(end-before, mid+drop), r.Dx()*(whole-share)/whole-before, flagPx, canvas.SerifItalic, canvas.End)
			}
		}
		s.Ruled(r.Min.X, r.Max.X, top+tall*(i+1))
	}
}
