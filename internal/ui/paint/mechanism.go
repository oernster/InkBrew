package paint

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What a tap on the drawing of a thing cut open asks for.
const (
	SeeStage        = MechanismActs + iota // the stage's place
	FollowMechanism                        // the way's place among those of the page
)

// Mechanism draws a grinder or a brewer cut open at one of its stages, its parts numbered and named, beside its
// stages, its key and its words (FR-044, FR-045). says is what came of asking for its article.
func (p *Painter) Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn {
	const notePx, noteStep, inside = atlas.AxisPx, 44, 10
	h.Title = p.titleOf(h, of.Name)
	s := p.head(h)
	m := s.g.Mechanism
	s.Card(m.Panel)
	s.named(of)
	for i, words := range of.Notes {
		s.Shrunk(words, image.Pt(m.Panel.Min.X+m.Panel.Dx()/2, m.NoteY+i*noteStep), m.Panel.Dx()-2*inside, canvas.Sans, canvas.Middle, notePx, atlas.LeastPx)
	}
	y := s.stageList(of)
	y = s.whatIsWhat(of, y)
	foot := s.mechanismWays(of.Ways)
	if len(of.Said) > 0 {
		s.Flowed([]atlas.Said{{Words: strings.Join(of.Said, " ")}}, atlas.Flow{Beside: atlas.Column{X: m.Side.X, Room: m.Side.Room, TitleY: y}, Foot: foot}, m.WordsPx, atlas.AxisPx)
	}
	s.stageStrip(of, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// titleOf is the title of the page, else the thing's name alone where the title has no room in the size of titles.
func (p *Painter) titleOf(h worded.Head, name string) string {
	s := p.over(p.Blank())
	if s.WidthOf(h.Title, atlas.TitlePx, canvas.SerifBold) > s.g.Mechanism.TitleRoom {
		return name
	}
	return h.Title
}

const (
	stageDown = 42 // from a heading to the middle of the first stage's number
	inKey     = 14 // from a heading to the key
	keyStep   = 58
)

// bar draws a heading over what stands beside the drawing; it answers where that ends.
func (s *sheet) bar(y int, title string) int {
	c := s.g.Mechanism.Side
	r := image.Rect(c.X, y, c.X+c.Room, y+atlas.HeadBar)
	s.Barred(r, title)
	return r.Max.Y
}

// stageList lists them, the one showing with its number on black; a tap shows another. One alone is the heading. It
// answers where the next heading stands.
func (s *sheet) stageList(of application.MechanismPage) int {
	const (
		listStep, rowStep = 70, 62
		px, words, right  = 36, 42, 4
	)
	m := s.g.Mechanism
	y := s.bar(m.Side.TitleY, of.Heading)
	n := len(of.Stages)
	if n == 1 {
		return y + inKey
	}
	across := m.StagesAcross(n)
	step := listStep
	if across > 1 {
		step = rowStep
	}
	const reach = atlas.NumberReach
	wide := m.Side.Room / across
	for i, name := range of.Stages {
		r := screens.Rect(m.Side.X+i%across*wide, y+i/across*step+stageDown-listStep/2, wide, step)
		mid, st := image.Pt(r.Min.X+reach+right, y+i/across*step+stageDown), canvas.Sans
		if i == of.Stage {
			st = canvas.SansBold
			s.Disc(float64(mid.X), float64(mid.Y), reach, theme.Black)
			s.Say(strconv.Itoa(i+1), mid.Add(image.Pt(0, screens.LabelDrop(atlas.AxisPx))), atlas.AxisPx, canvas.SansBold, theme.White, canvas.Middle)
		} else {
			s.Numbered(mid, i+1)
		}
		s.Shrunk(name, image.Pt(mid.X+words, mid.Y+screens.LabelDrop(px)), r.Max.X-mid.X-words-right, st, canvas.Start, px, atlas.LeastPx)
		if across == 1 {
			s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
		}
		s.Spot(r, SeeStage, i)
	}
	return y + (n+across-1)/across*step + m.StageFoot
}

// whatIsWhat draws the key of the drawing under its heading; it answers the first baseline of the words.
func (s *sheet) whatIsWhat(of application.MechanismPage, y int) int {
	const down, name, px = 34, 86, 36
	m := s.g.Mechanism
	y = s.bar(y, of.KeyName) + inKey
	wide := m.Side.Room / m.Keys
	for i, r := range of.Key {
		at := image.Pt(m.Side.X+i%m.Keys*wide, y+i/m.Keys*keyStep+down)
		s.role(at, s.filled(r.Colour, r.Pattern, of.With), r.Name, wide-name-inKey, px)
	}
	return y + (len(of.Key)+m.Keys-1)/m.Keys*keyStep + m.KeyFoot
}

// mechanismWays draws the ways to other pages at the foot of what stands beside the drawing: one over another, side
// by side in portrait. It answers the lowest that the words may reach.
func (s *sheet) mechanismWays(names []string) int {
	const gap, air = 12, 8
	m := s.g.Mechanism
	across, down := 1, len(names)
	if m.WaysAcross {
		across, down = len(names), 1
	}
	foot := s.g.End()
	top := foot - down*(atlas.LeadTall+gap) + gap
	for i, r := range atlas.Grid(image.Rect(m.Side.X, top, m.Side.X+m.Side.Room, foot), across, down, gap) {
		s.Linked(r, names[i], FollowMechanism, i)
	}
	return top - air
}

// stageStrip draws the arrows to the stages before and after with which one shows between them, then the button to
// the article. One stage alone has no arrows; what has no article has its sources there.
func (s *sheet) stageStrip(of application.MechanismPage, says string) {
	const arrow, placePx = 110, 48
	m := s.g.Mechanism
	strip := s.g.Along(1)[0]
	rest, n := strip, len(of.Stages)
	if n > 1 {
		rest.Min.X = m.Rest
		s.Arrow(image.Rect(strip.Min.X, strip.Min.Y, strip.Min.X+arrow, strip.Max.Y), -1, of.Stage > 0, atlas.Move, -1)
		s.Arrow(image.Rect(m.Split-arrow, strip.Min.Y, m.Split, strip.Max.Y), 1, of.Stage < n-1, atlas.Move, 1)
		s.Label(fmt.Sprintf("Stage %d of %d", of.Stage+1, n), image.Pt((strip.Min.X+m.Split)/2, strip.Min.Y+strip.Dy()/2+screens.LabelDrop(placePx)), m.Split-strip.Min.X-2*arrow, placePx, canvas.SansBold, canvas.Middle)
	}
	if of.Article {
		s.ReadIt(rest, says)
		return
	}
	s.Pressed([]image.Rectangle{rest}, atlas.Button{Label: worded.FiguresName, Act: atlas.Behind})
}
