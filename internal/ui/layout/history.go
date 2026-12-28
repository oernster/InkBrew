package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// History is the pages of the moments, the people and the customs. All is the room of a list on a page
// of its own; Choices are how many stand side by side.
type History struct {
	Times                  HistoryTimes
	All                    image.Rectangle
	People, Customs        HistoryCells
	Choices                int
	Moment, Person, Custom HistoryOne
}

// HistoryTimes is the page the subject opens on: the lines of time, the key under them, the ways to the other
// lists and the moments listed.
type HistoryTimes struct {
	Line  atlas.Dated
	Rows  []image.Rectangle // the whole of each line: its name, its count, then its marks
	Names int               // how wide the names with their counts are
	Key   image.Point       // the baseline under the lines, where the red tick is explained
	Ways  image.Rectangle
	Cells HistoryCells
	First int // how much of a cell its date has
}

// HistoryCells is a list of cards: so many side by side and one over another, which are filled down;
// ByRow has them filled across.
type HistoryCells struct {
	Box          image.Rectangle
	Across, Down int
	Apart        image.Point
	ByRow        bool
}

// Each is how many of them a page has; At is the place of one.
func (c HistoryCells) Each() int { return c.Across * c.Down }

func (c HistoryCells) At(i int) image.Rectangle {
	wide := (c.Box.Dx() - (c.Across-1)*c.Apart.X) / c.Across
	high := (c.Box.Dy() - (c.Down-1)*c.Apart.Y) / c.Down
	column, row := i/c.Down, i%c.Down
	if c.ByRow {
		column, row = i%c.Across, i/c.Across
	}
	return rect(c.Box.Min.X+column*(wide+c.Apart.X), c.Box.Min.Y+row*(high+c.Apart.Y), wide, high)
}

// HistoryOne is the page of one moment, person or custom.
type HistoryOne struct {
	Page  image.Rectangle
	Leads atlas.Leads
	// Photo is the most room that one photograph has, Photos that of more. Over says that the words stand
	// under what has so much room, else beside it.
	Photo, Photos         image.Point
	PhotoOver, PhotosOver bool
	// Side is how wide the list is at the side of the words, 0 for one under them. ByPhoto says that it
	// goes with the photographs where there are any: under them, beside them where the words are under both.
	// Pair is Side where there are more photographs than one, 0 for the same.
	Side, Pair int
	ByPhoto    bool
	// Frame is the tall one round a portrait.
	Frame image.Point
	Px    int // the largest its words may be
}

// HistoryArranged is where the parts of such a page stand. Under says that the list stands under all the rest,
// as wide as List, wherever that ends.
type HistoryArranged struct {
	Photo, Words, List image.Rectangle
	Under              bool
}

// historyApart is between the parts of a page of one thing that stand side by side.
const historyApart = 40

// HistoryOver is between those that stand one over another.
const HistoryOver = 20

// Arrange places so many photographs, the words and a list over foot. tall is how high a list asks to be
// in a width; 0 where there is none.
func (o HistoryOne) Arrange(pictures, foot int, tall func(wide int) int) HistoryArranged {
	all := o.Page
	all.Max.Y = foot
	a := HistoryArranged{Words: all, List: all, Under: true}
	room, over, has := o.Photo, o.PhotoOver, pictures > 0
	if pictures > 1 {
		room, over = o.Photos, o.PhotosOver
		if o.Pair > 0 {
			o.Side = o.Pair
		}
	}
	switch listed := tall(all.Dx()) > 0; {
	case !listed || o.Side == 0 || !has && o.PhotoOver:
	case !has || !o.ByPhoto:
		a.List.Min.X, a.Under = all.Max.X-o.Side, false
		a.Words.Max.X = a.List.Min.X - historyApart
	case over:
		room.X, a.Under = min(room.X, all.Dx()-o.Side-historyApart), false
		a.List = image.Rect(all.Min.X+room.X+historyApart, all.Min.Y, all.Max.X, all.Min.Y+room.Y)
	default:
		a.Under = false
		a.List.Max.X = all.Min.X + room.X
		a.List.Min.Y = foot - tall(room.X)
		room.Y = a.List.Min.Y - HistoryOver - all.Min.Y
	}
	if !has {
		return a
	}
	a.Photo = rect(all.Min.X, all.Min.Y, room.X, min(room.Y, all.Dy()))
	switch {
	case over:
		a.Words.Min.Y = a.Photo.Max.Y + HistoryOver
	default:
		a.Words.Min.X = a.Photo.Max.X + historyApart
		if a.Under && a.Photo.Max.Y == foot {
			a.List.Min.X = a.Words.Min.X
		}
	}
	return a
}

