package paint

import (
	"image"
	"testing"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
	"inkbrew/testkit"
)

func painter(t *testing.T) *Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return New(layout.Landscape, fonts, screens.About{})
}

// marked is how many pixels of a frame are not white but for those within r.
func marked(s *sheet, r image.Rectangle) (n int) {
	b := s.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !image.Pt(x, y).In(r) && s.Img.RGBAAt(x, y) != theme.White {
				n++
			}
		}
	}
	return n
}

// FR-044: every stage of every mechanism is drawn within its room.
func TestEveryStageKeepsToItsRoom(t *testing.T) {
	t.Parallel()
	// The casing of an arrow and the line round a surface go out so far.
	const over = 16
	p, with, r := painter(t), testkit.Sources().Mechanisms, image.Rect(400, 300, 1300, 900)
	for _, m := range with.All() {
		for i, v := range with.Drawn(m.ID) {
			s := p.over(p.Blank())
			if s.cutaway(&v, with, r); marked(s, r.Inset(-over)) > 0 || marked(s, image.Rectangle{}) == 0 {
				t.Errorf("%s: stage %d leaves its room or is not drawn", m.ID, i+1)
			}
		}
	}
}

// NFR-COLOUR-004: every surface of a stage has a pattern that the painter knows and every line a
// style that is drawn; the app's own patterns are each drawn apart from the others.
func TestWhatTheStagesAreDrawnWith(t *testing.T) {
	t.Parallel()
	const side = 104 // of the largest square there is
	p, with := painter(t), testkit.Sources().Mechanisms
	s, seen := p.over(p.Blank()), map[string]cutaway.Pattern{}
	for _, v := range with.Tiles {
		fill, looks := s.filled("ffff00", v.ID, with), make([]byte, 0, side*side)
		for y := range side {
			for x := range side {
				c := fill(float64(x)+.5, float64(y)+.5)
				looks = append(looks, c.R/3^c.G/5^c.B/7)
			}
		}
		if other, there := seen[string(looks)]; there {
			t.Errorf("%s looks as %s does", v.ID, other)
		}
		seen[string(looks)] = v.ID
	}
	known := map[cutaway.Pattern]bool{}
	for _, of := range cutaway.Patterns {
		known[of] = true
	}
	for _, v := range with.Tiles {
		known[v.ID] = true
	}
	by := styled(with.Lines)
	for _, m := range with.All() {
		for _, st := range with.Drawn(m.ID) {
			for _, v := range st.Surfaces {
				if !known[v.Pattern] {
					t.Errorf("%s: no pattern %q", m.ID, v.Pattern)
				}
			}
			for _, l := range st.Lines {
				if by[l.Style].Width == 0 {
					t.Errorf("%s: no style %q", m.ID, l.Style)
				}
			}
		}
	}
}
