package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// The caption under a photograph.
const (
	historyCaptionPx, historyCaptionStep = 34, 40
	historyCaptionOver                   = 8
)

// photographTimes is how many times its own size a photograph may be drawn; photographEdge is the line round it.
const photographTimes, photographEdge = 2, 2

// historyPictures draws photographs in r, each whole over its caption, as large as they may be; it answers where
// they end. A portrait stands in a frame, two photographs beside or over one another; more are the small ones.
func (p *Painter) historyPictures(s *sheet, of []application.HistoryPicture, r image.Rectangle, frame image.Point) (end int) {
	const gap, two, across = 16, 2, 3
	switch {
	case len(of) == 0:
		return r.Min.Y
	case of[0].Portrait:
		box := image.Rectangle{Min: r.Min, Max: r.Min.Add(frame)}
		s.Outline(box, portraitEdge, theme.Black)
		p.photographIn(s, of[0].ID, box.Inset(portraitInside), false)
		return s.captioned(of[0].Caption, r, box.Max.Y)
	case len(of) > two:
		var small []atlas.Shown
		for i, cell := range atlas.Grid(r, across, (len(of)+across-1)/across, gap)[:len(of)] {
			box := cell
			box.Max.Y -= s.captionTall(of[i].Caption, cell.Dx())
			small = append(small, atlas.Shown{Key: of[i].ID, Held: true, Box: box})
			end = max(end, s.captioned(of[i].Caption, cell, box.Max.Y))
		}
		s.Photographs(p.photographs, true, false, small...)
		return end
	}
	cells := atlas.Grid(r, 1, len(of), gap)
	if len(of) == two && r.Dx() > r.Dy() {
		cells = p.sideBySide(s, of, r, gap)
	}
	for i, cell := range cells {
		box := cell
		box.Max.Y -= s.captionTall(of[i].Caption, cell.Dx())
		box = p.photographIn(s, of[i].ID, box, true)
		s.Outline(box, photographEdge, theme.Black)
		end = max(end, s.captioned(of[i].Caption, cell, box.Max.Y))
	}
	return end
}

// portraitEdge is the frame round a portrait, portraitInside from its outside to the portrait.
const portraitEdge, portraitInside = 4, 12

// photographIn draws a photograph whole, as large as r lets it be: in its left upper corner where corner says so,
// else in its middle. It answers what it covers.
func (p *Painter) photographIn(s *sheet, id string, r image.Rectangle, corner bool) image.Rectangle {
	img, _ := p.photographs.Whole(id, r.Size(), photographTimes)
	if img == nil {
		s.Word(atlas.NoPicture, r)
		return r
	}
	if corner {
		r.Max = r.Min.Add(img.Bounds().Size())
	}
	s.Middled(img, r)
	return r
}

// sideBySide are the places of two photographs beside one another in r, one as high as the other over their
// captions, whatever the shape of each.
func (p *Painter) sideBySide(s *sheet, of []application.HistoryPicture, r image.Rectangle, gap int) []image.Rectangle {
	const less = 4
	shapes, all := make([]float64, len(of)), 0.0
	for i, one := range of {
		shapes[i] = 1
		if _, own := p.photographs.Whole(one.ID, r.Size(), photographTimes); own.Y > 0 {
			shapes[i] = float64(own.X) / float64(own.Y)
		}
		all += shapes[i]
	}
	cells := make([]image.Rectangle, len(of))
	for high := min(r.Dy(), int(float64(r.Dx()-gap)/all)); ; high -= less {
		x, fits := r.Min.X, true
		for i, one := range of {
			wide := int(float64(high) * shapes[i])
			tall := high + s.captionTall(one.Caption, wide)
			cells[i] = image.Rect(x, r.Min.Y, x+wide, r.Min.Y+tall)
			x, fits = x+wide+gap, fits && tall <= r.Dy()
		}
		if fits || high <= less {
			return cells
		}
	}
}

// captionTall is how much a caption takes under a photograph so wide; nothing where there is none.
func (s *sheet) captionTall(words string, wide int) int {
	if words == "" {
		return 0
	}
	return historyCaptionOver + len(s.Broken(words, wide, historyCaptionPx, canvas.Sans))*historyCaptionStep
}

// captioned writes a caption under a photograph that ends at y, as wide as r; it answers where that ends.
func (s *sheet) captioned(words string, r image.Rectangle, y int) int {
	if words == "" {
		return y
	}
	for _, l := range s.Broken(words, r.Dx(), historyCaptionPx, canvas.Sans) {
		s.Label(l, image.Pt(r.Min.X, y+historyCaptionOver+historyCaptionPx), r.Dx(), historyCaptionPx, canvas.Sans, canvas.Start)
		y += historyCaptionStep
	}
	return y + historyCaptionOver
}
