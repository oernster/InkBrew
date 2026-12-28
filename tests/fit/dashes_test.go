package fit

import (
	"image"
	"testing"

	"inkbrew/internal/ui/theme"
)

// whites are how wide the spaces are between what is drawn in the colour of the exports in a part of
// a page, from left to right.
func whites(page *image.RGBA, in image.Rectangle) (out []int) {
	last := -1
	for x := in.Min.X; x < in.Max.X; x++ {
		for y := in.Min.Y; y < in.Max.Y; y++ {
			if page.RGBAAt(x, y) == theme.Sold {
				if last >= 0 && x > last+1 {
					out = append(out, x-last-1)
				}
				last = x
				break
			}
		}
	}
	return out
}

// FR-026: the line of the exports and its key are seen as dashes; a year with no figure breaks the line
// by more than the space between two of them. Where the line is steep a space is narrower from side to side.
func TestTheExportsAreDashed(t *testing.T) {
	over(t, func(r rig) {
		const least, broken, inKey, inLine, keyUp, below = 3, 20, 3, 20, 30, 12
		r.SeeCountry("CF")
		r.SeeFit("CF")
		page, g := r.p.Fit(r.Head(), r.TheFit()).Frame, r.p.Geometry().World.Fit
		foot := g.Key[len(g.Key)-1]
		key := whites(page, image.Rect(0, foot-keyUp, g.Chart.Max.X, foot))
		if len(key) < inKey {
			r.Fatalf("the key has %d spaces: %v", len(key), key)
		}
		line := whites(page, image.Rect(g.Chart.Min.X, g.Chart.Min.Y, g.Chart.Max.X, g.Chart.Max.Y+below))
		breaks := 0
		for _, w := range append(key, line...) {
			if w < least {
				r.Errorf("a space of %d px reads as none", w)
			}
			if w >= broken {
				breaks++
			}
		}
		if len(line) < inLine || breaks == 0 {
			r.Errorf("the line has %d spaces, %d of them years with no figure: %v", len(line), breaks, line)
		}
	})
}
