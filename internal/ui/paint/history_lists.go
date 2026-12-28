package paint

import (
	"fmt"
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// cardRow is a line of words in a card: how large it may be and how small before it stands in more lines
// than most.
type cardRow struct {
	words    string
	px, to   int
	most     int
	style    canvas.Style
	reversed bool // white on black
}

// cardRows writes rows of words one under another about the middle of r, each as large as it may be in its
// lines.
func (s *sheet) cardRows(r image.Rectangle, of ...cardRow) {
	const (
		over, all = 6, 4 // a line stands so much over its size and a quarter
		inside    = 12   // of the ground of a reversed word
	)
	step := func(px int) int { return px + over }
	type written struct {
		cardRow
		lines []string
	}
	var out []written
	tall := 0
	for _, o := range of {
		if o.words == "" {
			continue
		}
		lines := s.Broken(o.words, r.Dx(), o.px, o.style)
		for o.px > o.to && (len(lines) > o.most || s.tooWide(lines, r.Dx(), o.px, o.style)) {
			o.px--
			lines = s.Broken(o.words, r.Dx(), o.px, o.style)
		}
		out = append(out, written{o, lines})
		tall += len(lines) * step(o.px)
	}
	if tall > r.Dy() {
		s.Cut = append(s.Cut, fmt.Sprintf("%q by %d px", of[0].words, tall-r.Dy()))
	}
	y := r.Min.Y + (r.Dy()-tall)/2
	for _, o := range out {
		for _, l := range o.lines {
			at := image.Pt(r.Min.X, y+step(o.px)-o.px/all)
			if o.reversed {
				s.Tag(l, at, o.px-inside/2)
			} else {
				s.Label(l, at, r.Dx(), o.px, o.style, canvas.Start)
			}
			y += step(o.px)
		}
	}
}

// tooWide says that one of some lines has no room.
func (s *sheet) tooWide(lines []string, room, px int, st canvas.Style) bool {
	for _, l := range lines {
		if s.WidthOf(l, px, st) > room {
			return true
		}
	}
	return false
}

// legendWord stands with the name of whoever or whatever is no more than told (FR-067, FR-069).
const legendWord = "Legend"

// People draws a page of the people in the order they lived (FR-069). A page less than nought is the one
// with whoever was last looked at.
func (p *Painter) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	const over, wide, tall, beside = 8, 3, 4, 16 // a face stands upright, three to four
	s, at, all := p.head(h), p.g.History.People, p.g.History.All
	place := atlas.PlaceIn(len(of.Of), at.Each(), page, of.Chosen)
	place.Onward = "Later"
	s.Barred(image.Rect(all.Min.X, all.Min.Y, all.Max.X, all.Min.Y+atlas.HeadBar), "In the order they lived")
	var faces []atlas.Shown
	for i, c := range of.Of[place.From:place.To] {
		cell := at.At(i)
		face, words := image.Rect(cell.Max.X-(cell.Dy()-2*over)*wide/tall, cell.Min.Y+over, cell.Max.X, cell.Max.Y-over), cell
		if c.Shown != "" {
			faces = append(faces, atlas.Shown{Key: c.Shown, Held: true, Box: face})
			words.Max.X = face.Min.X - beside
		}
		tag := ""
		life := c.Life
		if c.Legend {
			tag, life = legendWord, ""
		}
		s.cardRows(words, cardRow{words: tag, px: 38, to: 38, most: 1, style: canvas.SansBold, reversed: true},
			cardRow{words: c.Name, px: 42, to: 34, most: 1, style: canvas.SansBold}, cardRow{words: life, px: 34, to: 34, most: 2, style: canvas.Sans},
			cardRow{words: c.Role, px: 34, to: 34, most: 2, style: canvas.SerifItalic})
		s.Ruled(cell.Min.X, cell.Max.X, cell.Max.Y-over/4)
		s.Spot(cell, OpenPerson, place.From+i)
	}
	s.Photographs(p.photographs, true, false, faces...)
	s.Turning(place)
	return s.Finish(h)
}

// Customs draws the customs by country (FR-070). Where a page has a place to spare it says there what
// the list is.
func (p *Painter) Customs(h worded.Head, of application.CustomsPage, page int) atlas.Drawn {
	const inside, wide, over = 18, 200, 10
	s, at := p.head(h), p.g.History.Customs
	place := atlas.PlaceIn(len(of.Of), at.Each(), page, of.Chosen)
	var shown []atlas.Shown
	for i, c := range of.Of[place.From:place.To] {
		cell := at.At(i)
		s.Card(cell)
		words := image.Rect(cell.Min.X+inside, cell.Min.Y+over/2, cell.Max.X-inside, cell.Max.Y-over/2)
		if c.Shown != "" {
			box := image.Rect(cell.Max.X-over-wide, cell.Min.Y+over, cell.Max.X-over, cell.Max.Y-over)
			shown = append(shown, atlas.Shown{Key: c.Shown, Held: true, Box: box})
			words.Max.X = box.Min.X - over
		}
		s.cardRows(words, cardRow{words: c.Where, px: 32, to: 30, most: 1, style: canvas.Sans}, cardRow{words: c.Name, px: 40, to: 34, most: 1, style: canvas.SansBold}, cardRow{words: c.Native, px: 36, to: 34, most: 1, style: canvas.SerifItalic})
		s.Spot(cell, OpenCustom, place.From+i)
	}
	if n := place.To - place.From; n < at.Each() {
		s.cardRows(at.At(n).Inset(inside), cardRow{words: fmt.Sprintf("%d customs, by country", len(of.Of)), px: 40, to: 34, most: 1, style: canvas.SansBold},
			cardRow{words: "Each with its English name, then its own.", px: 34, to: 34, most: 2, style: canvas.Sans})
	}
	s.Photographs(p.photographs, true, false, shown...)
	s.Turning(place, throughTime, toPeople, toLegends)
	return s.Finish(h)
}

