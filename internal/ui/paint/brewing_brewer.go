package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkbrew/internal/application"
)

// The places of the page of a brewer.
const (
	brewRowY, brewRow = 46, 62 // the first row's baseline from the top of the picture; from one to the next
	brewRowPx         = 40     // the rows, the words and the names of the figures
	brewBeside        = 40     // from the picture to what stands beside it
	brewInset         = 14     // of the photograph in its frame
	brewOver          = 22     // over the figures
	brewSaidLeast     = 34     // the smallest words
	brewHead, brewEnd = 58, 50 // the heads of the recipes of instant coffee; what is said under them
	toAValue          = 24     // from the name of a row to its value
	wayApart          = 16     // between two ways in one row
	overBrewWays      = 14     // from such a row to what is over it
	asideStep         = 52     // from the words to a label and from there on
	brewHeadPx        = 34
	brewLinePx        = atlas.AsidePx
)

// waysTop is the lowest that what stands over the ways of a page may reach. In one row they have no
// words over them.
func (s *sheet) waysTop(ways []string, oneRow bool) int {
	x, w := s.g.Across()
	switch {
	case len(ways) == 0:
		return s.g.End()
	case oneRow:
		return s.g.End() - atlas.LeadTall - overBrewWays
	}
	return s.Over(ways, s.g.Leads(x, w))
}

// brewWays draws them.
func (s *sheet) brewWays(ways []string, oneRow bool) {
	x, w := s.g.Across()
	if !oneRow {
		s.LeadOn(ways, s.g.Leads(x, w), FollowBrewing)
		return
	}
	for i, at := range s.wayBoxes(ways, screens.Rect(x, s.g.End()-atlas.LeadTall, w, atlas.LeadTall)) {
		s.Linked(at, ways[i], FollowBrewing, i)
	}
}

// wayBoxes are the places of some ways in one row: as wide as each other where every name has room on
// one line, else each with what its name asks on two and an even part of the rest.
func (s *sheet) wayBoxes(ways []string, r image.Rectangle) []image.Rectangle {
	const beside, more = 78, 4 // what a button takes beside its name; by how much a name's room is widened
	boxes := atlas.Grid(r, max(1, len(ways)), 1, wayApart)[:len(ways)]
	least, all, even := make([]int, len(ways)), 0, true
	for i, way := range ways {
		even = even && s.WidthOf(way, atlas.LeastPx, canvas.Sans)+beside <= boxes[i].Dx()
		for len(s.Parted(way, least[i], atlas.LeastPx, canvas.Sans)) > 2 {
			least[i] += more
		}
		all += least[i] + beside
	}
	if even {
		return boxes
	}
	x, free := r.Min.X, (r.Dx()-all-(len(ways)-1)*wayApart)/len(ways)
	for i := range boxes {
		boxes[i].Min.X, boxes[i].Max.X = x, x+least[i]+beside+free
		x = boxes[i].Max.X + wayApart
	}
	return boxes
}

