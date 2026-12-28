package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
)

// From what is over it to the first line of some words; from the last line of facts to what is under them.
const (
	wordsUnder = 54
	underFacts = 14
	apartBoxes = 24
)

// Drink draws one drink (FR-052). says is what came of asking for its article, empty for nothing.
func (p *Painter) Drink(h worded.Head, of application.DrinkPage, article bool, says string) atlas.Drawn {
	s, at := p.head(h), p.g.Drinks.One
	x, w := s.g.Across()
	leads := s.g.Leads(x, w)
	words := image.Rect(x, atlas.PageTop, x+w, s.Over(of.Ways, leads))
	if s.g.Wide() {
		words.Min.X = p.drinkDown(s, of, words.Max.Y) + at.Apart
	} else {
		words.Min.Y = p.drinkOver(s, of) + apartBoxes
	}
	s.drinkTold(of, words)
	s.LeadOn(of.Ways, leads, SeeDrinkWay)
	s.Footed(nil, article, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// drinkFacts is how wide the names of the facts of a drink are, with the space between two.
const factsLabel, factsGap = 312, 18

// drinkDown draws the left of a wide page: the photographs over the facts and what goes with the figures. It
// answers how far to the right they reach.
func (p *Painter) drinkDown(s *sheet, of application.DrinkPage, foot int) (right int) {
	const down = 50
	at := s.g.Drinks.One
	c := at.Shown
	if len(of.Shown) > 1 {
		c = at.Broad
	}
	facts := s.FactsTall(of.Facts, c, factsLabel, factsGap)
	said := 0
	for _, w := range s.besideOf(of) {
		said += len(s.Broken(w, c.Room, besidePx, canvas.Sans))*besideStep + underFacts
	}
	y := p.drinkShown(s, of.Shown, c, min(at.Tallest, foot-c.TitleY-facts-said-wordsUnder))
	c.TitleY = y + down
	s.drinkBesides(of, c, s.Facts(of.Facts, c, factsLabel, factsGap))
	return c.X + c.Room
}

// drinkOver draws the top of a tall page: the photographs with the facts beside them. It answers how far down
// they reach.
func (p *Painter) drinkOver(s *sheet, of application.DrinkPage) int {
	const down = 50
	at := s.g.Drinks.One
	x, w := s.g.Across()
	facts, y := atlas.Column{X: x, Room: w}, atlas.PageTop
	if len(of.Shown) > 0 {
		c := at.Shown
		if len(of.Shown) > 1 {
			c = at.Broad
		}
		y = p.drinkShown(s, of.Shown, c, at.Tallest)
		facts = atlas.Column{X: c.X + c.Room + at.Apart, Room: w - c.Room - at.Apart}
	}
	facts.TitleY = atlas.PageTop + down
	label := factsLabel
	if len(of.Shown) > 1 {
		label = 0
	}
	return max(y, s.drinkBesides(of, facts, s.drinkFacts(of.Facts, facts, label)))
}

// drinkFacts draws the facts; with no room for the names beside the values each stands over its own.
func (s *sheet) drinkFacts(of []worded.Row, c atlas.Column, label int) int {
	const under, rule, next, most = 46, 16, 74, 3
	if label > 0 {
		return s.Facts(of, c, label, factsGap)
	}
	y := c.TitleY
	for _, f := range of {
		s.Label(f.Label, image.Pt(c.X, y), c.Room, atlas.KeyPx, canvas.SansBold, canvas.Start)
		y = s.Para(f.Value, image.Pt(c.X, y+under), c.Room, most, atlas.KeyPx, under) - under
		s.Ruled(c.X, c.X+c.Room, y+rule)
		y += next
	}
	return y
}

// The words beside the facts.
const besidePx, besideStep = atlas.AsidePx, 46

// besideOf are the passages that go with the figures of a drink: the sentences they stand in, then that others
// make it otherwise, which stands in the cup where one is drawn (FR-053).
func (s *sheet) besideOf(of application.DrinkPage) (out []string) {
	if len(of.Beside) > 0 {
		out = append(out, strings.Join(of.Beside, " "))
	}
	if of.Cup == nil && of.Others != "" && !s.othersUnder(of) {
		out = append(out, of.Others)
	}
	return out
}

// othersUnder says whether that others make it otherwise stands under the words: beside two photographs a tall
// page has no room for it.
func (s *sheet) othersUnder(of application.DrinkPage) bool {
	return !s.g.Wide() && of.Others != "" && len(of.Shown) > 1
}

// drinkBesides draws them from a baseline; it answers how far down they reach.
func (s *sheet) drinkBesides(of application.DrinkPage, c atlas.Column, y int) int {
	const most = 14
	for _, w := range s.besideOf(of) {
		y = s.Para(w, image.Pt(c.X, y), c.Room, most, besidePx, besideStep) + underFacts
	}
	return y - besideStep
}

// drinkShown draws one photograph in a frame or two side by side at one height, each as large as its place
// and its own size let it be, with what is on it where that has to be said. It answers how far down they reach.
func (p *Painter) drinkShown(s *sheet, of []application.DrinkShown, c atlas.Column, tallest int) int {
	const inside, apart, words, wordsUp, wordsStep, larger = 10, 16, 56, 18, 38, 2
	if len(of) == 0 || p.photographs == nil {
		return c.TitleY
	}
	across, caption := 0., 0
	said := make([][]string, len(of))
	for i, o := range of {
		if _, own := p.photographs.Whole(o.ID, image.Pt(c.Room, tallest), 1); own.Y > 0 {
			across += float64(own.X) / float64(own.Y)
		}
		if o.Caption != "" {
			said[i] = s.Broken(o.Caption, c.Room/len(of)-apart-2*inside, atlas.AxisPx, canvas.Sans)
			caption = max(caption, words+wordsStep*(len(said[i])-1))
		}
	}
	tall := tallest - inside - inside - caption
	if across > 0 {
		tall = min(tall, int(float64(c.Room-apart*(len(of)-1)-2*inside*len(of))/across))
	}
	x, foot := c.X, c.TitleY
	for i, o := range of {
		img, _ := p.photographs.Whole(o.ID, image.Pt(c.Room-inside-inside, tall), larger)
		box := image.Rect(x, c.TitleY, x+c.Room, c.TitleY+tall+inside+inside+caption)
		if img != nil && len(of) > 1 {
			box.Max.X = x + img.Bounds().Dx() + inside + inside
		}
		if img != nil {
			box.Max.Y = c.TitleY + img.Bounds().Dy() + inside + inside + caption
		}
		s.Card(box)
		photo := box.Inset(inside)
		photo.Max.Y -= caption
		if img == nil {
			s.Word(atlas.NoPicture, photo)
		}
		s.Middled(img, photo)
		for k, l := range said[i] {
			s.Label(l, image.Pt((box.Min.X+box.Max.X)/2, photo.Max.Y+words-wordsUp+inside+wordsStep*k), box.Dx()-inside, atlas.AxisPx, canvas.Sans, canvas.Middle)
		}
		x, foot = box.Max.X+apart, max(foot, box.Max.Y)
	}
	return foot
}

// drinkTold draws what is told of a drink in r: the cup its proportions fill over its words or the steps it is
// put together by under them.
func (s *sheet) drinkTold(of application.DrinkPage, r image.Rectangle) {
	const largest, asideGap, legend = atlas.ReadPx, 20, 60
	at, px := s.g.Drinks.One, largest
	if of.Cup != nil {
		box := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+at.CupTall)
		s.cupOf(box, of.Cup, of.Others)
		r.Min.Y, px = box.Max.Y, atlas.LabelPx
	}
	if len(of.Steps) > 0 {
		r.Max.Y -= at.StepsTall + legend
		box := image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+at.StepsTall)
		s.putTogether(box, of.Steps)
		r.Max.Y -= apartBoxes
	}
	c := atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: r.Min.Y + wordsUnder}
	if of.Cup == nil && s.g.Wide() {
		c.TitleY = r.Min.Y + atlas.LongPx
	}
	if s.othersUnder(of) {
		r.Max.Y = s.Para(of.Others, image.Pt(c.X, r.Max.Y-underFacts), c.Room, 1, besidePx, besideStep) - besideStep - besideStep
	}
	s.toldIn(of.Told, c, r.Max.Y, px)
	for _, a := range of.Also {
		s.Label(a.Label, image.Pt(c.X, c.TitleY), c.Room, atlas.LongPx, canvas.SansBold, canvas.Start)
		c.TitleY += wordsUnder
		c.TitleY = s.toldIn([]string{a.Words}, c, r.Max.Y, atlas.LongPx) + wordsUnder + asideGap
	}
}

// toldIn draws as many whole sentences as have room, the first always, as large as they may be from a size down;
// it answers where they end.
func (s *sheet) toldIn(of []string, c atlas.Column, foot, from int) int {
	const least = atlas.AxisPx
	if len(of) == 0 {
		return c.TitleY
	}
	f := atlas.Flow{Beside: c, Foot: foot}
	said := func(n int) []atlas.Said { return []atlas.Said{{Words: strings.Join(of[:n], " ")}} }
	n := len(of)
	for n > 1 && s.FlowEnd(said(n), f, least) > foot {
		n--
	}
	return s.Flowed(said(n), f, from, least)
}
