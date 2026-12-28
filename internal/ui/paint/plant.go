package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What a tap on the plant's own pages asks for.
const (
	PlantOpen    atlas.Act = PlantActs + iota // the page of no one thing it opens
	PlantGenus                                // the genus
	PlantOne                                  // the row of the list of species
	PlantThing                                // the place in a list of things: those with a photograph, then the rest
	PlantVariety                              // the variety that comes from the species showing
	PlantLayer                                // the layer of the cherry
	PlantPart                                 // the other part of the plant
	PlantProcess                              // how the bean is made
	PlantTold                                 // where the acts of a page told in words start
	DecafTold    = DecafActs + (PlantTold - PlantActs)
)

// What stands on a page told in words leads on by these acts, from where those of its subject start.
const (
	ToldKin     atlas.Act = iota // what comes from it
	ToldStory                    // the moment
	ToldSee                      // the other way on
	ToldSpecies                  // its species
)

// framed draws a photograph whole at the top of a box, halfway across, with a line round it; it answers
// where that is.
func (p *Painter) framed(s *sheet, key string, box image.Rectangle) image.Rectangle {
	const line = 3
	img, _ := p.photographs.Whole(key, box.Size(), 0)
	if img == nil {
		s.Word(atlas.NoPicture, box)
	} else {
		size := img.Bounds().Size()
		box.Min.X += (box.Dx() - size.X) / 2
		box.Max = box.Min.Add(size)
		s.Middled(img, box)
	}
	s.Outline(box, line, theme.Black)
	return box
}

// plantStrip draws a page's own buttons between the arrows to the things before and after, which are grey
// where there is none, then the one to its article if it has one. A page with neither leads to its sources.
func (s *sheet) plantStrip(own []atlas.Button, article bool, says string, before, after bool) {
	if !article && len(own) == 0 {
		own = []atlas.Button{{Label: worded.FiguresName, Act: atlas.Behind}}
	}
	n := len(own)
	if article {
		n++
	}
	earlier, later, at := s.g.Stepped(n)
	s.Arrow(earlier, -1, before, atlas.Move, -1)
	s.Arrow(later, 1, after, atlas.Move, 1)
	s.Pressed(at, own...)
	if article {
		s.ReadIt(at[len(own)], says)
	}
}

// Plant draws the page the subject opens on (FR-030).
func (p *Painter) Plant(h worded.Head, of application.PlantPage) atlas.Drawn {
	const (
		inside, words               = 14, 136 // of a card: round its photograph, under it
		nameUp, countUp             = 72, 22
		namePx, countPx             = 50, 38
		genusPx, genusDown, toldTop = 60, 56, 124
		air                         = 16
	)
	s, at := p.head(h), p.g.Plant
	shown := make([]atlas.Shown, len(of.Groups))
	for i, g := range of.Groups {
		r := at.Groups[i]
		s.Card(r)
		mid, box := r.Min.X+r.Dx()/2, r.Inset(inside)
		box.Max.Y = r.Max.Y - words
		shown[i] = atlas.Shown{Key: g.Shown, Held: g.Shown != "", Box: box}
		s.Shrunk(g.Name, image.Pt(mid, r.Max.Y-nameUp), box.Dx()-air, canvas.SansBold, canvas.Middle, namePx, atlas.SmallPx)
		s.Shrunk(g.Count, image.Pt(mid, r.Max.Y-countUp), box.Dx()-air, canvas.Sans, canvas.Middle, countPx, atlas.LeastPx)
		s.Spot(r, PlantOpen, int(g.View))
	}
	s.Photographs(p.photographs, false, false, shown...)
	if of.Genus.Name != "" {
		r := at.Genus
		x, room := r.Min.X+inside, r.Dx()-inside
		s.Say(of.Genus.Name, image.Pt(x, r.Min.Y+genusDown), genusPx, canvas.SerifItalic, theme.Black, canvas.Start)
		s.Told(of.Told, 1, atlas.Flow{Beside: atlas.Column{X: x, Room: room, TitleY: r.Min.Y + toldTop}, Foot: r.Max.Y - atlas.LeadTall - air}, atlas.SmallPx, atlas.AxisPx)
		s.Linked(image.Rect(x, r.Max.Y-atlas.LeadTall, r.Max.X, r.Max.Y), "More of "+of.Genus.Name, PlantGenus, 0)
	}
	return s.Finish(h)
}

