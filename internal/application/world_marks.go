package application

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/domain/geography"

	"inkbrew/internal/domain/growers"
)

const (
	// MarkRound is the radius of a number on the map and DotRound that of the dot it is led from.
	MarkRound, DotRound = 24, 7
	// markApart is what is left free between a number and whatever lies beside it, both their edges
	// among it.
	markApart = 14
	// ringFirst is how far out a number is tried first, ringStep how much further each time, up to
	// ringMost. Where the places lie so close that this leaves a number without room, all the lines
	// start ringWider further out, as often as it takes.
	ringFirst, ringStep, ringMost, ringWider = 46, 14, 500, 42
	// ringPlaces are how many places on a ring are tried.
	ringPlaces = 48
	// hemmedTries are how often the numbers are set anew from one first ring, each time with one more of
	// those that found no room before the others.
	hemmedTries = 4
)

// spot is a place of a mark in pixels.
type spot struct{ x, y float64 }

func (a spot) from(b spot) float64 {
	x, y := a.x-b.x, a.y-b.y
	return math.Sqrt(x*x + y*y) // several times as fast as Hypot, which a crowded map asks for often
}

func (a spot) pixel() image.Point { return image.Pt(int(math.Round(a.x)), int(math.Round(a.y))) }

// along is how far a lies from the line between b and c.
func (a spot) along(b, c spot) float64 {
	x, y := c.x-b.x, c.y-b.y
	t := 0.0
	if long := x*x + y*y; long > 0 {
		t = max(0, min(((a.x-b.x)*x+(a.y-b.y)*y)/long, 1))
	}
	return a.from(spot{b.x + t*x, b.y + t*y})
}

// crossed says that the line from a to b crosses that from c to d.
func crossed(a, b, c, d spot) bool {
	side := func(p, q, r spot) bool { return (q.x-p.x)*(r.y-p.y) > (q.y-p.y)*(r.x-p.x) }
	return side(a, b, c) != side(a, b, d) && side(c, d, a) != side(c, d, b)
}

// placeMarks are those of a country's places on its map as f draws it, each with its row in the key.
// A number hides neither another number nor the place of one: it stands on its own place where there
// is room, else at the end of a line as near as it goes. A place that is not on the map has none.
func placeMarks(f geography.Frame, of []*growers.Place, rows []PlaceRow) (all []PlaceMark) {
	var dots []spot
	for i, p := range of {
		x, y := f.Pixel(p.At())
		if x >= 0 && y >= 0 && x < float64(f.Width) && y < float64(f.Height) {
			dots, all = append(dots, spot{x, y}), append(all, PlaceMark{PlaceRow: rows[i], Dot: spot{x, y}.pixel()})
		}
	}
	n := numbers{room: spot{float64(f.Width), float64(f.Height)}, dots: dots}
	n.settle()
	for i, at := range n.set {
		all[i].At = at.pixel()
	}
	return all
}

// numbers are those of a map being set: where each place lies, where its number is and whether it
// stands there for good. Hemmed are those that found no room, which are set before the others the next
// time.
type numbers struct {
	room      spot
	dots, set []spot
	stands    []bool
	hemmed    []int
	first     int // how far out the first ring is
}

// settle sets them with the shortest lines that leave each its room.
func (n *numbers) settle() {
	for n.first = ringFirst; n.first <= ringMost; n.first += ringWider {
		n.hemmed = nil
		for range hemmedTries {
			if n.place() {
				return
			}
		}
	}
}

// place sets them, their lines apart where that can be, up to the first that finds no room; it says
// whether there is none.
func (n *numbers) place() bool {
	n.set, n.stands = slices.Clone(n.dots), make([]bool, len(n.dots))
	lead := func(i int) bool {
		n.lead(i, func(at spot) bool { return !n.crosses(i, at) })
		n.lead(i, func(spot) bool { return true })
		if !n.stands[i] {
			n.hemmed = append(n.hemmed, i)
		}
		return n.stands[i]
	}
	for _, i := range n.hemmed {
		if !lead(i) {
			return false
		}
	}
	for i, dot := range n.dots {
		n.stands[i] = n.stands[i] || n.clear(i, dot) && n.free(i, dot)
	}
	for i := range n.dots {
		if !lead(i) {
			return false
		}
	}
	return true
}

// clear says that the number of a place may stand somewhere for all the places there are.
func (n *numbers) clear(of int, at spot) bool {
	const edge, beside = MarkRound + markApart, MarkRound + DotRound + markApart
	for i, dot := range n.dots {
		if own := i == of && at == dot; !own && at.from(dot) < beside {
			return false
		}
	}
	return min(at.x, at.y, n.room.x-at.x, n.room.y-at.y) >= edge
}

// free says that it hides no number that stands and no line to one, nor does its own line.
func (n *numbers) free(of int, at spot) bool {
	const beside = MarkRound + markApart
	for i, other := range n.set {
		if n.stands[i] && (at.from(other) < beside+MarkRound || other.along(n.dots[of], at) < beside || at.along(n.dots[i], other) < beside) {
			return false
		}
	}
	return true
}

// crosses says that the line of a number that would stand at a place crosses another.
func (n *numbers) crosses(of int, at spot) bool {
	for i, other := range n.set {
		if n.stands[i] && crossed(n.dots[of], at, n.dots[i], other) {
			return true
		}
	}
	return false
}

// lead sets a number that does not stand yet at the end of a line, as near as it goes where it may be.
// One with no room anywhere stays on its place.
func (n *numbers) lead(of int, may func(at spot) bool) {
	dot := n.dots[of]
	for out := n.first; !n.stands[of] && out <= ringMost; out += ringStep {
		for i := range ringPlaces {
			sin, cos := math.Sincos(2 * math.Pi * (float64(i)/ringPlaces - 1.0/8)) // up and to the right first
			at := spot{dot.x + float64(out)*cos, dot.y + float64(out)*sin}
			if n.clear(of, at) && n.free(of, at) && may(at) {
				n.set[of], n.stands[of] = at, true
				break
			}
		}
	}
}
