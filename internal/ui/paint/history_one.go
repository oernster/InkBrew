package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
)

// Moment draws a moment or a legend (FR-067, FR-068), Person somebody (FR-069) and Custom a custom
// (FR-070). says is what came of asking for the article.
func (p *Painter) Moment(h worded.Head, of application.HistoryOne, says string) atlas.Drawn {
	return p.oneOfHistory(h, of, p.g.History.Moment, says).Finish(h)
}

func (p *Painter) Person(h worded.Head, of application.HistoryOne, says string) atlas.Drawn {
	return p.oneOfHistory(h, of, p.g.History.Person, says).Controls(h, atlas.Contents, atlas.Control{Label: toPeople.Label, Nav: atlas.NavFirst})
}

func (p *Painter) Custom(h worded.Head, of application.HistoryOne, says string) atlas.Drawn {
	return p.oneOfHistory(h, of, p.g.History.Custom, says).Controls(h, atlas.Contents, atlas.Control{Label: toCustoms.Label, Nav: atlas.NavFirst})
}

// overWays is free over the ways on.
const overWays = 8

// oneOfHistory draws the page of one thing: its photographs, what it is and what is told of it, the moments
// beside it and the ways on.
func (p *Painter) oneOfHistory(h worded.Head, of application.HistoryOne, at layout.HistoryOne, says string) *sheet {
	s := p.head(h)
	foot := s.Over(of.Also, at.Leads) - overWays
	a := s.arranged(&of, at, foot)
	end := p.historyPictures(s, of.Pictures, a.Photo, at.Frame)
	words := a.Words
	if a.Under && len(of.List.Rows) > 0 {
		words.Max.Y -= s.listTall(of.List, a.List.Dx()) + layout.HistoryOver
	}
	words.Min.Y = s.titledWith(of, words, true)
	told := 0
	if i := asideOf(of, a); i >= 0 {
		s.tellAround(of, i, words, image.Rect(a.Photo.Min.X, end, words.Max.X, words.Max.Y), at.Px)
	} else {
		told = s.tellParts(of.Parts, words, at.Px)
	}
	if a.Under {
		a.List.Min.Y = told + layout.HistoryOver
		if a.List.Min.X < a.Photo.Max.X {
			a.List.Min.Y = max(a.List.Min.Y, end+layout.HistoryOver)
		}
	}
	s.momentList(of.List, a.List)
	s.LeadOn(of.Also, at.Leads, FollowHistory)
	s.Footed(nil, of.Article, says)
	return s
}

// asideOf is which part of a page stands under its photograph, as wide as that and the words; -1 for none.
func asideOf(of application.HistoryOne, a layout.HistoryArranged) int {
	if a.Under || len(of.Pictures) == 0 {
		return -1
	}
	return slices.IndexFunc(of.Parts, func(p application.HistoryPart) bool { return p.Aside })
}

// tellAround writes the parts of a page in words but for one, which stands in under, below them and the
// photograph over it. The sources of all stand at its foot.
func (s *sheet) tellAround(of application.HistoryOne, i int, words, under image.Rectangle, px int) {
	rest := application.Together(append(slices.Delete(slices.Clone(of.Parts), i, i+1), of.Parts[i]))
	aside := rest[len(rest)-1]
	rest = rest[:len(rest)-1]
	size, from := px, under.Min.Y
	place := func() (end int) {
		under.Min.Y = max(from, s.partsTold(rest, words, size, false)) + layout.HistoryOver
		return s.partsTold([]application.HistoryPart{aside}, under, size, false)
	}
	for place() > under.Max.Y {
		switch last := len(aside.Words) - 1; {
		case size > leastTold:
			size--
		case last > 0:
			aside.Words, size = aside.Words[:last], px
		default:
			s.Cut = append(s.Cut, aside.Title+" has no room")
			return
		}
	}
	s.partsTold(rest, words, size, true)
	s.partsTold([]application.HistoryPart{aside}, under, size, true)
}

