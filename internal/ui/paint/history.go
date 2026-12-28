package paint

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// What the pages of this subject ask for; the comment says what a Spot's At is.
const (
	OpenHistory   = HistoryActs + iota // the application.HistoryView of the page
	ChooseLine                         // the place of the line of time
	ChooseListed                       // the place of the choice
	OpenMoment                         // the place of the moment among all
	OpenPerson                         // the place in the list
	OpenCustom                         // the place in the list
	FollowHistory                      // the place of the way on
)

// The buttons to the lists of this subject.
var (
	throughTime = atlas.Button{Label: "Through time", Act: OpenHistory, At: int(application.ThroughTime)}
	toPeople    = atlas.Button{Label: "People", Act: OpenHistory, At: int(application.AllPeople)}
	toCustoms   = atlas.Button{Label: "Customs", Act: OpenHistory, At: int(application.AllCustoms)}
	toLegends   = atlas.Button{Label: "Legends", Act: OpenHistory, At: int(application.TheLegends)}
)

// History draws a line of time for each part of the world over a page of the moments; a page less than
// nought is the one that has the moment last looked at (FR-066).
func (p *Painter) History(h worded.Head, of application.HistoryPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.History.Times
	place := atlas.PlaceIn(len(of.Rows), at.Cells.Each(), page, of.Chosen)
	place.Onward = "Later"
	listed := of.Rows[place.From:place.To]

	s.Paced(at.Line, of.Pace)
	s.yearsBetween(at.Line, of.Times)
	s.timesKey(at.Line.StepY)
	for i, l := range of.Lines {
		var on []int
		for _, r := range listed {
			if r.Line == i {
				on = append(on, r.Year)
			}
		}
		s.timeLine(at.Rows[i], l)
		mid := at.Rows[i].Min.Y + at.Rows[i].Dy()/2
		s.Fill(image.Rect(at.Line.Box.Min.X, mid-timeAxis/2, at.Line.Box.Max.X, mid+timeAxis/2), theme.Black)
		s.timeMarksOn(at.Line, of.Pace.At, at.Rows[i], timeMarks(l.Years, on))
		s.Spot(at.Rows[i], ChooseLine, i)
	}
	last := at.Rows[len(of.Lines)-1]
	s.Fill(image.Rect(last.Min.X, last.Max.Y, last.Max.X, last.Max.Y+timeRule), theme.Black)
	tick := image.Rect(at.Key.X, at.Key.Y-timeKeyUp, at.Key.X+timeTickWide, at.Key.Y+timeKeyUnder)
	s.Fill(tick, theme.Dated)
	s.Outline(tick, timeRule, theme.Black)
	s.Label("one moment; a number stands for that many with no room beside one another", image.Pt(tick.Max.X+timeKeyUnder+timeKeyUnder, at.Key.Y), last.Dx(), atlas.LeastPx, canvas.Sans, canvas.Start)

	ways := []atlas.Button{toPeople, toCustoms, toLegends}
	ways[0].Label = fmt.Sprintf("People: %d", of.People)
	ways[1].Label = fmt.Sprintf("Customs: %d", of.Customs)
	ways[2].Label = fmt.Sprintf("Legends, which have no date: %d", of.Legends)
	for i, box := range s.byTheirNames(at.Ways, ways) {
		s.Linked(box, ways[i].Label, ways[i].Act, ways[i].At)
	}
	for i, r := range listed {
		cell := at.Cells.At(i)
		s.Happened(cell, r, at.First, OpenMoment)
		if i%at.Cells.Down < at.Cells.Down-1 {
			s.Ruled(cell.Min.X, cell.Max.X, cell.Max.Y)
		}
	}
	sort := "By sort"
	if of.Sort != "" {
		sort = text.Capital(of.Sort)
	}
	s.Turning(place, atlas.Button{Label: "By place", Act: OpenHistory, At: int(application.ChooseAPlace), On: of.Place != ""}, atlas.Button{Label: sort, Act: OpenHistory, At: int(application.ChooseASort), On: of.Sort != ""})
	return s.Controls(h, atlas.Contents, atlas.Control{Label: toPeople.Label, Act: toPeople.Act, At: toPeople.At})
}

// FirstListed is the place among all the moments of the first on a page of the list.
func (p *Painter) FirstListed(of application.HistoryPage, page int) int {
	return of.Rows[atlas.PlaceIn(len(of.Rows), p.g.History.Times.Cells.Each(), page, of.Chosen).From].At
}