// Brewer draws one brewer, a tool or instant coffee (FR-043, FR-048): its picture with what is told of
// it beside and under that, then its figures. With no picture held the words have the whole width
// (FR-020). says is what came of asking for its article.
func (p *Painter) Brewer(h worded.Head, of application.BrewerPage, says string) atlas.Drawn {
	const title = "Figures, each with its source"
	s := p.head(h)
	b := s.g.Brewing.Brewer
	x, w := s.g.Across()
	oneRow := b.OneRow && len(of.Recipes) > 0
	foot := s.waysTop(of.Ways, oneRow)
	size, tall := b.Larger, 0
	switch {
	case len(of.Recipes) > 0:
		size, tall = b.Lying, atlas.HeadBar+brewHead+len(of.Recipes)*b.Line+brewEnd
	case len(of.Figures) > 0:
		size, tall = b.Picture, atlas.HeadBar+len(of.Figures)*b.Figure
	case of.None != "":
		size = b.Largest
	}
	top := foot - tall // the lowest that the figures may start
	if tall > 0 {
		foot = top - brewOver
	}
	box := screens.Rect(x, atlas.PageTop, size.X, min(size.Y, foot-atlas.PageTop))
	c := atlas.Column{X: x, Room: w}
	if of.Any() {
		s.Card(box)
		p.shown(s, of.BrewerShown, box.Inset(brewInset), false)
		c.X, c.Room = box.Max.X+brewBeside, x+w-box.Max.X-brewBeside
	} else {
		box.Max.Y = atlas.PageTop
	}
	c.TitleY = s.brewRows(of.Rows, c)
	end := s.brewSaid(of, c, atlas.Flow{Beside: c, Under: atlas.Column{X: x, Room: w}, Turn: box.Max.Y, Foot: foot})
	if tall > 0 {
		top = min(top, max(box.Max.Y, end)+brewOver)
		bar := screens.Rect(x, top, w, atlas.HeadBar)
		if len(of.Recipes) > 0 {
			s.Barred(bar, "Its recipes")
			s.powders(of, bar.Max.Y)
		} else {
			s.Barred(bar, title)
			s.brewFigures(of.Figures, bar.Max.Y)
		}
	}
	s.brewWays(of.Ways, oneRow)
	var own []atlas.Button
	if of.Cut != "" {
		own = append(own, atlas.Button{Label: of.Cut, Act: CutBrewer})
	}
	if of.List != "" {
		own = append(own, atlas.Button{Label: of.List, Act: SeeItsRecipes})
	}
	s.Footed(own, of.Article, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// brewRows draws the rows beside a picture; it answers the first baseline of the words under them.
func (s *sheet) brewRows(of []worded.Row, c atlas.Column) int {
	const under = 8
	y, lines := atlas.PageTop+brewRowY, len(of)
	for _, r := range of {
		if s.WidthOf(r.Label, brewRowPx, canvas.Sans)+toAValue+s.WidthOf(r.Value, brewRowPx, canvas.SansBold) > c.Room {
			lines++ // its value goes under its name
		}
	}
	end := y + lines*brewRow
	s.Rows(of, c, y, brewRow, end+brewRow, brewRowPx) // the limit is for more rows than there are
	return end + under
}

// brewSaid draws what is told of a brewer: as many whole sentences as have room, then each passage that
// has a label of its own while it has room. It answers where they end.
func (s *sheet) brewSaid(of application.BrewerPage, c atlas.Column, f atlas.Flow) (end int) {
	if of.None != "" {
		return s.Flowed([]atlas.Said{{Words: of.None}}, f, brewRowPx, brewSaidLeast)
	}
	if len(of.Said) > 0 {
		end = s.Told(of.Said, 1, f, brewRowPx, brewSaidLeast)
	}
	for i, a := range of.Asides {
		at := f
		if end > 0 { // under what is told already
			at.Beside.TitleY = end + asideStep
			if at.Beside.TitleY > f.Turn {
				at.Beside = f.Under
				at.Beside.TitleY = max(end, f.Turn) + asideStep
			}
		}
		label := image.Pt(at.Beside.X, at.Beside.TitleY)
		at.Beside.TitleY += asideStep
		words := []atlas.Said{{Words: a.Words}}
		if (i > 0 || len(of.Said) > 0) && s.FlowEnd(words, at, brewSaidLeast) > f.Foot {
			break
		}
		s.Label(a.Label, label, at.Beside.Room, brewRowPx, canvas.SansBold, canvas.Start)
		end = s.Flowed(words, at, brewRowPx, brewSaidLeast)
	}
	return end
}

// brewFigures draws the figures from y down, each with whose it is at its right end.
func (s *sheet) brewFigures(of []application.BrewingFigure, y int) {
	const valuePx, aside = atlas.KeyPx, 4
	b := s.g.Brewing.Brewer
	x, w := s.g.Across()
	for _, f := range of { // a long name moves all of the values
		b.ValueX = max(b.ValueX, aside+s.WidthOf(f.Name, brewRowPx, canvas.Sans)+toAValue)
	}
	for _, f := range of {
		mid := y + b.Figure/2
		y += b.Figure
		s.Label(f.Name, image.Pt(x+aside, mid+screens.LabelDrop(brewRowPx)), b.ValueX-aside, brewRowPx, canvas.Sans, canvas.Start)
		room := w - b.ValueX
		if f.From != "" {
			at := image.Pt(x+w, mid+screens.LabelDrop(b.FromPx))
			s.Shrunk(f.From, at, room/2, canvas.Sans, canvas.End, b.FromPx, atlas.LeastPx)
			room -= s.WidthOf(f.From, b.FromPx, canvas.Sans) + toAValue
		}
		s.Shrunk(f.Value, image.Pt(x+b.ValueX, mid+screens.LabelDrop(valuePx)), room, canvas.SansBold, canvas.Start, valuePx, atlas.LeastPx)
		s.Ruled(x, x+w, y)
	}
}

// powders draws the recipes of instant coffee from y down with what they were made for.
func (s *sheet) powders(of application.BrewerPage, y int) {
	const headUp, underLast, thick = 16, 44, 3 // the baseline of the heads over their rule; that of the words under the last
	b := s.g.Brewing.Brewer
	x, w := s.g.Across()
	room := func(i int) int {
		if i+1 < len(b.Columns) {
			return b.Columns[i+1] - b.Columns[i] - wayApart
		}
		return w - b.Columns[i]
	}
	y += brewHead
	for i, head := range []string{"Powder", "Water", "Ratio", "Heat of water", "Study"} {
		s.Label(head, image.Pt(x+b.Columns[i], y-headUp), room(i), brewHeadPx, canvas.SansBold, canvas.Start)
	}
	s.Fill(image.Rect(x, y-thick, x+w, y), theme.Black)
	for _, r := range of.Recipes {
		at := y + b.Line/2 + screens.LabelDrop(brewLinePx)
		for i, words := range []string{r.Powder, r.Water, r.Ratio, r.Heat, r.Study} {
			style := canvas.Sans
			if words == "" {
				words, style = application.NotGiven, canvas.SerifItalic
			}
			s.Label(words, image.Pt(x+b.Columns[i], at), room(i), brewLinePx, style, canvas.Start)
		}
		y += b.Line
		s.Ruled(x, x+w, y)
	}
	s.Label(of.Compared, image.Pt(x, y+underLast), w, brewLinePx, canvas.Sans, canvas.Start)
}