// listed says which page of a list it is between the buttons to the ones before and after.
func (s *sheet) listed(at atlas.Place) {
	if at.Pages == 1 {
		return
	}
	places := s.g.Along(3)
	mid := places[1].Min.Add(places[1].Size().Div(2))
	s.Label(fmt.Sprintf("%d of %d", at.Page+1, at.Pages), image.Pt(mid.X, mid.Y+screens.LabelDrop(atlas.LongPx)), places[1].Dx(), atlas.LongPx, canvas.SansBold, canvas.Middle)
	s.Pressed([]image.Rectangle{places[0], places[2]},
		atlas.Button{Label: "Previous", Act: atlas.Turn, At: at.Page - 1, Idle: at.Page == 0}, atlas.Button{Label: "Next", Act: atlas.Turn, At: at.Page + 1, Idle: at.Page == at.Pages-1})
}

// PlantSpecies draws a page of the list of species, that of the one chosen where page is less than nought
// (FR-031).
func (p *Painter) PlantSpecies(h worded.Head, of application.SpeciesList, page int) atlas.Drawn {
	const (
		dot, dotIn, dotUp = 13, 16, 12
		in, up            = 46, 2 // of a name from the left and over the middle of its row
		namePx            = 42
		homePx, homeDown  = 32, 34
		moreUp, most      = 18, 2 // what a second line of the home lifts the row
		tagAfter, tagPx   = 24, 32
		tagUp, tagInside  = 5, 24
		noteUp            = 14
	)
	s, at := p.head(h), p.g.Plant.Species
	s.Barred(at.Bar, of.Title)
	place := atlas.PlaceIn(len(of.Rows), len(at.Columns), page, of.Chosen)
	marked := func(x, y int) { s.Disc(float64(x+dotIn), float64(y), dot, theme.Black) }
	for i, row := range of.Rows[place.From:place.To] {
		r := at.Columns[i]
		x, room := r.Min.X+in, r.Dx()-in
		home := s.Broken(row.Home, room, homePx, canvas.Sans)
		mid := r.Min.Y + r.Dy()/2 - moreUp*(len(home)-1)
		if row.HasWords {
			marked(r.Min.X, mid-dotUp)
		}
		left := room
		if row.Trade != "" {
			left -= tagAfter + tagInside + s.WidthOf(row.Trade, tagPx, canvas.SansBold)
		}
		end := s.Shrunk(row.Name, image.Pt(x, mid-up), left, canvas.SerifItalic, canvas.Start, namePx, atlas.LeastPx)
		if row.Trade != "" {
			s.Tag(row.Trade, image.Pt(end+tagAfter, mid-tagUp), tagPx)
		}
		s.Para(row.Home, image.Pt(x, mid+homeDown), room, most, homePx, homeDown)
		s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
		s.Spot(r, PlantOne, place.From+i)
	}
	marked(at.Bar.Min.X, at.FootY-noteUp+up)
	s.Label(of.Foot, image.Pt(at.Bar.Min.X+in, at.FootY), at.Bar.Dx()-in, atlas.AxisPx, canvas.Sans, canvas.Start)
	s.listed(place)
	return s.Finish(h)
}

// nameInTwo draws a bold name about the height at.Y: on one line where that has room for it at all but its
// largest size, else on two.
func (s *sheet) nameInTwo(name string, at image.Point, a canvas.Anchor, room, px int) {
	const smaller, step, mostLines = 4, 44, 2 // from its largest size; from line to line
	lines := []string{name}
	size := s.Fitting(name, room, canvas.SansBold, px, px-smaller)
	if s.WidthOf(name, size, canvas.SansBold) > room {
		lines = s.Broken(name, room, size, canvas.SansBold)
	}
	at.Y += screens.LabelDrop(size) - (len(lines)-1)*step/2
	for _, l := range lines {
		s.Label(l, at, room, size, canvas.SansBold, a)
		at.Y += step
	}
	if len(lines) > mostLines {
		s.Cut = append(s.Cut, name)
	}
}

