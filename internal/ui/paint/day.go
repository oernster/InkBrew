package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
)

// daySet is how the words of the coffee of the day are set: the most and the least size of its name
// and of the lines about it, that of the sentences, then how far each stands under what is over it.
type daySet struct {
	name, leastName, small, leastSmall, told int
	first, nameStep                          int // the name's
	under, smallStep                         int // that of the line under it
	sentences, toldStep                      int
}

// The ways to set them: one for a tall box, two for a wide one, of which the second is for words that
// take a line more than the drawing's.
var (
	dayTall  = daySet{name: 62, leastName: 46, small: 38, leastSmall: 34, told: 40, first: 74, nameStep: 62, under: 56, smallStep: 46, sentences: 76, toldStep: 52}
	dayWide  = daySet{name: 66, leastName: 48, small: 38, leastSmall: 32, told: 42, first: 84, nameStep: 66, under: 56, smallStep: 46, sentences: 70, toldStep: 52}
	dayClose = daySet{name: 54, leastName: 44, small: 36, leastSmall: 32, told: 36, first: 68, nameStep: 54, under: 46, smallStep: 42, sentences: 54, toldStep: 44}
)

// dayLine is one of them, so far under the one before it. told says that it is of the sentences.
type dayLine struct {
	words    string
	px, down int
	st       canvas.Style
	told     bool
}

// dayLines are the lines under the title with how far down the last of them stands.
func (s *sheet) dayLines(of application.DayTile, at layout.Day, as daySet) (out []dayLine, down int) {
	add := func(words string, room, step int, l dayLine) {
		for i, w := range s.Broken(words, room, l.px, l.st) {
			if i > 0 {
				l.down = step
			}
			l.words = w
			out, down = append(out, l), down+l.down
		}
	}
	room := at.Heading.Room
	add(of.Name, room, as.nameStep, dayLine{px: s.Fitting(of.Name, room, canvas.SerifBold, as.name, as.leastName), st: canvas.SerifBold, down: as.first})
	if of.Under != "" {
		add(of.Under, room, as.smallStep, dayLine{px: s.Fitting(of.Under, room, canvas.Sans, as.small, as.leastSmall), st: canvas.Sans, down: as.under})
	}
	add(of.Told, at.Told.Room, as.toldStep, dayLine{px: as.told, st: canvas.Sans, down: as.sentences, told: true})
	return out, down
}

// day draws the coffee of the day in its box, all of which opens its page. Where its words take
// more lines than the drawing's, a photograph over them gives up its room; beside one they are set
// closer.
func (p *Painter) day(s *sheet, of application.DayTile) {
	const headingPx = 42
	at, as, a := s.g.Front.Day, dayWide, canvas.Start
	if at.Middled {
		as, a = dayTall, canvas.Middle
	}
	s.Card(at.Box)
	s.Label(application.DayHeading, image.Pt(at.Heading.X, at.Heading.TitleY), at.Heading.Room, headingPx, canvas.SansBold, a)
	if of.ID == "" {
		return
	}
	y := at.Heading.TitleY
	lines, down := s.dayLines(of, at, as)
	switch {
	case at.Middled:
		at.Photo.Max.Y -= max(0, at.Photo.Max.Y+down-at.Told.TitleY)
		y = at.Photo.Max.Y
	case y+down > at.Told.TitleY:
		lines, down = s.dayLines(of, at, dayClose)
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Shown, Held: true, Box: at.Photo})
	fits := y+down <= at.Told.TitleY
	for _, l := range lines {
		y += l.down
		in, by := at.Heading, a
		if l.told {
			in, by = at.Told, canvas.Start
		}
		if !fits {
			in.Room = 0 // told as cut, which a test over every day finds
		}
		s.Label(l.words, image.Pt(in.X, y), in.Room, l.px, l.st, by)
	}
	s.Spot(at.Box, SeeDay, 0)
}
