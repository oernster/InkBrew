package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Decaf is the page of how caffeine is taken out: the bar over the processes with a box for each, the line
// that says what their drawings are, then what is left under a bar of its own.
type Decaf struct {
	Bar      image.Rectangle
	Ways     []image.Rectangle
	Side     int // of a box for its vessels
	Key      image.Point
	Left     image.Rectangle // its bar at the top
	Px, Step int             // of the words of a process
}

func (g *Geometry) decaf() {
	const (
		wide, apart = 1200, 40
		side        = 330
	)
	x, w := g.Across()
	d := Decaf{Side: side, Px: 36, Step: 44}
	deep, room, key, under := []int{366, 286, 286}, wide, 50, 0
	if !g.Wide() {
		deep, room, key, under = []int{326, 244, 244}, w, 46, 66
		d.Px, d.Step = 38, 47
	}
	d.Bar = rect(x, atlas.PageTop, room, atlas.HeadBar)
	y := d.Bar.Max.Y
	for _, h := range deep {
		d.Ways = append(d.Ways, rect(x, y, room, h))
		y += h
	}
	d.Key = image.Pt(x, y+key)
	d.Left = image.Rect(x+wide+apart, atlas.PageTop, x+w, g.End())
	if !g.Wide() {
		d.Left = image.Rect(x, y+under, x+w, g.End())
	}
	g.Decaf = d
}
