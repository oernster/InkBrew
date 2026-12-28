package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// What a tap on a page of the drinks asks for.
const (
	SeeDrink    atlas.Act = DrinksActs + iota // the one in place At of its subject's
	SeeDrinksOf                               // the group in place At
	SeeColdWay                                // the way At to how cold brew is made
	SeeDrinkWay                               // the way At of the drink showing
)

// Drinks draws the page a subject of the drinks opens on: its groups with some drinks of each (FR-050,
// FR-051).
func (p *Painter) Drinks(h worded.Head, of application.DrinksPage) atlas.Drawn {
	const (
		wordsPx, wordsLines         = atlas.KeyPx, 6
		morePx, moreStep, moreLines = atlas.SmallPx, 52, 4
		largest                     = atlas.KeyPx
	)
	s, places := p.head(h), p.g.Drinks.Hot
	if of.Cold {
		places = p.g.Drinks.Cold
	}
	var photos []atlas.Shown
	var all []atlas.Button
	for i, part := range of.Parts {
		at := places[i]
		s.counted(at.Bar, part.Title, part.Count)
		if part.Words != "" {
			s.Para(part.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, wordsLines, wordsPx, layout.ColdStep)
		}
		if part.More != "" && at.More.Room > 0 {
			s.Para(part.More, image.Pt(at.More.X, at.More.TitleY), at.More.Room, moreLines, morePx, moreStep)
		}
		for k, c := range part.Cards {
			photos = append(photos, s.drinkCard(c, at.Cards[k], []string{c.Place}, largest))
		}
		for k, way := range part.Ways {
			s.Linked(at.Ways[k], way, SeeColdWay, k)
		}
		all = append(all, atlas.Button{Label: part.All, Act: SeeDrinksOf, At: i})
	}
	s.Photographs(p.photographs, false, false, photos...)
	s.Pressed(s.g.Along(len(all)), all...)
	return s.Finish(h)
}

// counted draws a heading over things with how many there are at its right end.
func (s *sheet) counted(r image.Rectangle, title, count string) {
	const inside, up = 16, 13
	s.Barred(r, title)
	s.Say(count, image.Pt(r.Max.X-inside, r.Max.Y-up), atlas.AxisPx, canvas.Sans, theme.White, canvas.End)
}

// DrinksOfAKind draws a page of the drinks of one group: the one with the drink last looked at where page is
// less than nought.
func (p *Painter) DrinksOfAKind(h worded.Head, of application.DrinksList, page int) atlas.Drawn {
	const largest, few = atlas.SmallPx, 6
	s, places := p.head(h), p.g.DrinksOf(len(of.Cards))
	turn := atlas.PlaceIn(len(of.Cards), len(places), page, of.First)
	var photos []atlas.Shown
	for i, c := range of.Cards[turn.From:turn.To] {
		photos = append(photos, s.drinkCard(c, layout.DrinkPlace{Box: places[i]}, []string{c.Own, listed(c.Place, c.Behind)}, largest))
	}
	s.Photographs(p.photographs, len(of.Cards) > few, false, photos...)
	if turn.Pages > 1 {
		s.pagedList(turn)
		return s.Finish(h)
	}
	var all []atlas.Button
	for i, g := range of.Groups {
		all = append(all, atlas.Button{Label: g, Act: SeeDrinksOf, At: i, On: i == of.Group})
	}
	s.Pressed(s.g.Along(len(all)), all...)
	return s.Finish(h)
}

// listed are two parts of a line, of which either may be empty.
func listed(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + ", " + b
}

// pagedList draws the buttons of a list of more than one page that does not go round: the one that leads
// nowhere is grey. Which page it is answers no tap, so it is no button.
func (s *sheet) pagedList(t atlas.Place, own ...atlas.Button) {
	const down = 64
	buttons := []atlas.Button{{Label: "Previous", Act: atlas.Turn, At: t.Page - 1, Idle: t.Page == 0}, {Label: "Next", Act: atlas.Turn, At: t.Page + 1, Idle: t.Page == t.Pages-1}}
	at := s.g.Along(len(buttons) + 1 + len(own))
	s.Pressed(at[:1], buttons[0])
	s.Label(fmt.Sprintf("%d of %d", t.Page+1, t.Pages), image.Pt((at[1].Min.X+at[1].Max.X)/2, at[1].Min.Y+down), at[1].Dx(), atlas.LongPx, canvas.SansBold, canvas.Middle)
	s.Pressed(at[2:], append(buttons[1:], own...)...)
}