// arranged is where the parts of a page stand. The list gives way to the words and the photographs: its
// last moments are left out where they have no room.
func (s *sheet) arranged(of *application.HistoryOne, at layout.HistoryOne, foot int) layout.HistoryArranged {
	const leastPhoto, leastSide, leastFace, less = 340, 480, 300, 20
	if len(of.Pictures) > 0 && at.Side == 0 {
		of.Parts = slices.Clone(of.Parts)
		for i := range of.Parts {
			of.Parts[i].Brief = of.Parts[i].Brief || of.Parts[i].Aside // it has no place of its own
		}
	}
	gathered := false
	for {
		a := at.Arrange(len(of.Pictures), foot, func(wide int) int { return s.listTall(of.List, wide) })
		tall := s.listTall(of.List, a.List.Dx())
		room := a.List.Dy()
		if a.Under {
			room -= s.partsTold(application.Together(sure(of.Parts)), image.Rect(a.Words.Min.X, s.titledWith(*of, a.Words, false), a.Words.Max.X, foot), leastTold, false) + layout.HistoryOver - a.List.Min.Y
		}
		if n := len(of.List.Rows); n > 0 && (tall > room || at.ByPhoto && len(of.Pictures) > 0 && a.Photo.Dy() < leastPhoto) {
			of.List = of.List.Less()
			continue
		}
		if at.Pair > 0 && len(of.Pictures) > 1 && s.barWide(of.List) > a.List.Dx() {
			at.Pair += less
			continue
		}
		// Words with no room beside the list take of its width, then of the photograph's; then their
		// sources stand together under the last of them.
		if words := a.Words; !a.Under {
			words.Min.Y = s.titledWith(*of, words, false)
			if asideOf(*of, a) < 0 && s.partsTold(sure(of.Parts), words, leastTold, false) > words.Max.Y {
				if at.Side > leastSide {
					at.Side -= less
					continue
				}
				if at.Photo.X > leastFace && len(of.Pictures) == 1 {
					at.Photo.X -= less
					continue
				}
				if !gathered {
					of.Parts, gathered = application.Together(of.Parts), true
					continue
				}
			}
		}
		return a
	}
}

// sure are the parts that a page never leaves out, an aside with no more than its first sentence.
func sure(of []application.HistoryPart) (out []application.HistoryPart) {
	for _, p := range of {
		if p.Aside {
			p.Words = p.Words[:1]
		}
		if !p.More {
			out = append(out, p)
		}
	}
	return out
}

// titledWith writes over the words what a page is of: the word for a legend, the name in serif letters, the
// date, then the sort and the place, beside the date where they have room. It answers where the words may
// start; draws says whether it writes.
func (s *sheet) titledWith(of application.HistoryOne, r image.Rectangle, draws bool) int {
	const (
		tagPx, tagTall       = 40, 62
		titlePx, least       = 68, 46
		datePx, leastDate    = 46, 36
		underPx, apart, part = 38, 14, 4 // part is what part of a size stands under its line
		beside               = 28
	)
	y := r.Min.Y
	if of.Legend {
		if draws {
			s.Tag(legendWord, image.Pt(r.Min.X, y+tagPx), tagPx)
		}
		y += tagTall
	}
	write := func(words string, px, to, most int, st canvas.Style) {
		if words == "" {
			return
		}
		rows := s.Broken(words, r.Dx(), px, st)
		for px > to && (len(rows) > most || s.tooWide(rows, r.Dx(), px, st)) {
			px--
			rows = s.Broken(words, r.Dx(), px, st)
		}
		for _, l := range rows {
			if y += px + px/part; draws {
				s.Label(l, image.Pt(r.Min.X, y-px/part), r.Dx(), px, st, canvas.Start)
			}
		}
	}
	write(of.Title, titlePx, least, 2, canvas.SerifBold)
	date := s.WidthOf(of.Date, datePx, canvas.SansBold) + beside
	if of.Date != "" && date+s.WidthOf(of.Under, underPx, canvas.SerifItalic) <= r.Dx() {
		if draws {
			s.Label(of.Under, image.Pt(r.Min.X+date, y+datePx), r.Dx()-date, underPx, canvas.SerifItalic, canvas.Start)
		}
		of.Under = ""
	}
	write(of.Date, datePx, leastDate, 1, canvas.SansBold)
	write(of.Under, underPx, atlas.AxisPx, 1, canvas.SerifItalic)
	return y + apart
}

