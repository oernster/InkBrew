package fit

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/outlines"

	"inkbrew/internal/ui/layout"
	"inkbrew/testkit"
)

// drawnLine is how wide the line round a part is, in pixels of the page.
const drawnLine = 3

// largest is how many pixels a unit of a drawing takes at most, over both layouts.
func largest(of *cutaway.Stage) (unit float64) {
	box := of.Box()
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		room := g.Mechanism.Drawn
		unit = max(unit, min(float64(room.Dx())/(box[2]-box[0]), float64(room.Dy())/(box[3]-box[1])))
	}
	return unit
}

// fine is a surface with places along each of its sides, so that one lying across another with no corner in it is
// found too.
func fine(of cutaway.Surface, step float64) []outlines.Shape {
	ring := func(r []outlines.Point) (out []outlines.Point) {
		for i, p := range r {
			q := r[(i+1)%len(r)]
			n := int(math.Ceil(math.Hypot(q[0]-p[0], q[1]-p[1])/step)) + 1
			for k := range n {
				t := float64(k) / float64(n)
				out = append(out, outlines.Point{p[0] + t*(q[0]-p[0]), p[1] + t*(q[1]-p[1])})
			}
		}
		return out
	}
	out := make([]outlines.Shape, len(of.Shapes))
	for i, s := range of.Shapes {
		out[i].Outline = ring(s.Outline)
		for _, h := range s.Holes {
			out[i].Holes = append(out[i].Holes, ring(h))
		}
	}
	return out
}

// overlaps are the pairs of surfaces of a stage that lie over one another by more than a drawn line, each with how
// many pixels; pairs is how many were looked at.
func overlaps(of *cutaway.Stage) (over []string, pairs int) {
	const step = 6 // pixels from one place along a side to the next
	unit := largest(of)
	shapes := make([][]outlines.Shape, len(of.Surfaces))
	for i, v := range of.Surfaces {
		shapes[i] = fine(v, step/unit)
	}
	for i, a := range of.Surfaces {
		for j, b := range of.Surfaces[:i] {
			pairs++
			two := outlines.Stage{Parts: []outlines.Part{{Name: a.Name, Body: "one", Shapes: shapes[i]}, {Name: b.Name, Body: "other", Shapes: shapes[j]}}}
			if deep, _, _ := two.Clash(); deep*unit > drawnLine {
				over = append(over, fmt.Sprintf("%s over %s by %.1f px", a.Name, b.Name, deep*unit))
			}
		}
	}
	return over, pairs
}

// NFR-GEOMETRY-001, FR-044: in no stage does a part lie over another by more than the width of a drawn line.
func TestNoPartLiesOverAnother(t *testing.T) {
	t.Parallel()
	with, stages, pairs := testkit.Sources().Mechanisms, 0, 0
	for _, m := range with.All() {
		for i, v := range with.Drawn(m.ID) {
			over, n := overlaps(&v)
			for _, words := range over {
				t.Errorf("%s, stage %d: %s", m.ID, i+1, words)
			}
			stages, pairs = stages+1, pairs+n
		}
	}
	if stages == 0 || pairs < stages {
		t.Errorf("%d pairs of %d stages were looked at", pairs, stages)
	}
}

// NFR-GEOMETRY-001: a part moved into another is found; so is one that lies right across another with no corner in it.
func TestAPartInAnotherIsFound(t *testing.T) {
	t.Parallel()
	box := func(name string, left, top, right, foot float64) cutaway.Surface {
		return cutaway.Surface{Name: name, Shapes: []outlines.Shape{{Outline: []outlines.Point{{left, top}, {right, top}, {right, foot}, {left, foot}}}}}
	}
	frame := [4]float64{0, 0, 200, 200}
	of := func(some ...cutaway.Surface) *cutaway.Stage { return &cutaway.Stage{Frame: frame, Surfaces: some} }
	if over, _ := overlaps(of(box("a", 0, 0, 50, 50), box("b", 50, 0, 100, 50))); len(over) > 0 {
		t.Errorf("two side by side: %v", over)
	}
	if over, _ := overlaps(of(box("a", 0, 0, 50, 50), box("b", 40, 0, 100, 50))); len(over) != 1 {
		t.Errorf("one in the other: %v", over)
	}
	if over, _ := overlaps(of(box("a", 0, 40, 100, 60), box("b", 40, 0, 60, 100))); len(over) != 1 {
		t.Errorf("one across the other: %v", over)
	}
	moka := testkit.Sources().Mechanisms.Drawn("moka")[1]
	moved := moka
	moved.Surfaces = slices.Clone(moka.Surfaces)
	at := slices.IndexFunc(moka.Surfaces, func(v cutaway.Surface) bool { return v.Role == "water" })
	first := moved.Surfaces[at]
	first.Shapes = slices.Clone(first.Shapes)
	first.Shapes[0].Outline = slices.Clone(first.Shapes[0].Outline)
	const moves = 20
	for i := range first.Shapes[0].Outline {
		first.Shapes[0].Outline[i][0] += moves
	}
	moved.Surfaces[at] = first
	if over, _ := overlaps(&moved); len(over) == 0 {
		t.Error("the water of the moka pot was moved and nothing was found")
	}
}
