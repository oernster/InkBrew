package paint

import (
	"math"
	"testing"

	worded "remarkablepro-common/application/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
	"inkbrew/testkit"
)

// FR-044: a dash with its round ends is as long as its style says and the spaces between dashes stay open.
func TestDashesKeepTheirSpaces(t *testing.T) {
	t.Parallel()
	for _, v := range []struct{ on, off, width, wantOn, wantOff float64 }{{30, 13, 9, 21, 22}, {8, 11, 9, .5, 18.5}, {0, 0, 9, 0, 0}} {
		if d := capped(v.on, v.off, v.width); d.On != v.wantOn || d.Off != v.wantOff {
			t.Errorf("%v on and %v off are drawn %+v", v.on, v.off, d)
		}
	}
}

// FR-041: the finest grind is drawn at each size as high as the study measured it, on a scale of its own.
func TestTheLineOfAGrindGoesThroughItsPoints(t *testing.T) {
	t.Parallel()
	p := painter(t)
	fine := testkit.Sources().Measured.Grinds.All()[0]
	img := p.Grinds(worded.Head{}, application.GrindsPage{Grinds: testkit.Sources().Measured.Grinds.All()}).Frame
	s := grindScales(layout.Landscape.Grinding.Grinds.Chart)
	seen := 0
	for i, size := range fine.Sizes {
		at := s.To([2]float64{math.Log10(size), fine.Shares[i]})
		if img.RGBAAt(int(at[0]), int(at[1])) == theme.Grinds[0] {
			seen++
		}
	}
	// Where two of the lines cross the later one covers a point.
	if least := len(fine.Sizes) * 3 / 4; seen < least {
		t.Errorf("%d of %d points lie on the line", seen, len(fine.Sizes))
	}
}