// tellParts writes what is told in r, as large as it may be down to the least size for sentences. Where all of
// it has no room at the largest, the sources stand together under the last part. A part that
// is there only where there is room is left out where there is none, the last first; an aside loses its last
// sentences. It answers where the words end.
func (s *sheet) tellParts(parts []application.HistoryPart, r image.Rectangle, px int) int {
	size := px
	for gathered := false; s.partsTold(parts, r, size, false) > r.Max.Y; {
		last := len(parts) - 1
		switch {
		case !gathered:
			parts, gathered = application.Together(parts), true
		case size > leastTold:
			size--
		case parts[last].Aside && len(parts[last].Words) > 1:
			parts, size = slices.Clone(parts), px
			parts[last].Words = parts[last].Words[:len(parts[last].Words)-1]
		case last > 0 && parts[last].More:
			parts, size = application.Together(parts[:last]), px
		default:
			s.Cut = append(s.Cut, parts[0].Title+" has no room")
			return s.partsTold(parts, r, size, true)
		}
	}
	return s.partsTold(parts, r, size, true)
}

// partsTold writes parts one under another in a size, drawn or only measured; it answers where they end.
func (s *sheet) partsTold(parts []application.HistoryPart, r image.Rectangle, px int, draws bool) int {
	const (
		apart, between        = 20, 14 // over a part; between two paragraphs
		fromPx, fromStep      = 32, 38
		beside, factPx, under = 24, 40, 12
		factAir, barPx        = 18, 34
		stepOf                = 13 // from a line to the next, in tenths of its size
	)
	step, y := px*stepOf/10, r.Min.Y
	for i, part := range parts {
		if i > 0 {
			y += apart
		}
		words := part.Words
		if part.Brief {
			words = append([]string{part.Title + ": " + words[0]}, words[1:]...)
		} else if part.Title != "" {
			// A title with no room in one bar stands in more, one on another.
			for _, l := range s.Broken(part.Title, r.Dx()-under*4, barPx, canvas.SansBold) {
				if draws {
					s.Barred(image.Rect(r.Min.X, y, r.Max.X, y+atlas.HeadBar), l)
				}
				y += atlas.HeadBar
			}
			y += under / 2
		}
		for n, words := range words {
			if n > 0 {
				y += between
			}
			for _, l := range s.Broken(words, r.Dx(), px, canvas.Sans) {
				if draws {
					s.Label(l, image.Pt(r.Min.X, y+px), r.Dx(), px, canvas.Sans, canvas.Start)
				}
				y += step
			}
		}
		if len(part.Facts) > 0 {
			size := min(px, factPx)
			names := 0
			for _, f := range part.Facts {
				names = max(names, s.WidthOf(f.Label, size, canvas.SansBold)+beside)
			}
			at, as := atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: y + size}, atlas.Set{Px: size, Step: size * 5 / 4, Air: factAir}
			if y = s.RecordEnd(part.Facts, at, names, as) - size; draws {
				s.Record(part.Facts, at, names, as)
			}
		}
		if part.From != "" {
			for _, l := range s.Broken(part.From, r.Dx(), fromPx, canvas.SerifItalic) {
				if draws {
					s.Label(l, image.Pt(r.Min.X, y+fromPx), r.Dx(), fromPx, canvas.SerifItalic, canvas.Start)
				}
				y += fromStep
			}
		}
	}
	return y
}
