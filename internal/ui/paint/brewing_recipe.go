package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
)

// The places of the page of a recipe.
const (
	recipeOver       = 18            // between its parts
	recipePx         = atlas.SmallPx // the rows, what goes in, the steps and the words, at the largest
	recipeLeast      = atlas.AxisPx  // at the least
	recipeNear       = 8             // more than the size from one line to the next
	noteStep, notePx = 46, atlas.AsidePx
	takeAside        = 36 // what stands before each thing that goes in
)

// Recipe draws one recipe (FR-047): its amounts, what shows it beside its figures or what goes in, its
// steps or the words of its source, then what it was made for.
func (p *Painter) Recipe(h worded.Head, of application.RecipePage) atlas.Drawn {
	s := p.head(h)
	places := s.g.Brewing.Recipe
	x, w := s.g.Across()
	y := s.recipeBoxes(of.Boxes)
	foot := s.waysTop(of.Ways, places.OneRow)
	notes := s.Broken(of.Notes, w, notePx, canvas.Sans)
	foot -= len(notes) * noteStep

	c := atlas.Column{X: x, Room: w, TitleY: y}
	low := y
	if of.Photograph != "" {
		box := image.Rectangle{Max: places.Photo}.Add(image.Pt(x, y))
		p.shown(s, application.BrewerShown{Photograph: of.Photograph}, box, false)
		c.X, c.Room, low = box.Max.X+brewBeside, x+w-box.Max.X-brewBeside, box.Max.Y+recipeOver
	}
	end := y
	switch {
	case len(of.Takes) > 0:
		end = s.taken(of.Takes, c) + recipeOver
	case len(of.Rows) > 0:
		first, last := y+recipePx, y+len(of.Rows)*places.Row
		s.Rows(of.Rows, c, first, places.Row, last+places.Row, recipePx) // the limit is for more rows than there are
		end = last + recipeOver
	}
	switch {
	case len(of.Steps) > 0:
		s.Barred(screens.Rect(x, max(low, end), w, atlas.HeadBar), of.StepsAre)
		end = s.steps(of.Steps, max(low, end)+atlas.HeadBar, foot)
	case of.Words != "":
		end = s.sourceWords(of, c, end, low, foot)
	default:
		end = max(low, end)
	}
	s.recipeNotes(of, notes, max(end, low), foot)
	s.brewWays(of.Ways, places.OneRow)
	var own []atlas.Button
	if of.Ratio {
		own = append(own, atlas.Button{Label: "Work with this ratio", Act: WorkWithRatio})
	}
	s.Footed(own, false, "")
	return s.Controls(h, atlas.Contents, brewFoot("Recipes"))
}

// recipeBoxes draws the amounts, large; it answers where what is under them starts.
func (s *sheet) recipeBoxes(of []worded.Row) int {
	const inside, least = 12, atlas.LongPx
	if len(of) == 0 {
		return atlas.PageTop
	}
	places := s.g.Brewing.Recipe
	x, w := s.g.Across()
	for i, r := range atlas.Grid(screens.Rect(x, atlas.PageTop, w, places.Tall), len(of), 1, wayApart) {
		s.Card(r)
		mid, room := r.Min.X+r.Dx()/2, r.Dx()-inside-inside
		s.Label(of[i].Label, image.Pt(mid, r.Min.Y+places.NameY), room, atlas.KeyPx, canvas.Sans, canvas.Middle)
		s.Shrunk(of[i].Value, image.Pt(mid, r.Min.Y+places.ValueY), room, canvas.SansBold, canvas.Middle, places.ValuePx, least)
	}
	return atlas.PageTop + places.Tall + recipeOver
}

// taken draws what goes in, line by line under its heading; it answers where that ends.
func (s *sheet) taken(of []string, c atlas.Column) int {
	const down, reach, up = 48, 6, 13 // from the heading to the first line; the mark before each
	s.Barred(screens.Rect(c.X, c.TitleY, c.Room, atlas.HeadBar), "What goes in")
	y := c.TitleY + atlas.HeadBar + down
	for _, t := range of {
		s.Disc(float64(c.X+takeAside/2), float64(y-up), reach, screens.InkOf(true))
		for _, l := range s.Broken(t, c.Room-takeAside, recipePx, canvas.Sans) {
			s.Label(l, image.Pt(c.X+takeAside, y), c.Room-takeAside, recipePx, canvas.Sans, canvas.Start)
			y += recipePx + recipeNear
		}
	}
	return y - recipePx + recipeNear
}

