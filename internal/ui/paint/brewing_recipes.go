package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkbrew/internal/application"
)

// Recipes draws a page of the list of the recipes (FR-046): the one with the recipe last looked at
// where page is less than nought.
func (p *Painter) Recipes(h worded.Head, of application.RecipesPage, page int) atlas.Drawn {
	const headPx, placePx, thick, tabs = 34, 48, 4, 16
	s := p.head(h)
	l := s.g.Brewing.List
	x, w := s.g.Across()
	at := atlas.Grid(l.Tabs, len(of.Tabs), 1, tabs)
	for i, t := range of.Tabs {
		s.Choice(at[i], fmt.Sprintf("%s, %d", t.Name, t.Count), t.On, HotOrCold, t.At)
	}
	s.Label("Brewer or drink", image.Pt(x, l.HeadY), l.Columns[0], headPx, canvas.SansBold, canvas.Start)
	for i, name := range append(application.RecipeColumns[:], "From")[:len(l.Columns)] {
		s.Label(name, image.Pt(x+l.Columns[i], l.HeadY), w-l.Columns[i], headPx, canvas.SansBold, canvas.Start)
	}
	s.Fill(screens.Rect(x, l.RuleY, w, thick), theme.Black)
	t := atlas.PlaceIn(len(of.Lines), len(l.Lines), page, of.Chosen)
	for i := t.From; i < t.To; i++ {
		s.recipeLine(l.Lines[i-t.From], of.Lines[i], i)
	}
	s.Pressed([]image.Rectangle{l.Choose}, atlas.Button{Label: "Choose a brewer", Act: ChooseBrewer})
	s.Say(fmt.Sprintf("Page %d of %d", t.Page+1, t.Pages), l.Place, placePx, canvas.SansBold, theme.Black, canvas.Middle)
	if t.Pages > 1 {
		if t.Page > 0 {
			s.Arrow(l.Before, -1, true, atlas.Turn, t.Page-1)
		}
		s.Arrow(l.After, 1, t.Page+1 < t.Pages, atlas.Turn, t.Page+1)
	}
	return s.Controls(h, atlas.Contents, brewFoot("Brewers"))
}

// recipeLine draws one recipe in r. Where it is from stands under its name on a page that has no column
// for it. A value may run on over the cells after it that have no words.
func (s *sheet) recipeLine(r image.Rectangle, of application.RecipeLine, at int) {
	const (
		namePx, valuePx, fromPx = atlas.KeyPx, atlas.KeyPx, atlas.AsidePx
		apart, near, sign       = 16, 12, 46 // to the next column; from a value to it; what the sign that it leads on takes
		upper, lower, underPx   = 36, 78, 32
		inTwo                   = 2
	)
	columns, y := s.g.Brewing.List.Columns, r.Min.Y+upper
	end := r.Dx() - sign
	from := len(of.Cells) < len(columns)
	if from {
		y = r.Min.Y + r.Dy()/2 + screens.LabelDrop(valuePx)
		last := columns[len(of.Cells)]
		s.Shrunk(of.From, image.Pt(r.Min.X+last, y), end-last, canvas.Sans, canvas.Start, fromPx, atlas.LeastPx)
		end = last
	}
	room := columns[0] - apart
	if from {
		s.Shrunk(of.Name, image.Pt(r.Min.X, y), room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
	} else {
		name, px := s.InLines(of.Name, room, namePx, atlas.AxisPx, 1)
		under := r.Min.X
		if len(name) > 1 {
			name, px = s.InLines(of.Name, room, namePx, atlas.LeastPx, inTwo)
			under = s.Label(name[1], image.Pt(r.Min.X, r.Min.Y+lower), room, px, canvas.SansBold, canvas.Start) + apart
			under = max(under, r.Min.X+columns[0]) // beside the second line of the name
		}
		s.Label(name[0], image.Pt(r.Min.X, y), room, px, canvas.SansBold, canvas.Start)
		s.Shrunk("from "+of.From, image.Pt(under, r.Min.Y+lower), columns[0], canvas.Sans, canvas.Start, underPx, atlas.LeastPx)
	}
	for i, c := range of.Cells {
		if c.Words == "" {
			continue
		}
		next := i + 1
		for next < len(of.Cells) && of.Cells[next].Words == "" {
			next++
		}
		to := end
		if next < len(of.Cells) {
			to = columns[next]
		}
		style := canvas.Sans
		if c.Aside {
			style = canvas.SerifItalic
		}
		at, room := image.Pt(r.Min.X+columns[i], y), to-columns[i]-near
		if s.WidthOf(c.Words, atlas.LeastPx, style) > room { // on two lines about the middle of the others
			at.Y = max(at.Y-atlas.LeastPx/2, r.Min.Y+upper+2)
			s.Note(c.Words, at, room, inTwo, atlas.LeastPx)
			continue
		}
		s.Shrunk(c.Words, at, room, style, canvas.Start, valuePx, atlas.LeastPx)
	}
	s.Onward(image.Pt(r.Max.X, r.Min.Y+r.Dy()/2))
	s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
	s.Spot(r, SeeRecipe, at)
}

// ChooseABrewer draws whose recipes there are to choose from.
func (p *Painter) ChooseABrewer(h worded.Head, of application.ChoicePage) atlas.Drawn {
	s := p.head(h)
	x, w := s.g.Across()
	across, y := s.g.Brewing.Choices, atlas.PageTop
	for _, g := range of.Groups {
		at := atlas.OptionsFrom(x, y, w, across, (len(g.Of)+across-1)/across)
		s.Options(g.Title, at, g.Of, ChooseRecipes)
		y = at.Next()
	}
	s.Pressed(s.g.Along(1), atlas.Button{Label: of.All, Act: SeeAllRecipes, On: of.Every})
	return s.Controls(h, atlas.Contents, brewFoot("Recipes"))
}
