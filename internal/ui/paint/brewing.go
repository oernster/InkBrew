package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
)

// What a tap on these pages asks for.
const (
	SeeWay        = BrewingActs + iota // its place among the groups
	SeeAllRecipes                      // the list with all of them
	SeeBrewer                          // its place in the group
	SeeAllWays                         // the groups
	SeeWayRecipes                      // those of the group
	SeeItsRecipes                      // those of the brewer
	CutBrewer                          // the brewer cut open
	FollowBrewing                      // the way's place among those of the page
	HotOrCold                          // which of the two tabs
	ChooseBrewer                       // the choice of a brewer
	SeeRecipe                          // its place in the list
	ChooseRecipes                      // the place among the choices
	WorkWithRatio                      // the laboratory
)

// brewFoot are the foot's second controls that name another page of this subject than its first.
func brewFoot(label string) atlas.Control { return atlas.Control{Label: label, Nav: atlas.NavFirst} }

// Brewing draws the groups of the brewers (FR-042).
func (p *Painter) Brewing(h worded.Head, of application.BrewingPage) atlas.Drawn {
	const (
		aside, down, room = 20, 18, 184 // of the photographs, from the edges of the tile and in all of its height
		apart, air        = 16, 14
		nameUp, lineUp    = 112, 66 // their baselines from the foot of the tile
		countUp           = 22
		namePx, linePx    = 48, atlas.AsidePx
	)
	s := p.head(h)
	at := s.g.Brewing.Groups(len(of.Tiles))
	for i, tile := range of.Tiles {
		r := at[i]
		s.Card(r)
		s.Spot(r, SeeWay, i)
		s.InRows(p.photographs, tile.Faces, rectAt(r, aside, down, r.Dx()-aside-aside, r.Dy()-room), apart)
		mid := r.Min.X + r.Dx()/2
		s.Shrunk(tile.Name, image.Pt(mid, r.Max.Y-nameUp), r.Dx()-air-air, canvas.SansBold, canvas.Middle, namePx, atlas.AxisPx)
		s.Shrunk(tile.Line, image.Pt(mid, r.Max.Y-lineUp), r.Dx()-air-air, canvas.Sans, canvas.Middle, linePx, atlas.LeastPx)
		s.Label(tile.Count, image.Pt(mid, r.Max.Y-countUp), r.Dx()-air-air, linePx, canvas.Sans, canvas.Middle)
	}
	s.Pressed(s.g.Along(1), atlas.Button{Label: of.Recipes, Act: SeeAllRecipes})
	return s.Finish(h)
}

// rectAt is a place in another, from its top left corner.
func rectAt(r image.Rectangle, x, y, w, h int) image.Rectangle {
	return screens.Rect(r.Min.X+x, r.Min.Y+y, w, h)
}

// Brewers draws those of one group. One that nothing shows has a sentence of what is told of it in
// the place of a picture (FR-020).
func (p *Painter) Brewers(h worded.Head, of application.BrewersPage) atlas.Drawn {
	const (
		inside, air    = 12, 14
		foot, under    = 22, 42 // the last baseline from the foot of the tile; from the name to it
		over           = 16     // from the picture to the letters of the name
		namePx, least  = atlas.LabelPx, atlas.AppNamePx
		underPx, lines = atlas.AxisPx, 2
	)
	s := p.head(h)
	at := s.g.Brewing.Tiles(len(of.Tiles), s.g.Wide())
	for i, tile := range of.Tiles {
		r := at[i]
		s.Card(r)
		s.Spot(r, SeeBrewer, i)
		room := r.Dx() - air - air
		name, px := s.InLines(tile.Name, room, namePx, least, 1)
		if len(name) > 1 {
			name, px = s.InLines(tile.Short, room, namePx, least, lines)
		}
		step := px + px/4 // from line to line
		tall := (len(name) - 1) * step
		y := r.Max.Y - foot - tall
		if tile.Under != "" {
			y -= under
		}
		pic := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, y-px-over)
		if tile.Any() {
			p.shown(s, tile.BrewerShown, pic, true)
		} else {
			s.brewerSays(tile.Says, pic)
		}
		mid := r.Min.X + r.Dx()/2
		for _, l := range name {
			s.Label(l, image.Pt(mid, y), room, px, canvas.SansBold, canvas.Middle)
			y += step
		}
		s.Shrunk(tile.Under, image.Pt(mid, y-step+under), room, canvas.Sans, canvas.Middle, underPx, atlas.LeastPx)
	}
	own := []atlas.Button{{Label: of.Groups, Act: SeeAllWays}}
	if of.Recipes {
		own = append(own, atlas.Button{Label: "Their recipes", Act: SeeWayRecipes})
	}
	s.Pressed(s.Between(len(own)), own...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// brewerSays draws the first sentence that a tile has room for in its middle, as large as it may be.
func (s *sheet) brewerSays(of []string, r image.Rectangle) {
	const from, to, air, near = atlas.LabelPx, atlas.LeastPx, 10, 6 // near is more than the size from line to line
	room := r.Dx() - air - air
	for _, words := range of {
		for px := from; px >= to; px-- {
			lines := s.Broken(words, room, px, canvas.Sans)
			if tall := len(lines) * (px + near); tall <= r.Dy() {
				s.Para(words, image.Pt(r.Min.X+air, r.Min.Y+(r.Dy()-tall)/2+px), room, len(lines), px, px+near)
				return
			}
		}
	}
	s.Cut = append(s.Cut, of...)
}

// shown draws what shows a brewer: its photograph, small on a tile, else a stage of it cut open.
func (p *Painter) shown(s *sheet, of application.BrewerShown, r image.Rectangle, small bool) {
	const finer = .4 // the lines and the patterns of a drawing on a tile
	s.Photographs(p.photographs, small, false, atlas.Shown{Key: of.Photograph, Held: of.Photograph != "", Box: r, Otherwise: func(r image.Rectangle) {
		if of.Drawn == nil {
			return
		}
		if !small {
			s.cutaway(of.Drawn, of.With, r)
			return
		}
		s.CutawayIn(of.Drawn, r, finer, styled(of.With.Lines), func(v cutaway.Surface) func(x, y float64) color.RGBA {
			return s.filled(v.Colour, v.Pattern, of.With)
		})
	}})
}
