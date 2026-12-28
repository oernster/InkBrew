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

// Value draws one value with all that its source gives and where it stands in its study (FR-058).
func (p *Painter) Value(h charted.Head, of application.ValuePage) atlas.Drawn {
	const (
		edge                          = 5
		whatDown, valueDown           = 56, 156
		spreadDown, wide, tall        = 216, 66, 56 // the line under it is so much lower in each layout
		largest, least, inside        = 92, 60, 30
		what, whatPx, spreadPx        = "Caffeine", atlas.SmallPx, atlas.KeyPx
		stripTall, toStrip, wordsDown = 328, 46, 54
		toFacts, factPx               = 48, atlas.SmallPx
	)
	s, at := p.head(h), p.g.Caffeine.Value
	sortDown := spreadDown + wide
	if !p.g.Wide() {
		sortDown = spreadDown + tall
	}
	r := at.Box
	mid, room := (r.Min.X+r.Max.X)/2, r.Dx()-inside-inside
	s.Panel(r, 0, edge, theme.TheValue, theme.Black)
	s.Label(what, image.Pt(mid, r.Min.Y+whatDown), room, whatPx, canvas.Sans, canvas.Middle)
	s.Shrunk(of.Value, image.Pt(mid, r.Min.Y+valueDown), room, canvas.SansBold, canvas.Middle, largest, least)
	s.Shrunk(of.Spread, image.Pt(mid, r.Min.Y+spreadDown), room, canvas.Sans, canvas.Middle, spreadPx, atlas.LeastPx)
	s.Shrunk(of.Sort, image.Pt(mid, r.Min.Y+sortDown), room, canvas.SansBold, canvas.Middle, spreadPx, atlas.LeastPx)
	s.Barred(screens.Rect(at.Facts.X, at.Facts.TitleY, at.Facts.Room, atlas.HeadBar), "All that its source gives")
	y := at.Facts.TitleY + atlas.HeadBar + toFacts
	strip := func(y int) { s.strip(of.Beside, atlas.Column{X: at.Strip.X, Room: at.Strip.Room, TitleY: y}) }
	facts := atlas.Column{X: at.Facts.X, Room: at.Facts.Room, TitleY: y}
	if at.Strip.TitleY == 0 {
		s.factsAndWords(of.Facts, of.Words, facts, at.Step, atlas.KeyPx, atlas.AsidePx, toStrip+stripTall+wordsDown-underLast, func(y int) { strip(y + toStrip) })
	} else {
		strip(at.Strip.TitleY)
		rows, words := s.toWords(of.Facts, of.Words, at.Facts.Room)
		under := atlas.Column{X: at.Words.X, Room: at.Words.Room, TitleY: at.Strip.TitleY + stripTall + wordsDown}
		n := len(words)
		for n > 1 && under.TitleY+s.tallOf(paragraphs(words[:n]), under.Room) > s.g.End() {
			n-- // the rest stands under what the source gives
		}
		s.wordsIn(paragraphs(words[:n]), under, atlas.SmallPx)
		if n < len(words) {
			s.factsAndWords(rows, words[n:], facts, at.Step, factPx, atlas.AsidePx, 0, nil)
		} else {
			s.Rows(rows, facts, y, at.Step, s.g.End(), factPx)
		}
	}
	own := []atlas.Button{{Label: "Its study", Act: SeeItsStudy}}
	if of.ToLaboratory {
		own = append([]atlas.Button{{Label: "Put it in the Laboratory", Act: PutInLaboratory}}, own...)
	}
	s.ends(of.Before, of.After, own...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// strip draws the values of a study on one scale, that of the page under a sign with its figure: discs for
// what was brewed hot and squares for what was brewed cold.
func (s *sheet) strip(of application.Strip, c atlas.Column) {
	const (
		aside, narrower         = 150, 200
		first, apart, toAxis    = 150, 76, 42
		gridOver, gridUnder     = 38, 14
		grid, line, axis        = 2, 3, 5
		round, half, edge       = 19, 16, 4
		tipUp, wing, high, over = 26, 20, 34, 72
		labelDown, nameDown     = 52, 13
		namePx                  = atlas.KeyPx
		letters                 = 2 // rows whose names the drawing has room for
	)
	s.Shrunk(of.Title, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
	y := func(row int) int { return c.TitleY + first + row*apart }
	foot := y(letters-1) + toAxis
	if len(of.Rows) == 0 {
		y = func(int) int { return c.TitleY + first + apart/2 }
	}
	on := atlas.Scales{Box: screens.Rect(c.X+aside, c.TitleY+first-gridOver, c.Room-narrower, foot-c.TitleY-first+gridOver), Across: of.Scale, Up: charted.Scale{To: 1}}
	x := func(v float64) float64 { return on.To([2]float64{v})[0] }
	for _, m := range of.Scale.Marks {
		at := int(x(m.At))
		s.Fill(image.Rect(at-grid/2, on.Box.Min.Y, at+grid/2, foot+gridUnder), theme.Rule)
		s.Say(m.Label, image.Pt(at, foot+labelDown), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	s.Line(float64(on.Box.Min.X), float64(foot), float64(on.Box.Max.X), float64(foot), axis, theme.Black)
	for i := range max(1, len(of.Rows)) {
		s.Line(float64(on.Box.Min.X), float64(y(i)), float64(on.Box.Max.X), float64(y(i)), line, theme.Black)
		if len(of.Rows) > 0 {
			s.Shrunk(of.Rows[i], image.Pt(c.X, y(i)+nameDown), aside-round, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
		}
	}
	draw := func(i int) {
		m := of.Marks[i]
		at, mid := x(m.At), y(m.Row)
		if m.Fill == application.ColdBar || m.Fill == application.LongerBar {
			s.filledBox(screens.Rect(int(at)-half, mid-half, half+half, half+half), plainFill(theme.BrewedCold), edge)
			return
		}
		col := theme.Barred
		if i == of.Own {
			col = theme.TheMark
		}
		s.Disc(at, float64(mid), round+edge/2, theme.Black)
		s.Disc(at, float64(mid), round-edge/2, col)
	}
	for i := range of.Marks {
		if i != of.Own {
			draw(i)
		}
	}
	draw(of.Own)
	own := of.Marks[of.Own]
	at, mid := x(own.At), float64(y(own.Row))
	s.Polygon([][2]float64{{at, mid - tipUp}, {at - wing, mid - tipUp - high}, {at + wing, mid - tipUp - high}}, theme.Black)
	s.Label(own.Value, image.Pt(int(at), int(mid)-over), c.Room, atlas.AsidePx, canvas.SansBold, canvas.Middle)
}
