package paint

import (
	"slices"
	"testing"

	"inkbrew/internal/domain/moments"
	"inkbrew/testkit"
)

// FR-066: every moment of a line is in one mark, no two marks touch and one with a listed moment is a
// listed one, however long the line is.
func TestTheMarksThatHaveNoRoomAreOne(t *testing.T) {
	t.Parallel()
	list := testkit.Sources().Moments
	for _, region := range moments.Regions {
		var years []int
		for _, m := range list.Dated() {
			if m.Region == region {
				years = append(years, m.Year)
			}
		}
		for _, to := range []float64{300, 1100, 1650} {
			listed := years[len(years)/2:][:1]
			marks := gatheredMarks(timeMarks(years, listed), 0, to, moments.Pace.At)
			var held []int
			on := 0
			for i, m := range marks {
				held = append(held, m.years...)
				if m.listed {
					on++
				}
				if i == 0 {
					continue
				}
				a := marks[i-1]
				if gap := m.placed(0, to, moments.Pace.At) - a.placed(0, to, moments.Pace.At); gap < (a.wide()+m.wide())/2 {
					t.Errorf("%s: the marks %v and %v touch on a line of %v", region, a.years, m.years, to)
				}
			}
			slices.Sort(years)
			slices.Sort(held)
			if !slices.Equal(held, years) || on != 1 {
				t.Errorf("%s: %d of %d moments are on a line of %v, %d marks listed", region, len(held), len(years), to, on)
			}
		}
	}
}
