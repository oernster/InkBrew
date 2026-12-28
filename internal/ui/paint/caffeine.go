package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What a tap on a page of caffeine asks for.
const (
	SeeDoor         atlas.Act = CaffeineActs + iota // the door in place At of the first page
	SeeOfCaffeine                                   // the subjects of its own words
	SeeMissing                                      // the drinks of no sound value
	SeeAmount                                       // how much a cup holds, in the Laboratory
	SeeStudies                                      // the list of the studies again
	SeeTab                                          // that of the drink for 0, of the bean for 1
	SeeStudy                                        // the study in place At of the list
	SeeBar                                          // the bar in place At is marked
	SeeBarBeside                                    // the one At further on
	SeeValue                                        // the value in place At of the chart
	SeeMarked                                       // the value of the marked bar
	SeeMostFirst                                    // the bars by what they say or as the study has them
	SeeBasis                                        // the values of the basis in place At
	SeeItsStudy                                     // the chart that a value is in
	PutInLaboratory                                 // the value goes into the experiment
	SeeEspresso                                     // the espresso part by part
	TurnDial                                        // At is 2 for each dial, 1 more for the arrow up
	ResetEspresso                                   // the espresso that the page opens on
	SeeTheEspressos                                 // the study that caught them
	SeeGapWay                                       // the way At from what is missing
)

// Caffeine draws the page the subject opens on: the molecule with every atom where its source puts it and the
// doors to what was measured (FR-055).
func (p *Painter) Caffeine(h worded.Head, of application.CaffeinePage, says string) atlas.Drawn {
	const (
		factPx, wordsPx, lines = 44, atlas.SmallPx, 9
		rule                   = 22
		names, keyUp           = 90, 34
	)
	s, at := p.head(h), p.g.Caffeine.First
	box := at.Molecule
	s.Card(box)
	s.moleculeWhole(image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Max.Y-names), of.Molecule)
	s.atomsKey(of.Atoms, image.Rect(box.Min.X, 0, box.Max.X, box.Max.Y-keyUp))
	for i, f := range of.Facts {
		c := at.Facts[i]
		s.Label(f.Label, image.Pt(c.X, c.TitleY), c.Room, factPx, canvas.Sans, canvas.Start)
		s.Label(f.Value, image.Pt(c.X+c.Room, c.TitleY), c.Room-s.WidthOf(f.Label, factPx, canvas.Sans), factPx, canvas.SansBold, canvas.End)
		s.Ruled(c.X, c.X+c.Room, c.TitleY+rule)
	}
	px := wordsPx
	if !s.g.Wide() {
		px = atlas.KeyPx
	}
	s.Para(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, lines, px, at.WordsStep)
	for i, d := range of.Doors {
		s.door(at.Doors[i], i, d, of)
	}
	strip := s.caffeineStrip()
	s.Pressed(strip, atlas.Button{Label: "What is missing", Act: SeeMissing}, atlas.Button{Label: "Amount in a cup", Act: SeeAmount}, atlas.Button{Label: of.Others, Act: SeeOfCaffeine})
	s.ReadIt(strip[3], says)
	return s.Finish(h)
}

// caffeineStrip are the four buttons, of which in portrait the last has room for all of its words.
func (s *sheet) caffeineStrip() []image.Rectangle {
	const buttons, apart, reads = 4, 20, 420
	strip := s.g.Along(buttons)
	if s.g.Wide() {
		return strip
	}
	all := strip[0].Union(strip[buttons-1])
	last := all
	last.Min.X = all.Max.X - reads
	all.Max.X = last.Min.X - apart
	return append(atlas.Grid(all, buttons-1, 1, apart), last)
}

// atomsKey draws the sign of each sort of atom with how many there are, along the foot of r.
func (s *sheet) atomsKey(of []application.Atoms, r image.Rectangle) {
	const (
		aside, round, toWords, px = 24, 22, 54, atlas.AxisPx
		signPx, signDown, down    = atlas.LeastPx, 11, 13
		wide, tall                = 24, 80 // between two
	)
	apart := wide
	if !s.g.Wide() {
		apart = tall
	}
	x, y := r.Min.X+aside, r.Max.Y-round/2
	for _, a := range of {
		s.atom(float64(x+round), float64(y), round, a.Sign, signPx, signDown)
		x = s.Say(fmt.Sprintf("%d %s", a.Count, a.Name), image.Pt(x+toWords, y+down), px, canvas.Sans, theme.Black, canvas.Start) + apart
	}
}

// atom draws one with its sign.
func (s *sheet) atom(x, y, round float64, sign string, px, down int) {
	const edge = 4
	col := theme.AtomDrawn(sign)
	s.Disc(x, y, round+edge/2, theme.Black)
	s.Disc(x, y, round-edge/2, col)
	s.Say(sign, image.Pt(int(x+.5), int(y)+down), px, canvas.SansBold, theme.On(col), canvas.Middle)
}

// ends draws a page's own buttons between the arrows to what stands before and after it, each grey where
// there is nothing.
func (s *sheet) ends(before, after bool, own ...atlas.Button) {
	const apart = 16
	earlier, later, strip := s.g.Stepped(1)
	s.Arrow(earlier, -1, before, atlas.Move, -1)
	s.Arrow(later, 1, after, atlas.Move, 1)
	s.Pressed(atlas.Grid(strip[0], len(own), 1, apart), own...)
}

// sideFill is what a bar of a study is filled with.
var sideFill = map[application.BarFill]filling{
	application.PlainBar:  plainFill(theme.Barred),
	application.ColdBar:   plainFill(theme.BrewedCold),
	application.LongerBar: slantedFill(theme.BrewedCold, theme.StripeOfCold, 24),
	application.HotBar:    patterned(theme.Barred, "dots", 1.1),
}

// CaffeineTold draws one subject of its own words.
func (p *Painter) CaffeineTold(h worded.Head, of application.ToldOfCaffeine, article bool, says string) atlas.Drawn {
	const (
		largest, least   = atlas.ReadPx, atlas.AxisPx
		step, px         = 64, atlas.KeyPx
		inside, caption  = 10, 56
		captionUp, apart = 18, 60
	)
	s, at := p.head(h), p.g.Caffeine.Told
	words := at.Alone
	switch {
	case of.Shown != "":
		s.Card(at.Photo)
		photo := at.Photo.Inset(inside)
		photo.Max.Y -= caption
		s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Shown, Held: true, Box: photo})
		s.Shrunk(of.Shows, image.Pt((photo.Min.X+photo.Max.X)/2, at.Photo.Max.Y-captionUp), at.Photo.Dx()-inside-inside, canvas.Sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
		y := s.Rows(of.Facts, at.Facts, at.Facts.TitleY, step, s.g.End(), px)
		if words = at.Words; words.TitleY == 0 {
			words.TitleY = y + apart
		}
	case len(of.Facts) > 0:
		words.TitleY = s.Rows(of.Facts, words, words.TitleY, step, s.g.End(), atlas.LabelPx) + apart
	}
	var said []atlas.Said
	for _, t := range of.Told {
		said = append(said, atlas.Said{Words: t.Words, Aside: t.Aside})
	}
	s.Flowed(said, atlas.Flow{Beside: words, Foot: s.g.End()}, largest, least)
	s.Footed(nil, article, says)
	return s.Finish(h)
}