// Legends draws the stories that have no place on a line of time (FR-066), each with where and since
// when it is told and what is said against it.
func (p *Painter) Legends(h worded.Head, of application.LegendsPage) atlas.Drawn {
	const most, wide, over, beside, chevron = 230, 260, 10, 24, 44
	s, all := p.head(h), p.g.History.All
	s.Barred(image.Rect(all.Min.X, all.Min.Y, all.Max.X, all.Min.Y+atlas.HeadBar), "Stories that are told, not events")
	y := all.Min.Y + atlas.HeadBar
	each := min(most, (all.Max.Y-y)/max(1, len(of.Of)))
	var shown []atlas.Shown
	for _, c := range of.Of {
		cell := image.Rect(all.Min.X, y, all.Max.X, y+each)
		words := image.Rect(cell.Min.X, cell.Min.Y, cell.Max.X-chevron, cell.Max.Y)
		if c.Shown != "" {
			box := image.Rect(words.Max.X-wide, cell.Min.Y+over, words.Max.X, cell.Max.Y-over)
			shown = append(shown, atlas.Shown{Key: c.Shown, Held: true, Box: box})
			words.Max.X = box.Min.X - beside
		}
		s.cardRows(words, cardRow{words: legendWord, px: 38, to: 38, most: 1, style: canvas.SansBold, reversed: true}, cardRow{words: c.Name, px: 46, to: 36, most: 1, style: canvas.SansBold},
			cardRow{words: c.Told, px: 36, to: 34, most: 1, style: canvas.SerifItalic}, cardRow{words: c.Settled, px: 36, to: 34, most: 1, style: canvas.Sans})
		s.Onward(image.Pt(cell.Max.X, cell.Min.Y+each/2))
		s.Ruled(cell.Min.X, cell.Max.X, cell.Max.Y-over/4)
		s.Spot(cell, OpenMoment, c.At)
		y += each
	}
	s.Photographs(p.photographs, true, false, shown...)
	s.Pressed(s.g.Along(3), throughTime, toPeople, toCustoms)
	return s.Finish(h)
}

// inPairs says how many moments of a list stand side by side in a width and how wide each is: legends, which
// have no date, stand in pairs where there is room.
func inPairs(of application.HistoryList, wide int) (across, each int) {
	const enough, apart = 1100, 40
	if wide < enough || len(of.Rows) == 1 || of.Rows[0].Date != "" {
		return 1, wide
	}
	return 2, (wide - apart) / 2
}

// momentRows answers where each moment of a list stands from a corner on; the last is where they end.
func (s *sheet) momentRows(of application.HistoryList, at image.Point, wide int) []image.Rectangle {
	across, each := inPairs(of, wide)
	var out []image.Rectangle
	for row := range slices.Chunk(of.Rows, across) {
		high := 0
		for _, m := range row {
			high = max(high, s.momentRow(m, 0, 0, each, false))
		}
		for i := range row {
			x := at.X + i*(wide-each)
			out = append(out, image.Rect(x, at.Y, x+each, at.Y+high))
		}
		at.Y += high
	}
	return out
}

// listTall is how high a list of moments asks to be in a width; 0 for none.
func (s *sheet) listTall(of application.HistoryList, wide int) int {
	if len(of.Rows) == 0 {
		return 0
	}
	rows := s.momentRows(of, image.Pt(0, atlas.HeadBar), wide)
	return rows[len(rows)-1].Max.Y
}

// The bar over a list that is some of more says how many.
const someInside, someUp = 16, 14

// someOf says how many of all the moments a list has; empty for all.
func someOf(of application.HistoryList) string {
	if len(of.Rows) == of.All {
		return ""
	}
	return fmt.Sprintf("%d of %d", len(of.Rows), of.All)
}

// barWide is how wide a list has to be for its heading beside that.
func (s *sheet) barWide(of application.HistoryList) int {
	const insides = 4
	return s.WidthOf(of.Title, atlas.AxisPx, canvas.SansBold) + s.WidthOf(someOf(of), atlas.LeastPx, canvas.Sans) + insides*someInside
}

// momentList draws a list of them under its heading from the top of r.
func (s *sheet) momentList(of application.HistoryList, r image.Rectangle) {
	if len(of.Rows) == 0 {
		return
	}
	bar := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar)
	if said := someOf(of); said != "" {
		s.Fill(bar, theme.Black)
		s.Say(said, image.Pt(bar.Max.X-someInside, bar.Max.Y-someUp), atlas.LeastPx, canvas.Sans, theme.White, canvas.End)
		bar.Max.X -= s.WidthOf(said, atlas.LeastPx, canvas.Sans) + someInside
	}
	s.Barred(bar, of.Title)
	rows := s.momentRows(of, image.Pt(r.Min.X, bar.Max.Y), r.Dx())
	for i, m := range of.Rows {
		cell := rows[i]
		s.momentRow(m, cell.Min.X, cell.Min.Y, cell.Dx(), true)
		s.Onward(image.Pt(cell.Max.X, onwardAt(m, cell)))
		s.Ruled(cell.Min.X, cell.Max.X, cell.Max.Y-timeRule)
		s.Spot(cell, OpenMoment, m.At)
	}
	if end := rows[len(rows)-1].Max.Y; end > r.Max.Y {
		s.Cut = append(s.Cut, fmt.Sprintf("%s by %d px", of.Title, end-r.Max.Y))
	}
}
