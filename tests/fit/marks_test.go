package fit

import (
	"fmt"
	"image"
	"math"
	"testing"

	"inkbrew/internal/application"
)

const (
	// markRound is how far a number reaches with its edge.
	markRound = application.MarkRound + 2
	// markFree is what has to be white between two of them.
	markFree = 8
)

func between(a, b image.Point) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}

// off is how far a point is from the line of a mark.
func off(p image.Point, m application.PlaceMark) float64 {
	along, to := m.At.Sub(m.Dot), p.Sub(m.Dot)
	long := float64(along.X*along.X + along.Y*along.Y)
	t := max(0, min(float64(to.X*along.X+to.Y*along.Y)/long, 1))
	return math.Hypot(float64(to.X)-t*float64(along.X), float64(to.Y)-t*float64(along.Y))
}

// apart fails for a number that covers or touches another, the dot of one or the line to one.
func (r rig) apart(what string, of []application.PlaceMark) {
	r.Helper()
	for i, a := range of {
		for k, b := range of {
			if k < i && between(a.At, b.At) < 2*markRound+markFree {
				r.Errorf("%s: %d and %d are %.0f px apart", what, b.Number, a.Number, between(a.At, b.At)-2*markRound)
			}
			if k != i && b.Led() && between(a.At, b.Dot) < markRound+application.DotRound {
				r.Errorf("%s: %d covers the dot of %d", what, a.Number, b.Number)
			}
			if k != i && b.Led() && off(a.At, b) < markRound {
				r.Errorf("%s: %d covers the line to %d", what, a.Number, b.Number)
			}
		}
	}
}

// FR-025: in no country, layout or zoom does the number of a place cover or touch another, nor where
// the map is dragged to a side.
func TestNoMarkCoversAnother(t *testing.T) {
	parted(t, worldParts, func(r rig, part int) {
		room, seen := r.p.MapRoom(application.OneCountry), 0
		const third = 3
		right, down := image.Pt(room.Map.X/third, 0), image.Pt(0, room.Map.Y/third)
		drags := []image.Point{right, right.Mul(-2), right.Add(down), down.Mul(-2), down}
		for i, c := range r.Growers.All() {
			if i%worldParts != part {
				continue
			}
			r.SeeCountry(c.ID)
			if r.TheCountry(room).Map == nil {
				continue
			}
			for r.TheCountry(room).Wider {
				r.ZoomMap(-1, room)
			}
			for zoom := 0; ; zoom++ {
				of := r.TheCountry(room)
				seen += len(of.Marks)
				what := fmt.Sprintf("%s, zoom %d", c.Name, zoom)
				r.apart(what, of.Marks)
				for n, by := range drags { // the last of them has it back in the middle
					r.DragMap(by, room)
					r.apart(fmt.Sprint(what, ", drag ", n), r.TheCountry(room).Marks)
				}
				if !of.Closer {
					break
				}
				r.ZoomMap(1, room)
			}
		}
		if seen == 0 {
			r.Error("no number was seen")
		}
	})
}