// The page the subject opens on, from the top.
const (
	timesStep, timesTop = 180, 236
	timesKey, timesWays = 36, 60 // under the last line
	timesList           = 84     // from the ways to the list
	timesAfter          = 14     // from the end of a line to the edge
	timesFirst          = 330
)

// timesPage is that page with so many lines, each so high, whose names are so wide, over a list of so
// many cells.
func (g *Geometry) timesPage(lines, each, names, across, down int) HistoryTimes {
	x, w := g.Across()
	foot := timesTop + lines*each
	t := HistoryTimes{
		Names: names, First: timesFirst, Key: image.Pt(x, foot+timesKey), Ways: rect(x, foot+timesWays, w, atlas.LeadTall),
		Line:  atlas.Dated{StepY: timesStep, Box: image.Rect(x+names, timesTop, x+w-timesAfter, foot)},
		Cells: HistoryCells{Box: image.Rect(x, foot+timesWays+timesList, x+w, g.End()), Across: across, Down: down, Apart: image.Pt(historyApart, 0)},
	}
	for i := range lines {
		t.Rows = append(t.Rows, rect(x, timesTop+i*each, w, each))
	}
	return t
}

func (g *Geometry) history() {
	const (
		lines            = 7 // the parts of the world
		wideMany, narrow = 1010, 540
		widePair         = 700
		gap              = 14
	)
	x, w := g.Across()
	page := g.Page(atlas.PageTop)
	page.Max.Y = g.End()
	leads := g.Leads(x, w)
	leads.Beside = g.Wide()
	one := HistoryOne{Page: page, Leads: leads}
	h := History{All: page, Moment: one, Person: one, Custom: one}
	people := HistoryCells{Box: page, Across: 2, Apart: image.Pt(historyApart, 0), ByRow: true}
	customs := HistoryCells{Box: page, Apart: image.Pt(gap, gap)}
	people.Box.Min.Y += atlas.HeadBar
	if g.Wide() {
		const px, side, face, theirs = 42, 640, 450, 840
		many := image.Pt(wideMany, page.Dy())
		h.Times, h.Choices = g.timesPage(lines, 62, 420, 2, 4), 4
		people.Down, customs.Across, customs.Down = 6, 3, 6
		h.Moment.Photo, h.Moment.Photos, h.Moment.Side, h.Moment.ByPhoto, h.Moment.Px = many, many, side, true, 46
		h.Person.Photo, h.Person.Photos, h.Person.Side, h.Person.Px = image.Pt(face, page.Dy()), many, theirs, px
		h.Person.Frame = image.Pt(face, 600)
		h.Custom.Photo, h.Custom.Photos, h.Custom.Px = image.Pt(narrow, page.Dy()), image.Pt(widePair, page.Dy()), px
	} else {
		const px, side, pair, face = 46, 620, 500, 555
		h.Times, h.Choices = g.timesPage(lines, 80, 404, 1, 9), 2
		people.Down, customs.Across, customs.Down = 7, 2, 9
		h.Moment.Photo, h.Moment.Photos, h.Moment.Side, h.Moment.ByPhoto, h.Moment.Px = image.Pt(w, 640), image.Pt(w, 600), side, true, px
		h.Moment.Pair = pair
		h.Moment.PhotoOver, h.Moment.PhotosOver = true, true
		h.Person.Photo, h.Person.Photos, h.Person.Px = image.Pt(face, 800), image.Pt(w, 800), px
		h.Person.Frame, h.Person.Leads.OneRow = image.Pt(face, 740), true
		h.Person.PhotosOver = true
		h.Custom.Photo, h.Custom.Photos, h.Custom.Px = image.Pt(520, 840), image.Pt(w, 580), px
		h.Custom.PhotosOver = true
	}
	h.People, h.Customs = people, customs
	g.History = h
}
