package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

const (
	grinderStep = 62 // from one thing known of a grinder to the next
	besideRows  = 8  // from the last of them to the words
	underRule   = 22 // a rule under a baseline
)

// Grinder draws one grinder or a part of one: its photograph, what is known of it, its words and the drawing of it
// cut open where there is one. says is what came of asking for its article.
func (p *Painter) Grinder(h worded.Head, of application.GrinderPage, says string) atlas.Drawn {
	s := p.head(h)
	x, w := s.g.Across()
	ways := s.g.Leads(x, w)
	at, drawn := s.g.Grinding.Plain, of.Burrs || of.Cut != nil
	if drawn {
		at = s.g.Grinding.Drawn
	}
	foot := s.Over(of.See, ways)
	at.Photo.Max.Y = min(at.Photo.Max.Y, foot)
	photo := p.pictured(s, at.Photo, of)
	y := s.knownOf(of.Rows, at.Facts)
	if drawn {
		ends := s.grinderWords(of.Words, at, y, foot)
		if of.Burrs {
			s.betweenTheBurrs(of, at)
		} else {
			s.cutOpen(of, at, max(ends, photo.Max.Y), foot)
		}
	} else {
		s.passages(of.Words, atlas.Column{X: at.Facts.X, Room: at.Facts.Room, TitleY: y + besideRows}, foot, at.WordsPx)
	}
	s.LeadOn(of.See, ways, FollowGrinder)
	var own []atlas.Button
	if of.Work != "" {
		own = []atlas.Button{{Label: of.Work, Act: CutGrinderOpen}}
	}
	s.Footed(own, of.Article, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// pictured draws the photograph of a grinder in a frame of its own shape, else its drawing. It answers where it is.
func (p *Painter) pictured(s *sheet, r image.Rectangle, of application.GrinderPage) image.Rectangle {
	const edge, most, inside = 4, 3, 40
	if of.Photograph == "" {
		const unit = 3.2
		s.Card(r)
		s.Label(schematicDrawing, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-inside), r.Dx()-2*inside, atlas.AxisPx, canvas.Sans, canvas.Middle)
		in := r.Inset(2 * inside)
		s.sketchedAt(in, min(unit, float64(in.Dy())/200, float64(in.Dx())/212))
		return r
	}
	img, _ := p.photographs.Whole(of.Photograph, r.Size(), most)
	if img == nil {
		s.Card(r)
		s.Word(atlas.NoPicture, r)
		return r
	}
	size := img.Bounds().Size()
	at := image.Rectangle{Max: size}.Add(image.Pt(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y))
	s.Middled(img, at)
	s.Outline(at, edge, theme.Black)
	return at
}

// knownOf draws what is known of a grinder in a few words, each with a rule under it; it answers the baseline
// that one more would have.
func (s *sheet) knownOf(of []worded.Row, c atlas.Column) int {
	y := c.TitleY
	for _, r := range of {
		from := s.Say(r.Label, image.Pt(c.X, y), atlas.SmallPx, canvas.Sans, theme.Black, canvas.Start)
		s.Shrunk(r.Value, image.Pt(c.X+c.Room, y), c.X+c.Room-from-besideRows, canvas.SansBold, canvas.End, atlas.SmallPx, atlas.AxisPx)
		s.Ruled(c.X, c.X+c.Room, y+underRule)
		y += grinderStep
	}
	return y
}

// grinderWords draws the words of one with a drawing: beside its photograph; in portrait as many as do
// not fit there stand under it. It answers the last baseline of those beside it.
func (s *sheet) grinderWords(of []application.Passage, at layout.Grinder, y, foot int) int {
	beside := atlas.Column{X: at.Facts.X, Room: at.Facts.Room, TitleY: y + besideRows}
	if at.Under.Room == 0 {
		s.passages(of, beside, at.Photo.Max.Y+underRule, at.WordsPx)
		return s.passagesEnd(of, beside, at.WordsPx)
	}
	n := 0
	for n < len(of) && s.passagesEnd(of[:n+1], beside, at.WordsPx) <= at.Photo.Max.Y {
		n++
	}
	s.passages(of[:n], beside, at.Photo.Max.Y, at.WordsPx)
	s.passages(of[n:], at.Under, min(foot, at.Bar.Min.Y), at.WordsPx)
	return s.passagesEnd(of[:n], beside, at.WordsPx)
}

// passages draws whole sentences one after another as one text, each of those under a label of its own after its
// label, as large as they may be.
func (s *sheet) passages(of []application.Passage, c atlas.Column, foot, px int) {
	if len(of) > 0 {
		s.Flowed(flowOf(of), atlas.Flow{Beside: c, Foot: foot}, px, atlas.AxisPx)
	}
}

func (s *sheet) passagesEnd(of []application.Passage, c atlas.Column, px int) int {
	return s.FlowEnd(flowOf(of), atlas.Flow{Beside: c}, px)
}

// flowOf is passages as paragraphs: those with no label run on in one.
func flowOf(of []application.Passage) (out []atlas.Said) {
	on := false // the last one has no label
	for _, p := range of {
		switch {
		case p.Label != "":
			out = append(out, atlas.Said{Words: p.Label + ": " + p.Words})
		case on:
			out[len(out)-1].Words += " " + p.Words
		default:
			out = append(out, atlas.Said{Words: p.Words})
		}
		on = p.Label == ""
	}
	return out
}

// How far one line of what is said of a drawing is from the next.
const saysLines, saysStep = 3, 52

// betweenTheBurrs draws the two sorts of burr under the words of a grinder that has either.
func (s *sheet) betweenTheBurrs(of application.GrinderPage, at layout.Grinder) {
	s.Barred(at.Bar, "Schematic: between the burrs")
	s.burrs(at.Burrs)
	s.burrKey(at.Key, stillBurr, turningBurr)
	if at.Says.Room > 0 && of.Says != "" {
		s.Para(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, saysLines, atlas.SmallPx, saysStep)
	}
	s.Para(of.NotToScale, image.Pt(at.Scale.X, at.Scale.TitleY), at.Scale.Room, saysLines, atlas.AxisPx, noteStep)
}

// cutOpen draws a grinder cut open with its key, as large as what stands free from y to foot lets it be.
func (s *sheet) cutOpen(of application.GrinderPage, at layout.Grinder, y, foot int) {
	const over, down, apart = 24, 64, 62
	bar := at.Bar.Add(image.Pt(0, y+over-at.Bar.Min.Y))
	s.Barred(bar, "Schematic: cut open")
	r := image.Rect(at.Cut.Min.X, bar.Max.Y+down/4, at.Cut.Max.X, min(foot, at.Foot)-down/4)
	s.cutaway(of.Cut, of.With, r)
	s.Spot(r, CutGrinderOpen, 0)
	key := image.Pt(at.Scale.X, bar.Max.Y+down)
	for _, r := range of.Key {
		s.role(key, s.filled(r.Colour, r.Pattern, of.With), r.Name, at.Scale.Room, atlas.AxisPx)
		key.Y += apart
	}
	s.Para(of.NotToScale, key, at.Scale.Room, saysLines, atlas.AxisPx, noteStep)
}

// role draws a sample of what a part of a drawing is filled with before its name, on a baseline.
func (s *sheet) role(at image.Point, fill func(x, y float64) color.RGBA, name string, room, px int) {
	const wide, tall, up, apart, edge = 72, 44, 34, 14, 3
	r := image.Rect(at.X, at.Y-up, at.X+wide, at.Y-up+tall)
	s.Paint(r, func(x, y float64) (color.RGBA, bool) { return fill(x, y), true })
	s.Outline(r, edge+1, theme.Black)
	s.Shrunk(name, image.Pt(r.Max.X+apart, at.Y), room, canvas.Sans, canvas.Start, px, atlas.LeastPx)
}
