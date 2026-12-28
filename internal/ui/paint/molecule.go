package paint

import (
	"image"
	"math"

	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/ui/theme"
)

// moleculeTile shows how a molecule is joined together, its hydrogens left out. A sign stands in a
// disc of its colour, else on white where the discs would be too small.
func (s *sheet) moleculeTile(r image.Rectangle, of *molecules.Molecule) {
	const (
		hydrogen, carbon   = "H", "C"
		aside, over        = 50, 24
		most, share, least = 21, .42, 19
		single, twice, gap = 5, 16, 6
		bare, edge, signY  = 17, 3, 11
	)
	var heavy []molecules.Atom
	low, high := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, a := range of.Atoms {
		if a.Sign != hydrogen {
			heavy = append(heavy, a)
			low, high = [2]float64{min(low[0], a.X), min(low[1], a.Y)}, [2]float64{max(high[0], a.X), max(high[1], a.Y)}
		}
	}
	k := math.Min(float64(r.Dx()-aside)/(high[0]-low[0]), float64(r.Dy()-over)/(high[1]-low[1]))
	at := func(a molecules.Atom) (x, y float64) {
		return float64(r.Min.X+r.Max.X)/2 + (a.X-(low[0]+high[0])/2)*k, float64(r.Min.Y+r.Max.Y)/2 - (a.Y-(low[1]+high[1])/2)*k
	}
	for _, b := range of.Bonds {
		from, to := of.Atom(b.From), of.Atom(b.To)
		if from.Sign == hydrogen || to.Sign == hydrogen {
			continue
		}
		x1, y1 := at(*from)
		x2, y2 := at(*to)
		if b.Order == 1 {
			s.Line(x1, y1, x2, y2, single, theme.Black)
			continue
		}
		s.Line(x1, y1, x2, y2, twice, theme.Black)
		s.Line(x1, y1, x2, y2, gap, theme.White)
	}
	round := math.Min(most, k*share)
	for _, a := range heavy {
		if a.Sign == carbon {
			continue
		}
		x, y := at(a)
		if round > least {
			s.Disc(x, y, round+edge/2., theme.Black)
			s.Disc(x, y, round-edge/2., theme.Atom(a.Sign))
		} else {
			s.Disc(x, y, bare, theme.White)
		}
		s.Say(a.Sign, image.Pt(int(x+.5), int(y)+signY), atlas.LeastPx, canvas.SansBold, theme.Black, canvas.Middle)
	}
}
