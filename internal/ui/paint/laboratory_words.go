package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/ui/theme"
)

// labLeast is the least size of the words of an experiment, of a principle and of a belief.
const labLeast = atlas.AxisPx

// labPassage is one of some words under each other: Label stands bold over Words, Formula larger between
// them. What it does not have is empty. One that is an Aside has its words a little smaller.
type labPassage struct {
	Label, Formula, Words string
	Aside                 bool
}

// labLine is one line of them: how far it is under the one before it, a second line of the same words
// as Goes says.
type labLine struct {
	words    string
	px, down int
	st       canvas.Style
}

// labLines breaks passages into their lines at one size.
func (s *sheet) labLines(of []labPassage, room, px int) (out []labLine) {
	const larger, step, more, apart = 4, 5, 4, 3 // the parts of the size: 5/4 of it to a line, a third more between two
	down := 0
	line := func(words string, px int, st canvas.Style) {
		if words == "" {
			return
		}
		for _, l := range s.Parted(words, room, px, st) {
			out = append(out, labLine{words: l, px: px, down: down, st: st})
			down = px * step / more
		}
	}
	for i, p := range of {
		if i > 0 {
			down += px / apart
		}
		line(p.Label, px, canvas.SansBold)
		line(p.Formula, px+larger, canvas.Sans)
		if p.Aside {
			line(p.Words, max(px-larger, labLeast), canvas.Sans)
			continue
		}
		line(p.Words, px, canvas.Sans)
	}
	return out
}

// labFlow lays lines under each other and draws them where that is asked. It answers where they end and
// whether they had room.
func (s *sheet) labFlow(of []labLine, at atlas.Passage, draws bool) (end int, holds bool) {
	const under = 3 // a third of the size stands below a line
	y := at.TitleY
	end = y
	for i, l := range of {
		if i > 0 {
			y += l.down
		}
		if draws {
			s.Say(l.words, image.Pt(at.X, y), l.px, l.st, theme.Black, canvas.Start)
		}
		end = y + l.px/under
	}
	return end, end <= at.Foot
}

// labPassages draws them as large as they may be from at.Px down to labLeast; it answers where the last
// of them ends.
func (s *sheet) labPassages(of []labPassage, at atlas.Passage) int {
	px := at.Px
	for px > labLeast && !s.labHolds(of, at, px) {
		px--
	}
	end, holds := s.labFlow(s.labLines(of, at.Room, px), at, true)
	if !holds {
		s.Cut = append(s.Cut, of[len(of)-1].Words)
	}
	return end
}

func (s *sheet) labHolds(of []labPassage, at atlas.Passage, px int) bool {
	_, holds := s.labFlow(s.labLines(of, at.Room, px), at, false)
	return holds
}

// labColumns draws a passage in each of some columns, all as large as each other.
func (s *sheet) labColumns(of []labPassage, at []atlas.Passage) {
	px := at[0].Px
	for i := range of {
		for px > labLeast && !s.labHolds(of[i:i+1], at[i], px) {
			px--
		}
	}
	for i := range of {
		at[i].Px = px
		s.labPassages(of[i:i+1], at[i])
	}
}
