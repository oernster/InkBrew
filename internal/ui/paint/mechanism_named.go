package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// The names of the parts: their size, from line to line and from the middle of a number to its name.
const (
	partPx, partStep = 36, 40
	toName           = 40
)

// partName is the name of a part beside the drawing: its lines, where its line leads, the middle of its height with
// how tall it is.
type partName struct {
	lines     []string
	to        [2]float64
	mid, tall int
}

// named draws the stage showing with its parts numbered and named beside it, each with a line to its part. The
// numbers go down the left side, then down the right (FR-044).
func (s *sheet) named(of application.MechanismPage) {
	const under = 10 // the names may reach so far under the drawing's room
	m := s.g.Mechanism
	at := s.cutaway(of.Drawn, of.With, m.Drawn)
	n := 0
	for _, right := range []bool{false, true} {
		var names []partName
		for _, l := range of.Drawn.Labels {
			if l.Right == right {
				names = append(names, s.partName(l, at(l.To), m.Names))
			}
		}
		if over := spread(names, m.Room.Min.Y, m.Room.Max.Y+under); over > 0 {
			s.Cut = append(s.Cut, fmt.Sprintf("the names of %q by %d px", of.Drawn.Name, over))
		}
		for _, p := range names {
			n++
			s.partNamed(p, n, right)
		}
	}
}

func (s *sheet) partName(l cutaway.Label, to [2]float64, room int) partName {
	const least, air = 54, 10
	lines := s.Broken(l.Words, room, partPx, canvas.SansBold)
	for _, words := range lines {
		if s.WidthOf(words, partPx, canvas.SansBold) > room {
			s.Cut = append(s.Cut, words)
		}
	}
	return partName{lines: lines, to: to, mid: int(to[1]), tall: max(least, len(lines)*partStep) + air}
}

// spread sets names that would lie over each other apart, between top and foot; over is how far they do not fit.
func spread(of []partName, top, foot int) (over int) {
	first := top
	for i := range of {
		of[i].mid = max(of[i].mid, first+of[i].tall/2)
		first = of[i].mid + of[i].tall/2
	}
	last := foot
	for i := len(of) - 1; i >= 0; i-- {
		of[i].mid = min(of[i].mid, last-of[i].tall/2)
		last = of[i].mid - of[i].tall/2
	}
	return top - last
}

// partNamed draws one name with its number at the edge of the room and the line to its part.
func (s *sheet) partNamed(p partName, n int, right bool) {
	const (
		aside, toLine       = 28, 8
		casing, wide        = 10, 3
		dot, dotEdge        = 9, 1.5
		halfLetter, hundred = 36, 100 // of its size
	)
	r := s.g.Mechanism.Room
	x, along, a := r.Min.X+aside, 1, canvas.Start
	if right {
		x, along, a = r.Max.X-aside, -1, canvas.End
	}
	longest := 0
	first := p.mid - (len(p.lines)-1)*partStep/2 + partPx*halfLetter/hundred
	for _, words := range p.lines {
		longest = max(longest, s.WidthOf(words, partPx, canvas.SansBold))
	}
	line := [][2]float64{{float64(x + along*(toName+longest+toLine)), float64(p.mid)}, p.to}
	screens.Strokes(s.Canvas, theme.White, casing, line)
	screens.Strokes(s.Canvas, theme.Black, wide, line)
	screens.Dot(s.Canvas, p.to, dot+dotEdge, dotEdge+1, theme.Black, theme.White)
	s.Numbered(image.Pt(x, p.mid), n)
	for i, words := range p.lines {
		s.Say(words, image.Pt(x+along*toName, first+i*partStep), partPx, canvas.SansBold, theme.Black, a)
	}
}