// PlantThings draws a list of the plant's other things: some with a photograph, the rest by name (FR-032).
func (p *Painter) PlantThings(h worded.Head, of application.PlantList) atlas.Drawn {
	const (
		apart, inside      = 16, 10
		words              = 116 // under a photograph
		nameUp, underUp    = 62, 20
		lineTall, air      = 38, 14
		columnApart        = 40
		tallest            = 130 // a row
		namePx, underPx    = 42, 34
		nameUpBy, lineDown = 4, 36
		onward             = 50 // what the sign of a way on takes
	)
	s, at := p.head(h), p.g.Plant.Things
	y := at.Page.Min.Y
	if n := len(of.Cards); n > 0 {
		cards := atlas.Grid(image.Rect(at.Page.Min.X, y, at.Page.Max.X, y+at.High), n, 1, apart)
		low := 0 // for the line under a name that needs two
		for i, c := range of.Cards {
			if s.WidthOf(c.Under, underPx, canvas.Sans) > cards[i].Dx()-air-air {
				low = lineTall
			}
		}
		shown := make([]atlas.Shown, n)
		for i, c := range of.Cards {
			r := cards[i]
			s.Card(r)
			box := r.Inset(inside)
			box.Max.Y = r.Max.Y - words - low
			shown[i] = atlas.Shown{Key: c.Shown, Held: true, Box: box}
			x, room := r.Min.X+r.Dx()/2, r.Dx()-air-air
			if c.Under == "" {
				s.nameInTwo(c.Name, image.Pt(x, r.Max.Y-words/2), canvas.Middle, room, namePx)
			} else {
				s.Shrunk(c.Name, image.Pt(x, r.Max.Y-nameUp-low), room, canvas.SansBold, canvas.Middle, namePx, atlas.LeastPx)
				for j, l := range s.Broken(c.Under, room, underPx, canvas.Sans) {
					s.Label(l, image.Pt(x, r.Max.Y-underUp-low+j*lineTall), room, underPx, canvas.Sans, canvas.Middle)
				}
			}
			s.Spot(r, PlantThing, i)
		}
		s.Photographs(p.photographs, true, false, shown...)
		y += at.High + apart + apart/4
	}
	if n := len(of.Rows); n > 0 {
		bar := image.Rect(at.Page.Min.X, y, at.Page.Max.X, y+atlas.HeadBar)
		s.Barred(bar, of.Bar)
		across := min(at.Across, n)
		down := (n + across - 1) / across
		rows := image.Rect(at.Page.Min.X, bar.Max.Y, at.Page.Max.X, min(at.Page.Max.Y, bar.Max.Y+down*tallest))
		for i, row := range of.Rows {
			column := atlas.Grid(rows, across, 1, columnApart)[i/down]
			r := atlas.Grid(column, 1, down, 0)[i%down]
			mid, room := r.Min.Y+r.Dy()/2-nameUpBy, r.Dx()-onward
			if row.Under == "" {
				s.nameInTwo(row.Name, image.Pt(r.Min.X, r.Min.Y+r.Dy()/2), canvas.Start, room, namePx)
			} else {
				s.Shrunk(row.Name, image.Pt(r.Min.X, mid), room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
				s.Shrunk(row.Under, image.Pt(r.Min.X, mid+lineDown+nameUpBy), room, canvas.Sans, canvas.Start, underPx, atlas.LeastPx)
			}
			s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
			s.Onward(image.Pt(r.Max.X, r.Min.Y+r.Dy()/2))
			s.Spot(r, PlantThing, len(of.Cards)+i)
		}
	}
	ways := make([]atlas.Button, len(of.Ways))
	for i, w := range of.Ways {
		ways[i] = atlas.Button{Label: w.Name, Act: PlantOpen, At: int(w.View)}
	}
	s.Pressed(s.g.Along(len(ways)), ways...)
	return s.Finish(h)
}
