package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// apartFrom says which of some boxes of a page lie over another or outside the page.
func apartFrom(page image.Rectangle, of ...image.Rectangle) (wrong []image.Rectangle) {
	for i, r := range of {
		if r.Empty() || !r.In(page) {
			wrong = append(wrong, r)
		}
		for _, o := range of[:i] {
			if r.Overlaps(o) {
				wrong = append(wrong, r)
			}
		}
	}
	return wrong
}

// FR-030, FR-031, FR-034: the cards of the groups, the photograph of a species and the cherry with its
// layers stand where the approved drawings have them in each layout; no box of a page lies over another.
func TestThePlantIsThatOfTheDrawings(t *testing.T) {
	t.Parallel()
	const groups, layers = 5, 6
	for l, want := range map[surface.Layout]struct{ photo, told, cherry, layers image.Rectangle }{
		surface.Landscape: {rect(40, 150, 600, 600), rect(40, 150, 1000, 750), rect(40, 150, 1080, 850), rect(1150, 150, 970, 324)},
		surface.Portrait:  {rect(60, 150, 600, 600), rect(60, 150, 1040, 780), rect(60, 150, 1500, 850), rect(60, 1020, 1500, 340)},
	} {
		g := For(l)
		x, w := g.Across()
		of, page := g.Plant, image.Rect(x, 0, x+w, g.End())
		for what, two := range map[string][2]image.Rectangle{
			"the photograph of a species": {of.One.Photo, want.photo}, "that of a thing": {of.Told.Photo, want.told},
			"the cherry": {of.Cherry.Box, want.cherry}, "its layers": {of.Cherry.Layers, want.layers},
		} {
			if !near(two[0], two[1]) {
				t.Errorf("%s: %s is at %v, not %v", l, what, two[0], two[1])
			}
		}
		if len(of.Groups) != groups {
			t.Errorf("%s: %d groups", l, len(of.Groups))
		}
		for what, wrong := range map[string][]image.Rectangle{
			"the groups":      apartFrom(image.Rect(x, 0, x+w, g.Pager.Earlier.Max.Y), append(of.Groups, of.Genus)...),
			"the list":        apartFrom(page, append(of.Species.Columns, of.Species.Bar)...),
			"the other names": apartFrom(page, of.One.Names, of.One.Areas),
			"the cherry":      apartFrom(page, of.Cherry.Box, of.Cherry.Layers, of.Cherry.Photo, of.Cherry.Others),
		} {
			if len(wrong) > 0 {
				t.Errorf("%s: on the page of %s %v is out of its place", l, what, wrong)
			}
		}
		if c := of.Cherry; !image.Rect(c.X-c.R, c.Y-c.R, c.X+c.R, c.Y+c.R).In(c.Box) || c.NumberX < c.X+c.R || c.NumberX > c.Box.Max.X {
			t.Errorf("%s: the cherry or its numbers leave their box", l)
		}
	}
	if page := rect(0, 0, 9, 9); len(apartFrom(page, rect(0, 0, 5, 5), rect(4, 4, 5, 5))) == 0 || len(apartFrom(page, rect(5, 5, 5, 5))) == 0 {
		t.Error("a box over another or outside its page is let by")
	}
}