// yearsBetween writes the round years that stand within a pace, where they have room.
func (s *sheet) yearsBetween(line atlas.Dated, of worded.Times) {
	const every, round, air, up = 50, 100, 150, 14 // round is every how many a pace of long steps has; air is what the last year needs at the end
	x := func(year int) int { return line.Box.Min.X + int(of.Pace.At(year)*float64(line.Box.Dx())) }
	for i, part := range of.Pace {
		step := every
		if i < len(of.Pace)-1 {
			step = round
		}
		if part.Step >= step {
			continue
		}
		for v := part.From + step; v < part.To && x(v)+air < line.Box.Max.X; v += step {
			s.Label(strconv.Itoa(v), image.Pt(x(v), line.Box.Min.Y-up), every+every, atlas.LeastPx, canvas.SansBold, canvas.Middle)
		}
	}
}

// timesKey says over the names what a yellow mark is and what the numbers beside the names count.
func (s *sheet) timesKey(stepY int) {
	const side, up, apart, down, edge = 30, 24, 10, 42, 2
	at := s.g.History.Times
	x, y := at.Rows[0].Min.X, stepY+down
	box := image.Rect(x, y-up, x+side, y-up+side)
	s.Fill(box, theme.Listed)
	s.Outline(box, edge, theme.Black)
	s.Label("One step is", image.Pt(x, stepY), at.Names, atlas.LeastPx, canvas.Sans, canvas.Start)
	s.Label("listed", image.Pt(box.Max.X+apart, y), at.Names/2, atlas.LeastPx, canvas.Sans, canvas.Start)
	s.Label("moments", image.Pt(x+at.Names-timeNamesAir, y), at.Names/2, atlas.LeastPx, canvas.Sans, canvas.End)
}

// The names of the lines of time: the rule over each and what is free before the marks.
const (
	timeRule      = 2
	timeNamesAir  = 24
	timeCountRoom = 48
	timeAxis      = 4 // the line that the marks stand on
	timeKeyUp     = 24
	timeKeyUnder  = 6
)

// timeLine draws the name of a line of time with how many moments stand on it; one that is chosen is
// white on black.
func (s *sheet) timeLine(r image.Rectangle, l worded.TimeLine) {
	const px, inside = 38, 6
	names := image.Rect(r.Min.X, r.Min.Y, r.Min.X+s.g.History.Times.Names-timeNamesAir/2, r.Max.Y)
	s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+timeRule), theme.Black)
	ink := theme.Black
	if l.On {
		s.Fill(names, theme.Black)
		ink = theme.White
	}
	mid, room := r.Min.Y+r.Dy()/2, names.Dx()-timeCountRoom-inside-inside
	size := s.Fitting(l.Name, room, canvas.SansBold, px, atlas.LeastPx)
	lines := s.Broken(l.Name, room, size, canvas.SansBold)
	for i, line := range lines {
		if s.WidthOf(line, size, canvas.SansBold) > room || len(lines)*atlas.LeastPx > r.Dy() {
			s.Cut = append(s.Cut, l.Name)
		}
		s.Say(line, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(size)+(i+i+1-len(lines))*atlas.LeastPx/2), size, canvas.SansBold, ink, canvas.Start)
	}
	s.Say(strconv.Itoa(len(l.Years)), image.Pt(names.Max.X-inside, mid+screens.LabelDrop(atlas.AxisPx)), atlas.AxisPx, canvas.Sans, ink, canvas.End)
}

// timeMark is a tick on a line of time or a box for the many that have no room beside one another. Its
// place is the mean of theirs.
type timeMark struct {
	years  []int
	listed bool
}

// timeMarks are the moments of a line in order, each a mark of its own: listed has the years of those on
// the page.
func timeMarks(years, listed []int) (out []timeMark) {
	left := slices.Clone(listed)
	for _, v := range slices.Sorted(slices.Values(years)) {
		m := timeMark{years: []int{v}}
		if i := slices.Index(left, v); i >= 0 {
			m.listed, left = true, slices.Delete(left, i, i+1)
		}
		out = append(out, m)
	}
	return out
}

// The sizes of the marks.
const (
	timeTickWide              = 13
	timeBoxAside, timeDigitPx = 26, 19 // a box is as wide as its number asks
	timeMarksApart            = 5
)

