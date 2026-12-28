package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// Front draws the front page: the coffee of the day (FR-019), a tile for each subject with a drawing of
// its own (FR-001) and the line that says what the green of the map is.
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, leastName, underPx, leastUnder, nameAside, underAside, footAside = 4, 50, 44, 36, 30, 20, 36, 80
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	p.day(s, of.Day)
	for i, subject := range application.Subjects {
		t := s.g.Front.Tiles[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		p.tile(s, subject, t.Art, of)
		mid := t.Box.Min.X + t.Box.Dx()/2
		s.Shrunk(subject.String(), image.Pt(mid, t.NameY), t.Box.Dx()-nameAside, canvas.SansBold, canvas.Middle, namePx, leastName)
		s.Shrunk(of.Under[i], image.Pt(mid, t.UnderY), t.Box.Dx()-underAside, canvas.Sans, canvas.Middle, underPx, leastUnder)
		s.Spot(t.Box, atlas.Open, i)
	}
	s.Label(of.Foot, s.g.Front.Foot, s.g.Width-footAside, atlas.LeastPx, canvas.Sans, canvas.Middle)
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}