// sourceWords draws the words of a source under a heading that says whose they are: over the whole width
// where there are figures, else beside the photograph and under it.
func (s *sheet) sourceWords(of application.RecipePage, c atlas.Column, end, low, foot int) int {
	x, w := s.g.Across()
	flow := atlas.Flow{Turn: low, Foot: foot, Under: atlas.Column{X: x, Room: w}}
	bar := screens.Rect(c.X, c.TitleY, c.Room, atlas.HeadBar)
	if len(of.Rows) > 0 {
		bar = screens.Rect(x, max(low, end), w, atlas.HeadBar)
		flow = atlas.Flow{Foot: foot}
	}
	s.Barred(bar, of.Says)
	flow.Beside = atlas.Column{X: bar.Min.X, Room: bar.Dx(), TitleY: bar.Max.Y + recipePx + recipeNear}
	return s.Flowed([]atlas.Said{{Words: of.Words}}, flow, recipePx, recipeLeast)
}

// recipeNotes draws what a recipe was made for from y down, then more where that has room.
func (s *sheet) recipeNotes(of application.RecipePage, notes []string, y, foot int) {
	const notesOver = 20 // from the steps, where that has room
	x, w := s.g.Across()
	y = min(y+notesOver, foot) + notePx
	y = s.Para(of.Notes, image.Pt(x, y), w, len(notes), notePx, noteStep)
	if more := s.Broken(of.More, w, notePx, canvas.Sans); of.More != "" && y+len(more)*noteStep <= foot+len(notes)*noteStep {
		s.Para(of.More, image.Pt(x, y+recipeNear), w, len(more), notePx, noteStep)
	}
}

// steps draws the steps between top and foot, each with its number, in as many columns as the page has;
// it answers where they end.
func (s *sheet) steps(of []string, top, foot int) (end int) {
	const (
		number, down  = 74, 34 // before the words of a step; the first baseline
		apart, middle = 60, 26 // between the columns; a number's middle from the edge
		tight         = 4      // the least between two steps
	)
	places := s.g.Brewing.Recipe
	x, w := s.g.Across()
	across := places.StepsAcross
	room := (w-(across-1)*apart)/across - number
	for px := recipePx; ; px-- {
		line := px + recipeNear
		var tall []int
		for _, step := range of {
			tall = append(tall, len(s.Broken(step, room, px, canvas.Sans))*line)
		}
		air := places.Step - line
		for ; air > tight && top+down/2+tallest(tall, across, air) > foot; air-- {
		}
		if top+down/2+tallest(tall, across, air) > foot && px > recipeLeast {
			continue
		}
		first := splitAt(tall, across, air)
		col, y := 0, top+down/2
		for i, step := range of {
			if i == first {
				col, y = 1, top+down/2
			}
			left := x + col*(room+number+apart)
			s.Numbered(image.Pt(left+middle, y+line/2+tight/2), i+1)
			s.Para(step, image.Pt(left+number, y+line/2+screens.LabelDrop(px)), room, len(of)+1, px, line)
			y += tall[i] + air
			end = max(end, y-air)
		}
		if end > foot {
			s.Cut = append(s.Cut, of[len(of)-1])
		}
		return end
	}
}

// splitAt is the first step of the second column, so that the taller column is as low as may be and the
// first is the taller of the two; all of them for one column.
func splitAt(tall []int, across, air int) int {
	if across == 1 {
		return len(tall)
	}
	all := sumOf(tall, air)
	for n := 1; n < len(tall); n++ {
		if first := sumOf(tall[:n], air); first*2 >= all {
			return n
		}
	}
	return len(tall)
}

// tallest is how tall the steps are in so many columns.
func tallest(tall []int, across, air int) int {
	n := splitAt(tall, across, air)
	return max(sumOf(tall[:n], air), sumOf(tall[n:], air))
}

func sumOf(tall []int, air int) (all int) {
	for _, t := range tall {
		all += t + air
	}
	return all
}
