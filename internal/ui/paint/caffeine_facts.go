package paint

import (
	"strings"

	charted "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
)

// The closest two figures of a list may stand, the line under one of them and the first line of words under that.
const (
	closest   = 46
	lineUnder = 22
	underLast = 48
)

// toWords are some figures without those that no line of so much room holds, each of which begins the
// words as a sentence of its own.
func (s *sheet) toWords(rows []charted.Row, words []string, room int) (some []charted.Row, all []string) {
	for _, r := range rows {
		if s.WidthOf(r.Value, atlas.LeastPx, canvas.SansBold) <= room {
			some = append(some, r)
			continue
		}
		all = append(all, strings.TrimSpace(r.Label+" "+r.Note)+": "+r.Value+".")
	}
	return some, append(all, words...)
}

func paragraphs(words []string) (out []atlas.Said) {
	for _, w := range words {
		out = append(out, atlas.Said{Words: w})
	}
	return out
}

// tallOf is how tall some paragraphs are at the least size.
func (s *sheet) tallOf(of []atlas.Said, room int) int {
	return s.FlowEnd(of, atlas.Flow{Beside: atlas.Column{Room: room}}, atlas.AxisPx)
}

// setUnder is some words in paragraphs where there is room for them under figures that start at y and under
// what else stands between, else in one.
func (s *sheet) setUnder(rows []charted.Row, words []string, room, y, px, between int) (said []atlas.Said, fits bool) {
	const beside = 60 // about what a figure keeps from its name
	for _, r := range rows {
		y += closest
		if s.WidthOf(r.Label+" "+r.Note, px, canvas.Sans)+s.WidthOf(r.Value, atlas.LeastPx, canvas.SansBold)+beside > room {
			y += closest // it stands under its name
		}
	}
	if len(rows) > 0 {
		between += lineUnder + underLast - closest
	}
	left := s.g.End() - y - between
	if said = paragraphs(words); s.tallOf(said, room) <= left {
		return said, true
	}
	return paragraphs([]string{strings.Join(words, " ")}), false
}

// factsAndWords draws figures from the baseline y with words under them, which come first where both have
// too little room. between is what else stands there, which then draws from the line it is given.
func (s *sheet) factsAndWords(rows []charted.Row, words []string, c atlas.Column, step, px, from, between int, then func(y int)) {
	rows, words = s.toWords(rows, words, c.Room)
	said, _ := s.setUnder(rows, words, c.Room, c.TitleY, px, between)
	y := s.Rows(rows, c, c.TitleY, step, s.g.End()-between-s.tallOf(said, c.Room)-underLast, px)
	if then != nil {
		then(y)
	}
	s.wordsIn(said, atlas.Column{X: c.X, Room: c.Room, TitleY: y + between + underLast}, from)
}

// wordsIn draws paragraphs down to the end of the page, as large as they may be from a size down.
func (s *sheet) wordsIn(of []atlas.Said, c atlas.Column, from int) {
	s.Flowed(of, atlas.Flow{Beside: c, Foot: s.g.End()}, from, atlas.AxisPx)
}

// halvesAndSaid draws figures in two columns with the words under both.
func (s *sheet) halvesAndSaid(rows []charted.Row, words []string, c atlas.Column, step, px int) {
	const apart = 60
	half, end := (c.Room-apart)/2, c.TitleY
	rows, words = s.toWords(rows, words, half)
	said := paragraphs([]string{strings.Join(words, " ")})
	for side := range 2 {
		var some []charted.Row
		for i := side; i < len(rows); i += 2 {
			some = append(some, rows[i])
		}
		end = max(end, s.Rows(some, atlas.Column{X: c.X + side*(half+apart), Room: half}, c.TitleY, step, s.g.End()-s.tallOf(said, c.Room)-underLast, px))
	}
	s.wordsIn(said, atlas.Column{X: c.X, Room: c.Room, TitleY: end + underLast}, atlas.KeyPx)
}
