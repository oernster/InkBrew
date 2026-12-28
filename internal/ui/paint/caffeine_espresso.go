package paint

import (
	"image"

	charted "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// Espresso draws one as it ran: what chooses it, its caffeine and its solids part by part, the same in
// figures and what the paper worked out for a cup (FR-060).
func (p *Painter) Espresso(h charted.Head, of application.EspressoPage) atlas.Drawn {
	const words, wordsDown = atlas.AxisPx, 46
	s, at := p.head(h), p.g.Caffeine.Espresso
	for i, d := range of.Dials {
		s.Stepper(at.Dials[i], d, atlas.Asks{Act: TurnDial, At: 2 * i}, atlas.Asks{Act: TurnDial, At: 2*i + 1})
	}
	s.partsChart(at.Charts[0], of.Caffeine, true)
	s.partsChart(at.Charts[1], of.Solids, false)
	y := s.partsTable(of.Parts, atlas.Column{X: at.Table.X, Room: at.Table.Room, TitleY: at.TableY})
	if s.g.Wide() {
		y = at.TableY
	}
	y = s.cups(of.Cups, atlas.Column{X: at.Beside.X, Room: at.Beside.Room, TitleY: y})
	s.wordsIn(paragraphs([]string{of.Words}), atlas.Column{X: at.Beside.X, Room: at.Beside.Room, TitleY: y + wordsDown}, words)
	s.Pressed(s.g.Along(3), atlas.Button{Label: "Its study", Act: SeeTheEspressos}, atlas.Button{Label: "All studies", Act: SeeStudies}, atlas.Button{Label: "Reset", Act: ResetEspresso})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// partsChart draws the parts of a run on their scales, discs or squares joined by a line of dashes.
func (s *sheet) partsChart(r image.Rectangle, of charted.Chart, round bool) {
	const (
		aside, up       = 100, 26
		line            = 4
		disc, half      = 16, 14
		edge            = 4
		under, over     = 92, 34
		notePx, across  = 32, "grams that have run through, to the middle of each part"
		against, inside = "against the grams that have run through", 8
	)
	s.Label(of.Title, image.Pt(r.Min.X-aside, r.Min.Y-up), r.Dx()+aside, atlas.KeyPx, canvas.SansBold, canvas.Start)
	on := atlas.Scales{Box: r, Across: of.Across, Up: of.Up}
	s.Scaled(on)
	points := on.Along(of.Curve...)
	s.Dashed(points, line, atlas.Dashes{On: 14, Off: 10}, theme.Black)
	for _, p := range points {
		if round {
			s.Disc(p[0], p[1], disc+edge/2, theme.Black)
			s.Disc(p[0], p[1], disc-edge/2, theme.PartCaffeine)
		} else {
			s.filledBox(screens.Rect(int(p[0])-half, int(p[1])-half, half+half, half+half), plainFill(theme.PartSolids), edge)
		}
	}
	if s.g.Wide() {
		s.Label(across, image.Pt(r.Max.X, r.Max.Y+under), r.Dx(), notePx, canvas.Sans, canvas.End)
		return
	}
	s.Label(against, image.Pt(r.Max.X, r.Min.Y-over+inside), r.Dx(), notePx, canvas.Sans, canvas.End)
}

// partsTable draws the parts in figures, one under another where the page is wide and side by side where it is
// not; it answers where that ends.
func (s *sheet) partsTable(of []application.PartRow, c atlas.Column) int {
	const (
		title               = "The parts of this run that were measured"
		headPx, px          = 32, atlas.AxisPx
		headTall, row, base = 46, 42, 34
		headDown            = 38
		first, tall, below  = 300, 54, 40
		inside, tallPx      = 14, atlas.AsidePx
		toCups              = 18
	)
	s.Barred(screens.Rect(c.X, c.TitleY, c.Room, atlas.HeadBar), title)
	y := c.TitleY + atlas.HeadBar
	style := func(i int) canvas.Style {
		if i == 0 {
			return canvas.Sans
		}
		return canvas.SansBold
	}
	if s.g.Wide() {
		ends := []int{150, 480, 760, 1060}
		for i, n := range []string{"Part", "Run through", "Caffeine", "Solids"} {
			s.Label(n, image.Pt(c.X+ends[i], y+headDown), c.Room, headPx, canvas.Sans, canvas.End)
		}
		y += headTall
		for _, p := range of {
			for i, v := range []string{p.Part, p.Through + " g", p.Caffeine, p.Solids} {
				s.Label(v, image.Pt(c.X+ends[i], y+base), c.Room, px, style(i), canvas.End)
			}
			y += row
			s.Ruled(c.X, c.X+c.Room, y)
		}
		return y
	}
	each := (c.Room - first) / len(of)
	for i, n := range []string{"Part", "Run through, g", "Caffeine, mg/g", "Solids, g/g"} {
		s.Label(n, image.Pt(c.X+inside/2, y+below), first-inside, px, canvas.Sans, canvas.Start)
		for k, p := range of {
			v := []string{p.Part, p.Through, p.Caffeine, p.Solids}[i]
			s.Label(v, image.Pt(c.X+first+each*(k+1)-inside, y+below), each-inside, tallPx, style(i), canvas.End)
		}
		y += tall
		s.Ruled(c.X, c.X+c.Room, y)
	}
	return y + toCups
}

// cups draws what the paper worked out for cups of the setting side by side; it answers where they end.
func (s *sheet) cups(of []application.Cup, c atlas.Column) int {
	const (
		title                       = "Caffeine, worked out by the authors"
		edge                        = 3
		wide, tall                  = 96, 62
		ofPx, inside                = 32, 16
		ofDown, valueDown           = 38, 82
		besideDown, besideValueDown = 44, 45
	)
	s.Barred(screens.Rect(c.X, c.TitleY, c.Room, atlas.HeadBar), title)
	y, high := c.TitleY+atlas.HeadBar, wide
	if !s.g.Wide() {
		high = tall
	}
	for i, r := range atlas.Grid(screens.Rect(c.X, y, c.Room, high), len(of), 1, -edge) {
		s.Panel(r, 0, edge, theme.White, theme.Black)
		if s.g.Wide() {
			mid := (r.Min.X + r.Max.X) / 2
			s.Label(of[i].Of, image.Pt(mid, r.Min.Y+ofDown), r.Dx()-inside, ofPx, canvas.Sans, canvas.Middle)
			s.Label(of[i].Value, image.Pt(mid, r.Min.Y+valueDown), r.Dx()-inside, atlas.SmallPx, canvas.SansBold, canvas.Middle)
			continue
		}
		s.Label(of[i].Of, image.Pt(r.Min.X+inside, r.Min.Y+besideDown), r.Dx(), ofPx, canvas.Sans, canvas.Start)
		s.Label(of[i].Value, image.Pt(r.Max.X-inside, r.Min.Y+besideValueDown), r.Dx()-s.WidthOf(of[i].Of, ofPx, canvas.Sans), atlas.KeyPx, canvas.SansBold, canvas.End)
	}
	return y + high
}