// drinkLines are some words of one size and style, each on its own baseline.
type drinkLines struct {
	of       []string
	px, step int
	in       canvas.Style
}

// drinkCard draws a drink in its place and answers with its photograph: the names under it or beside it,
// else with a sentence where no photograph is held (FR-020). largest is the size of the name.
func (s *sheet) drinkCard(c application.DrinkCard, at layout.DrinkPlace, under []string, largest int) atlas.Shown {
	const (
		aside, inside, near = 14, 10, 8 // from the edge to the bold name, to the photograph and to the other words
		least, most, over   = 32, 2, 12
		nameStep, underStep = 42, 38
		underPx             = atlas.AxisPx
		alone, toldDown     = 48, 8
	)
	r := at.Box
	s.Card(r)
	s.Spot(r, SeeDrink, c.At)
	if at.Beside > 0 {
		return s.drinkBeside(c, at, under, largest)
	}
	name, px := s.InLines(c.Name, r.Dx()-aside-aside, largest, least, most)
	rows := []drinkLines{{name, px, nameStep, canvas.SansBold}}
	for _, u := range under {
		if u != "" {
			room := r.Dx() - near - near
			small := s.Fitting(u, room, canvas.Sans, underPx, least)
			rows = append(rows, drinkLines{s.Broken(u, room, small, canvas.Sans), small, underStep, canvas.Sans})
		}
	}
	tall := 0
	for _, l := range rows {
		tall += len(l.of) * l.step
	}
	if c.Shown == "" {
		y := s.stackedLines(rows, image.Pt(r.Min.X+aside, r.Min.Y+alone), r.Dx()-aside-near, canvas.Start) + toldDown
		s.oneOf(c.Told, atlas.Column{X: r.Min.X + aside, Room: r.Dx() - aside - aside, TitleY: y}, r.Max.Y-aside)
		return atlas.Shown{}
	}
	top := r.Max.Y - tall - over
	s.stackedLines(rows, image.Pt((r.Min.X+r.Max.X)/2, top+nameStep-inside), r.Dx()-near-near, canvas.Middle)
	return atlas.Shown{Key: c.Shown, Held: true, Box: image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, top-near)}
}

// oneOf draws the first of some sentences that ends over foot, as large as it may be.
func (s *sheet) oneOf(some []string, c atlas.Column, foot int) {
	const from, over = atlas.AxisPx, 7 // the step of its lines is over more than its size
	for px := from; px >= atlas.LeastPx; px-- {
		for _, t := range some {
			if n := len(s.Broken(t, c.Room, px, canvas.Sans)); c.TitleY+(n-1)*(px+over) <= foot {
				s.Para(t, image.Pt(c.X, c.TitleY), c.Room, n, px, px+over)
				return
			}
		}
	}
}

// drinkBeside draws a card's names beside its photograph, in the middle of its height.
func (s *sheet) drinkBeside(c application.DrinkCard, at layout.DrinkPlace, under []string, largest int) atlas.Shown {
	const (
		inside, beside, aside      = 10, 24, 14
		least, most, step, underPx = atlas.LeastPx, 3, 42, 32
		up, down                   = 21, 31
	)
	r := at.Box
	x := r.Min.X + at.Beside + beside
	room := r.Max.X - aside - x
	name, px := s.InLines(c.Name, room, largest, least, most)
	rows, tall := []drinkLines{{name, px, step, canvas.SansBold}}, len(name)
	for _, u := range under {
		if u != "" {
			rows = append(rows, drinkLines{s.Broken(u, room, underPx, canvas.Sans), underPx, step, canvas.Sans})
			tall += len(rows[len(rows)-1].of)
		}
	}
	s.stackedLines(rows, image.Pt(x, (r.Min.Y+r.Max.Y)/2-up*tall+down), room, canvas.Start)
	return atlas.Shown{Key: c.Shown, Held: c.Shown != "", Box: image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Min.X+at.Beside, r.Max.Y-inside)}
}

// stackedLines draws lines one under another from a baseline; it answers the next.
func (s *sheet) stackedLines(of []drinkLines, at image.Point, room int, a canvas.Anchor) int {
	for _, l := range of {
		for _, words := range l.of {
			s.Label(words, at, room, l.px, l.in, a)
			at.Y += l.step
		}
	}
	return at.Y
}
