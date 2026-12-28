package paint

import (
	"image"
	"image/color"
	"math"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// The cherry in parts of its radius: how thick its skin is; then of the halves round the two beans how far in
// each layer begins, how near the middle and how far out the outermost reaches and how tall it is.
const (
	flesh              = .925
	halfNear, halfFar  = .035, .80
	halfTall           = .66
	parchmentDeep      = .075
	silverDeep         = .12
	beanDeep           = .16
	bulge              = .62 // how round a half is on its far side
	grainOfLayers      = 1
	skinEdge, layerPen = 5, 4
)

// halves are the layers of one bean from the outside in, each with how far in it begins.
var halves = []struct {
	deep float64
	fill func(x, y float64) color.RGBA
}{
	{0, atlas.Patterned(theme.Mucilage, "", grainOfLayers)}, {parchmentDeep, atlas.Patterned(theme.Parchment, "up", grainOfLayers)},
	{silverDeep, atlas.Patterned(theme.SilverSkin, "", grainOfLayers)}, {beanDeep, atlas.Patterned(theme.Seed, "", grainOfLayers)},
}

var pulp = atlas.Patterned(theme.Pulp, "dots", grainOfLayers)

// half is the outline of a layer round one bean on a side of the cherry, -1 or 1: flat towards the middle, with
// rounded corners.
func half(cx, cy, r, side, deep float64) [][2]float64 {
	const steps, held, rounds, cut = 60, .08, 3, .25 // held is how near its ends the flat side is kept flat
	near, far, tall := halfNear+deep, halfFar-deep, halfTall-deep
	var line [][2]float64
	for i := range steps + 1 {
		sin, cos := math.Sincos(math.Pi * (float64(i)/steps - .5))
		line = append(line, [2]float64{cx + side*r*(near+(far-near)*math.Pow(max(cos, 0), bulge)), cy + r*tall*sin})
	}
	flat := cx + side*r*near
	line = append(line, [2]float64{flat, cy + r*(tall-held)}, [2]float64{flat, cy - r*(tall-held)})
	for range rounds {
		var rounder [][2]float64
		for i, a := range line {
			b := line[(i+1)%len(line)]
			for _, k := range []float64{1 - cut, cut} {
				rounder = append(rounder, [2]float64{a[0]*k + b[0]*(1-k), a[1]*k + b[1]*(1-k)})
			}
		}
		line = rounder
	}
	return line
}

// fold is the crease of a bean, which the silver skin follows into it.
func fold(cx, cy, r, side float64) (line [][2]float64) {
	const steps = 12
	at := [2]float64{cx + side*r*(halfNear+beanDeep), cy}
	for _, bend := range [][2][2]float64{{{.16, -.03}, {.19, .12}}, {{.03, .15}, {.15, .10}}} {
		by, to := bend[0], bend[1]
		for i := range steps + 1 {
			t := float64(i) / steps
			along := func(k int) float64 { return 2*(1-t)*t*by[k] + t*t*to[k] }
			line = append(line, [2]float64{at[0] + side*r*along(0), at[1] + r*along(1)})
		}
		at = line[len(line)-1]
	}
	return line
}

// layerSpots are where the line from each number ends on its layer, in parts of the radius.
func layerSpots() [][2]float64 {
	const skinAt, pulpAt = .86, .56 // the angles
	const beanAcross, beanDown = .52, .36
	on := func(deep, high float64) [2]float64 {
		cos := math.Cos(math.Asin(high / (halfTall - deep)))
		return [2]float64{halfNear + deep + (halfFar-2*deep-halfNear)*math.Pow(cos, bulge), high}
	}
	round := func(far, angle float64) [2]float64 { return [2]float64{far * math.Cos(angle), -far * math.Sin(angle)} }
	return [][2]float64{
		round((1+flesh)/2, skinAt), round((flesh+halfFar-.035)/2, pulpAt), on(parchmentDeep/2, -.27),
		on((parchmentDeep+silverDeep)/2, -.04), on((silverDeep+beanDeep)/2, .17), {beanAcross, beanDown},
	}
}

// cherry draws one cut through its middle with the numbers of its layers in a line at numberX: all of them where
// only is nought, else that one.
func (s *sheet) cherry(cx, cy, r float64, numberX, only int) {
	s.Disc(cx, cy, r+skinEdge/2, theme.Black)
	s.Disc(cx, cy, r-skinEdge/2, theme.Skin)
	s.Disc(cx, cy, r*flesh+layerPen/2, theme.Black)
	inner := r*flesh - layerPen/2
	s.Paint(canvas.CircleBox(cx, cy, inner), func(x, y float64) (color.RGBA, bool) {
		return pulp(x, y), math.Hypot(x-cx, y-cy) <= inner
	})
	const foldWide, foldInside = 9, 4
	for _, side := range []float64{-1, 1} {
		for _, l := range halves {
			ring := half(cx, cy, r, side, l.deep)
			atlas.Filled(s.Canvas, [][][2]float64{ring}, l.fill)
			screens.Strokes(s.Canvas, theme.Black, layerPen, atlas.Closed(ring))
		}
		crease := fold(cx, cy, r, side)
		screens.Strokes(s.Canvas, theme.Black, foldWide, crease)
		screens.Strokes(s.Canvas, theme.SilverSkin, foldInside, crease)
	}
	const first, apart = -.80, .32 // the numbers, in parts of the radius from the middle
	for i, at := range layerSpots() {
		if only != 0 && only != i+1 {
			continue
		}
		s.layerNumber([2]float64{cx + r*at[0], cy + r*at[1]}, [2]float64{float64(numberX), cy + r*(first+apart*float64(i))}, i+1)
	}
}

// layerNumber draws a number in a ring with a line from it to its layer.
func (s *sheet) layerNumber(on, at [2]float64, n int) {
	const halo, line, dot, edge = 9, 4, 8, 3
	screens.Strokes(s.Canvas, theme.White, halo, [][2]float64{on, at})
	screens.Strokes(s.Canvas, theme.Black, line, [][2]float64{on, at})
	s.Disc(on[0], on[1], dot+edge, theme.White)
	s.Disc(on[0], on[1], dot, theme.Black)
	s.ringedNumber(at, 32, 42, n)
}

// ringedNumber draws a number in a white disc with a black edge.
func (s *sheet) ringedNumber(at [2]float64, round float64, px, n int) {
	const edge = 5
	s.Disc(at[0], at[1], round+edge/2, theme.Black)
	s.Disc(at[0], at[1], round-edge/2, theme.White)
	s.Say(strconv.Itoa(n), image.Pt(int(at[0]), int(at[1])+screens.LabelDrop(px)), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// notToScale stands under the drawing.
const notToScale = "Not to scale. The hues are not the cherry's own."

// cherryIn draws the cherry in a box with the number of one layer.
func (s *sheet) cherryIn(box image.Rectangle, only int) {
	const share, left, numberIn = .42, .44, 90 // of the height, of the width; the number from the right
	noteY := s.underCherry(box)
	tall := float64(noteY - box.Min.Y)
	s.cherry(float64(box.Min.X)+float64(box.Dx())*left, float64(box.Min.Y)+tall*.48, tall*share, box.Max.X-numberIn, only)
}

// underCherry says under a drawing of the cherry what it is not; it answers where that stands.
func (s *sheet) underCherry(box image.Rectangle) int {
	const px, up = 32, 20
	y := box.Max.Y - up
	s.Label(notToScale, image.Pt(box.Min.X+box.Dx()/2, y), box.Dx()-up, px, canvas.Sans, canvas.Middle)
	return y
}

// PlantCherry draws a cherry cut through, its layers by number and what they are called (FR-034).
func (p *Painter) PlantCherry(h worded.Head, of application.CherryPage, says string) atlas.Drawn {
	const (
		across, down    = 2, 3
		apart           = 14
		disc, discIn    = 30, 50
		numberPx        = 40
		nameIn          = 104
		namePx, otherPx = 42, 32
		nameUp, otherBy = 6, 36
		sign            = 56
		underPx         = 38
		captionPx       = 34
		otherParts      = "Other parts"
	)
	s, at := p.head(h), p.g.Plant.Cherry
	s.Card(at.Box)
	s.cherry(float64(at.X), float64(at.Y), float64(at.R), at.NumberX, 0)
	s.underCherry(at.Box)
	for i, column := range atlas.Grid(at.Layers, across, 1, apart) {
		for j, r := range atlas.Grid(column, 1, down, apart) {
			n := i*down + j
			mid := r.Min.Y + r.Dy()/2
			s.Card(r)
			s.ringedNumber([2]float64{float64(r.Min.X + discIn), float64(mid)}, disc, numberPx, n+1)
			s.Shrunk(of.Layers[n].Name, image.Pt(r.Min.X+nameIn, mid-nameUp), r.Dx()-nameIn-sign, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
			s.Shrunk(of.Layers[n].Other, image.Pt(r.Min.X+nameIn, mid+otherBy), r.Dx()-nameIn-sign, canvas.Sans, canvas.Start, otherPx, atlas.LeastPx)
			s.Onward(image.Pt(r.Max.X, mid))
			s.Spot(r, PlantLayer, n)
		}
	}
	beside, under := at.Beside, at.Under
	var said []atlas.Said
	if of.Shown != "" {
		p.framed(s, of.Shown, at.Photo)
		room := at.Layers.Max.X - at.Caption.X
		s.Shrunk(of.Caption, at.Caption, room, canvas.Sans, canvas.Start, captionPx, atlas.LeastPx)
	} else if s.g.Wide() {
		beside.X, beside.Room = at.Photo.Min.X, at.Layers.Max.X-at.Photo.Min.X
	} else {
		under.X, under.Room = at.Layers.Min.X, at.Layers.Dx()
	}
	if s.g.Wide() {
		if of.Beside != "" {
			s.Flowed([]atlas.Said{{Words: of.Beside}}, atlas.Flow{Beside: beside, Foot: at.Photo.Max.Y + apart}, underPx, atlas.LeastPx)
		}
	} else if of.Beside != "" {
		said = append(said, atlas.Said{Words: of.Beside})
	}
	if of.Under != "" {
		said = append(said, atlas.Said{Words: of.Under})
	}
	if len(said) > 0 {
		foot := at.OthersTitle.Y - underPx
		if !s.g.Wide() {
			foot = at.Caption.Y - captionPx
		}
		s.Flowed(said, atlas.Flow{Beside: under, Foot: foot}, underPx, atlas.LeastPx)
	}
	if len(of.Others) > 0 {
		if at.OthersTitle != (image.Point{}) {
			s.Label(otherParts, at.OthersTitle, at.Others.Dx(), underPx, canvas.SansBold, canvas.Start)
		}
		for i, r := range atlas.Grid(at.Others, len(of.Others), 1, apart) {
			s.Linked(r, of.Others[i].Name, PlantPart, i)
		}
	}
	s.plantStrip([]atlas.Button{{Label: "How it is processed", Act: PlantProcess}}, of.HasArticle, says, of.Before, of.After)
	return s.Finish(h)
}