func (m timeMark) wide() float64 {
	if len(m.years) == 1 {
		return timeTickWide
	}
	return float64(timeBoxAside + timeDigitPx*len(strconv.Itoa(len(m.years))))
}

// placed is where the middle of a mark stands on a line from one end to another.
func (m timeMark) placed(from, to float64, at func(year int) float64) float64 {
	all := 0.
	for _, v := range m.years {
		all += from + at(v)*(to-from)
	}
	half := m.wide() / 2
	return max(from+half, min(all/float64(len(m.years)), to-half))
}

// gatheredMarks are marks of which none stands on the next: those with no room are one.
func gatheredMarks(of []timeMark, from, to float64, at func(year int) float64) []timeMark {
	for i := 1; i < len(of); {
		a, b := of[i-1], of[i]
		if b.placed(from, to, at)-a.placed(from, to, at) >= (a.wide()+b.wide())/2+timeMarksApart {
			i++
			continue
		}
		of[i-1] = timeMark{years: append(a.years, b.years...), listed: a.listed || b.listed}
		of = slices.Delete(of, i, i+1)
		i = max(1, i-1) // it may now reach the one before
	}
	return of
}

// timeMarksOn draws the moments of a line of time: one that is listed is yellow and taller.
func (s *sheet) timeMarksOn(line atlas.Dated, at func(year int) float64, row image.Rectangle, of []timeMark) {
	const (
		free, taller     = 11, 7 // from a tick to the edge of its row; less for one that is listed
		boxTall, most    = 42, 50
		thin, edge, over = 2, 4, 6 // over is what the last may stand past the end
	)
	from, to, mid := float64(line.Box.Min.X), float64(line.Box.Max.X+over), row.Min.Y+row.Dy()/2
	for _, m := range gatheredMarks(of, from, to, at) {
		x, half := m.placed(from, to, at), m.wide()/2
		many, up, ground, border := len(m.years) > 1, row.Dy()/2-free, theme.Dated, thin
		if many {
			up, ground, border = boxTall/2, theme.White, edge
		}
		if m.listed {
			up, ground = min(up+taller, row.Dy()/2-edge), theme.Listed
			if many {
				up = most / 2
			}
		}
		box := image.Rect(int(math.Round(x-half)), mid-up, int(math.Round(x+half)), mid+up)
		s.Fill(box, ground)
		s.Outline(box, border, theme.Black)
		if many {
			s.Label(strconv.Itoa(len(m.years)), image.Pt((box.Min.X+box.Max.X)/2, mid+screens.LabelDrop(atlas.LeastPx)), box.Dx()-edge-edge, atlas.LeastPx, canvas.SansBold, canvas.Middle)
		}
	}
}

// byTheirNames shares a row among buttons by how wide their names are.
func (s *sheet) byTheirNames(r image.Rectangle, of []atlas.Button) (out []image.Rectangle) {
	const beside, apart = 90, 16 // what a button takes beside its name
	all := 0
	for _, b := range of {
		all += s.WidthOf(b.Label, atlas.KeyPx, canvas.Sans) + beside
	}
	x, free := r.Min.X, r.Dx()-(len(of)-1)*apart
	for i, b := range of {
		end := x + (s.WidthOf(b.Label, atlas.KeyPx, canvas.Sans)+beside)*free/all
		if i == len(of)-1 {
			end = r.Max.X
		}
		out = append(out, image.Rect(x, r.Min.Y, end, r.Max.Y))
		x = end + apart
	}
	return out
}

// HistoryChoices draws what the list of the moments may be of alone.
func (p *Painter) HistoryChoices(h worded.Head, of application.HistoryChoices) atlas.Drawn {
	s, all, across := p.head(h), p.g.History.All, p.g.History.Choices
	s.Options(of.Title, atlas.OptionsFrom(all.Min.X, all.Min.Y, all.Dx(), across, (len(of.Of)+across-1)/across), of.Of, ChooseListed)
	other := atlas.Button{Label: "By sort", Act: OpenHistory, At: int(application.ChooseASort)}
	if of.Sorts {
		other = atlas.Button{Label: "By place", Act: OpenHistory, At: int(application.ChooseAPlace)}
	}
	s.Pressed(s.g.Along(2), throughTime, other)
	return s.Finish(h)
}
