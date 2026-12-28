package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// FR-062: the three processes and what is left stand where the approved drawing has them in each layout,
// with the line about the drawing under the last of them.
func TestDecafIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ first, last, left image.Rectangle }{
		surface.Landscape: {rect(40, 202, 1200, 366), rect(40, 854, 1200, 286), image.Rect(1280, 150, 2120, 1262)},
		surface.Portrait:  {rect(60, 202, 1500, 326), rect(60, 772, 1500, 244), image.Rect(60, 1082, 1560, 1820)},
	} {
		g := For(l)
		x, w := g.Across()
		of := g.Decaf
		last := of.Ways[len(of.Ways)-1]
		for what, two := range map[string][2]image.Rectangle{"the first process": {of.Ways[0], want.first}, "the last": {last, want.last}, "what is left": {of.Left, want.left}} {
			if !near(two[0], two[1]) {
				t.Errorf("%s: %s is at %v, not %v", l, what, two[0], two[1])
			}
		}
		if wrong := apartFrom(image.Rect(x, 0, x+w, g.End()), append(of.Ways, of.Bar, of.Left)...); len(wrong) > 0 {
			t.Errorf("%s: %v is out of its place", l, wrong)
		}
		if of.Key.Y < last.Max.Y || of.Key.In(of.Left) || of.Key.Y > g.End() {
			t.Errorf("%s: the line about the drawing is at %v", l, of.Key)
		}
	}
}
