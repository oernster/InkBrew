package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
)

// Studies draws a page of the list of the studies (FR-056): the one with the study last looked at where
// page is less than nought.
func (p *Painter) Studies(h worded.Head, of application.StudiesPage, page int) atlas.Drawn {
	const (
		px, namePx, whatPx, perPx = atlas.AxisPx, atlas.SmallPx, atlas.AsidePx, atlas.KeyPx
		countIn, countPx          = 50, atlas.LongPx
		over, under, sortUnder    = 6, 38, 36
		apart, beside, down       = 30, 150, 14
		footUp                    = 8
	)
	s, at := p.head(h), p.g.Caffeine.Studies
	bean := 0
	if of.Bean {
		bean = 1
	}
	for i, t := range of.Tabs {
		s.Choice(at.Tabs[i], t, i == bean, SeeTab, i)
	}
	x, w := s.g.Across()
	right := x + w
	head := func(words string, x int, a canvas.Anchor) {
		s.Label(words, image.Pt(x, at.HeadsY), w, px, canvas.SansBold, a)
	}
	head("Study and what it measured", x, canvas.Start)
	head("Caffeine", at.OfX, canvas.Start)
	head("Values", right-countIn, canvas.End)
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, of.First)
	for i, r := range of.Rows[turn.From:turn.To] {
		box := at.Rows[i]
		mid, room := (box.Min.Y+box.Max.Y)/2, at.OfX-x-apart
		s.Ruled(x, right, box.Min.Y)
		s.Ruled(x, right, box.Max.Y)
		s.Shrunk(r.Name, image.Pt(x, mid-over), room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
		s.Shrunk(r.What, image.Pt(x, mid+under), room, canvas.Sans, canvas.Start, whatPx, atlas.LeastPx)
		s.Shrunk(r.Per, image.Pt(at.OfX, mid-over), right-at.OfX-beside, canvas.Sans, canvas.Start, perPx, atlas.LeastPx)
		s.Label(r.Sort, image.Pt(at.OfX, mid+sortUnder), right-at.OfX-beside, px, canvas.SerifItalic, canvas.Start)
		s.Label(fmt.Sprint(r.Values), image.Pt(right-countIn, mid+down), beside, countPx, canvas.SansBold, canvas.End)
		s.Onward(image.Pt(right, mid))
		s.Spot(box, SeeStudy, turn.From+i)
	}
	if s.g.Wide() {
		s.Label(of.Words[0]+" "+of.Words[1], image.Pt(x, s.g.End()-footUp), w, px, canvas.Sans, canvas.Start)
		s.Label(of.Words[2], image.Pt(right, s.g.End()-footUp), w, px, canvas.Sans, canvas.End)
	} else {
		s.Shrunk(of.Words[0]+" "+of.Words[2], image.Pt(x, s.g.End()-footUp), w, canvas.Sans, canvas.Start, px, atlas.LeastPx)
	}
	missing := atlas.Button{Label: "What is missing", Act: SeeMissing}
	if turn.Pages > 1 {
		s.pagedList(turn, missing)
		return s.Finish(h)
	}
	s.Pressed(s.g.Along(2), atlas.Button{Label: "Through an espresso", Act: SeeEspresso}, missing)
	return s.Finish(h)
}
