package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// FR-066: the lines of time stand one under another with their marks beside their names; the ways, then the
// list, stand under them with nothing over anything else.
func TestTheLinesOfTimeStandOverTheirList(t *testing.T) {
	t.Parallel()
	const lines = 7 // the parts of the world
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l)
		at := g.History.Times
		if len(at.Rows) != lines {
			t.Fatalf("%s: %d lines", l, len(at.Rows))
		}
		for i, r := range at.Rows {
			if i > 0 && r.Min.Y != at.Rows[i-1].Max.Y {
				t.Errorf("%s: line %d is not under the one before", l, i)
			}
			if at.Line.Box.Min.X != r.Min.X+at.Names || at.Line.Box.Max.X > r.Max.X {
				t.Errorf("%s: the marks of line %d leave it", l, i)
			}
		}
		foot := at.Rows[lines-1].Max.Y
		if at.Line.Box.Max.Y != foot || at.Key.Y < foot || at.Ways.Min.Y < at.Key.Y || at.Cells.Box.Min.Y < at.Ways.Max.Y || at.Cells.Box.Max.Y > g.End() {
			t.Errorf("%s: a part of the page is not under the one before it", l)
		}
	}
}

// FR-066, FR-069, FR-070: the cells of a list stay in its box, none over another; the people go across as
// they lived, the rest down.
func TestTheCellsOfAList(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		h := For(l).History
		for name, c := range map[string]HistoryCells{"moments": h.Times.Cells, "people": h.People, "customs": h.Customs} {
			var before []image.Rectangle
			for i := range c.Each() {
				at := c.At(i)
				if !at.In(c.Box) {
					t.Errorf("%s: cell %d of the %s leaves its box", l, i, name)
				}
				for _, b := range before {
					if at.Overlaps(b) {
						t.Errorf("%s: cell %d of the %s lies over another", l, i, name)
					}
				}
				before = append(before, at)
			}
		}
		if a, b := h.People.At(0), h.People.At(1); a.Min.Y != b.Min.Y {
			t.Errorf("%s: the second of the people is not beside the first", l)
		}
		if a, b := h.Customs.At(0), h.Customs.At(1); a.Min.X != b.Min.X {
			t.Errorf("%s: the second custom is not under the first", l)
		}
	}
}

// FR-067, FR-069, FR-070, FR-020: the photographs, the words and the list of a page keep apart whatever of
// them there is; one with no photograph keeps no room for any.
func TestThePartsOfAPageKeepApart(t *testing.T) {
	t.Parallel()
	const foot, some = 1100, 400
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		h := For(l).History
		for name, one := range map[string]HistoryOne{"moment": h.Moment, "person": h.Person, "custom": h.Custom} {
			for _, pictures := range []int{0, 1, 2} {
				for _, tall := range []int{0, some} {
					a := one.Arrange(pictures, foot, func(int) int { return tall })
					if a.Photo.Empty() != (pictures == 0) {
						t.Errorf("%s, %s: %d photographs have %v", l, name, pictures, a.Photo)
					}
					if a.Photo.Overlaps(a.Words) || tall > 0 && !a.Under && (a.List.Overlaps(a.Words) || a.List.Overlaps(a.Photo)) {
						t.Errorf("%s, %s with %d photographs and a list of %d: %v", l, name, pictures, tall, a)
					}
					if a.Words.Max.Y > foot || a.Photo.Max.Y > foot {
						t.Errorf("%s, %s: a part stands under the foot", l, name)
					}
				}
			}
		}
	}
}
