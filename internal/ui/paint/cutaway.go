package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/ui/theme"
)

// cutaway draws a stage of a mechanism in the middle of r as large as fits, with no words. Its
// patterns and its lines are as coarse whatever its size. It answers where a place of the drawing
// stands on the page.
func (s *sheet) cutaway(of *cutaway.Stage, with *mechanisms.List, r image.Rectangle) func(outlines.Point) [2]float64 {
	return s.CutawayIn(of, r, 1, styled(with.Lines), func(v cutaway.Surface) func(x, y float64) color.RGBA {
		return s.filled(v.Colour, v.Pattern, with)
	})
}

// styled are the styles of the lines as the shared painter has them.
func styled(some []mechanisms.LineStyle) atlas.CutLines {
	out := atlas.CutLines{}
	for _, l := range some {
		width := l.Width
		if l.Thread > 0 {
			width = l.Thread
		}
		out[l.ID] = atlas.CutLine{Width: l.Width, Casing: l.Casing, Dashes: capped(l.On, l.Off, width), Still: !l.Moves, Core: l.Core, Thread: l.Thread}
	}
	return out
}

// capped are dashes as long as they are drawn: the painter ends each with half a circle, which would close the
// spaces of a wide line. A whole line has none.
func capped(on, off, width float64) screens.Dashes {
	const least = .5 // a dash shorter than the line is wide is a dot
	if on == 0 {
		return screens.Dashes{}
	}
	shown := max(least, on-width)
	return screens.Dashes{On: shown, Off: on + off - shown}
}

// filled is what a colour with a pattern has at each place of the page: the app's own tiles, else a
// pattern of the shared painter. The key of a drawing fills its samples with it too.
func (s *sheet) filled(colour string, of cutaway.Pattern, with *mechanisms.List) func(x, y float64) color.RGBA {
	for i := range with.Tiles {
		if t := &with.Tiles[i]; t.ID == of {
			img := tiled(s.fonts, theme.Named(colour), t)
			return func(x, y float64) color.RGBA { return img.RGBAAt(int(x)%t.Side, int(y)%t.Side) }
		}
	}
	return atlas.Patterned(theme.Named(colour), of, 1)
}

// tiled is a square of a pattern on its ground.
func tiled(fonts *canvas.Fonts, ground color.RGBA, of *mechanisms.Tile) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, of.Side, of.Side))
	c := canvas.Over(fonts, img)
	c.Fill(img.Bounds(), ground)
	for _, m := range of.Marks {
		if m.Round > 0 {
			at := m.Points[0]
			if m.Fill != "" {
				c.Disc(at[0], at[1], m.Round, theme.Named(m.Fill))
			}
			if m.Width > 0 {
				c.Ring(at[0], at[1], m.Round, m.Width, theme.Named(m.Colour))
			}
			continue
		}
		line := make([][2]float64, len(m.Points))
		for i, p := range m.Points {
			line[i] = p
		}
		if m.Fill != "" {
			c.Polygon(line, theme.Named(m.Fill))
			line = atlas.Closed(line)
		}
		if m.Width > 0 {
			screens.Strokes(c, theme.Named(m.Colour), m.Width, line)
		}
	}
	return img
}
