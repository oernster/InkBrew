package paint

import (
	"image"
	"math"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// dashWide is how wide the dashed lines of the chart are.
const dashWide = 9

// grindDashes are how the lines of the grinds are told apart without their colours, the finest first: whole
// with a black edge, dots, long dashes.
var grindDashes = [3]screens.Dashes{{}, capped(8, 11, dashWide), capped(30, 13, dashWide)}

// sizeMarks are the sizes marked along the chart, shareMarks the shares up its side.
var (
	sizeMarks = []struct {
		size float64
		name string
	}{{5, "5"}, {10, "10"}, {20, "20"}, {50, "50"}, {100, "100"}, {200, "200"}, {500, "500"}, {1000, "1,000"}, {2000, "2,000"}}
	shareMarks = []struct {
		share float64
		name  string
	}{{0, "0"}, {.2, "0.2"}, {.4, "0.4"}, {.6, "0.6"}, {.8, "0.8"}}
)

// Grinds draws what was measured of the grounds: three grinds by the size of their grains, then five through a
// cone (FR-041).
func (p *Painter) Grinds(h worded.Head, of application.GrindsPage) atlas.Drawn {
	const (
		notes, notesPx, notesStep = 3, 36, 44
		aside                     = 34
		up                        = 14
	)
	s := p.head(h)
	x, w := s.g.Across()
	at := s.g.Grinding.Grinds
	s.Label(of.Title, image.Pt(x, at.TitleY), w, atlas.SmallPx, canvas.SansBold, canvas.Start)
	s.grindChart(of)
	y := s.Para(of.Aside, image.Pt(x, at.AsideY), w, notes, aside, notesStep) - up
	s.Barred(image.Rect(x, y, x+w, y+atlas.HeadBar), of.Through)
	y = s.coneTable(of, y+atlas.HeadBar)
	s.Para(of.Notes, image.Pt(x, y+at.NotesDown), w, notes, notesPx, notesStep)
	s.Pressed(s.g.Along(3), atlas.Button{Label: howBurrsWork, Act: SeeBurrsAtWork}, atlas.Button{Label: "Conical dripper", Act: SeeTheCone}, atlas.Button{Label: at.Extract, Act: SeeExtraction})
	return s.Finish(h)
}

// grindPoint is where a share of the grains of a size stands on the scales.
func grindPoint(size, share float64) [2]float64 { return [2]float64{math.Log10(size), share} }

// grindScales are the scales of the chart: sizes go up tenfold at even steps.
func grindScales(chart image.Rectangle) atlas.Scales {
	const smallest, largest, most = 4, 3000, .9
	s := atlas.Scales{Box: chart, Across: worded.Scale{From: math.Log10(smallest), To: math.Log10(largest)}, Up: worded.Scale{To: most}}
	for _, m := range sizeMarks {
		s.Across.Marks = append(s.Across.Marks, worded.Mark{At: math.Log10(m.size), Label: m.name})
	}
	for _, m := range shareMarks {
		s.Up.Marks = append(s.Up.Marks, worded.Mark{At: m.share, Label: m.name})
	}
	return s
}

// grindChart draws the lines over their scales, sizes in steps of ten times, with their key.
func (s *sheet) grindChart(of application.GrindsPage) {
	const (
		core, casing          = 7, 11
		sample, up            = 96, 12
		toName, apart, namePx = 12, 44, atlas.KeyPx
	)
	at := s.g.Grinding.Grinds
	scales := grindScales(at.Chart)
	s.Scaled(scales)
	draw := func(i int, line [][2]float64) {
		if grindDashes[i].On > 0 {
			s.Dashed(line, dashWide, grindDashes[i], theme.Grinds[i])
			return
		}
		screens.Strokes(s.Canvas, theme.Black, casing, line)
		screens.Strokes(s.Canvas, theme.Grinds[i], core, line)
	}
	x := at.Chart.Min.X
	for i, g := range of.Grinds {
		var line [][2]float64
		for j, size := range g.Sizes {
			line = append(line, scales.To(grindPoint(size, g.Shares[j])))
		}
		draw(i, line)
		y := float64(at.KeyY - up)
		draw(i, [][2]float64{{float64(x), y}, {float64(x + sample), y}})
		x = s.Say(strings.ToLower(g.Name), image.Pt(x+sample+toName, at.KeyY), namePx, canvas.SansBold, theme.Black, canvas.Start) + apart
	}
	s.Label(of.Across, image.Pt(at.Chart.Max.X, at.KeyY), at.Chart.Max.X-x+apart, atlas.AxisPx, canvas.Sans, canvas.End)
}

// coneTable draws the five grinds under the heading that ends at y; it answers where they end.
func (s *sheet) coneTable(of application.GrindsPage, y int) int {
	const (
		headDown, headPx, ruled, thick = 44, 36, 60, 3
		baseline, whole                = 78, 100 // where a row's words stand in it
		air                            = 10
	)
	x, w := s.g.Across()
	at := s.g.Grinding.Grinds
	cell := func(i, y, px int, words string, st canvas.Style) {
		end := x + w
		if i+1 < len(at.Columns) {
			end = at.Columns[i+1] - air
		}
		s.Label(words, image.Pt(at.Columns[i], y), end-at.Columns[i], px, st, canvas.Start)
	}
	for i, name := range of.Heads {
		cell(i, y+headDown, headPx, name, canvas.SansBold)
	}
	y += ruled
	s.Fill(image.Rect(x, y, x+w, y+thick), theme.Black)
	for _, row := range of.Cone {
		for i, value := range row {
			st := canvas.Sans
			if i == 0 {
				st = canvas.SansBold
			}
			cell(i, y+at.Row*baseline/whole, atlas.KeyPx, value+of.Units[i], st)
		}
		y += at.Row
		s.Ruled(x, x+w, y)
	}
	return y
}
