package paint

import (
	"image"
	"slices"
	"strings"

	charted "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// Study draws one study's values of one basis on one scale (FR-057): a named bar for each, else upright bars
// with one marked where there are too many to name.
func (p *Painter) Study(h charted.Head, of application.StudyPage) atlas.Drawn {
	const sortPx, titlePx = atlas.KeyPx, atlas.SmallPx
	s, at := p.head(h), p.g.Caffeine
	c := at.Study.Chart
	if of.Many {
		c = at.Many.Chart
	}
	s.Label(of.Sort, image.Pt(c.X+c.Room, c.TitleY), c.Room, sortPx, canvas.SerifItalic, canvas.End)
	s.Shrunk(of.Title, image.Pt(c.X, c.TitleY), c.Room-s.WidthOf(of.Sort, sortPx, canvas.SerifItalic)-sortPx, canvas.SansBold, canvas.Start, titlePx, atlas.AxisPx)
	if of.Many {
		s.manyBars(of, at.Many)
	} else {
		s.studyAndShared(of, at.Study)
	}
	s.ends(of.Before, of.After, studyWays(of)...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// studyWays are the buttons of a study: the other sizes of cup it measured or how much a cup holds, the
// marked value of many and the list.
func studyWays(of application.StudyPage) (out []atlas.Button) {
	for i, b := range of.Bases {
		out = append(out, atlas.Button{Label: b, Act: SeeBasis, At: i, On: i == of.Basis})
	}
	if of.Many {
		out = append(out, atlas.Button{Label: "This value", Act: SeeMarked}, atlas.Button{Label: "Most first", Act: SeeMostFirst, On: of.MostFirst})
	}
	if of.ToAmount {
		out = append(out, atlas.Button{Label: "The amount in a cup", Act: SeeAmount})
	}
	return append(out, atlas.Button{Label: "All studies", Act: SeeStudies})
}

// studyAndShared draws the bars with what all of them share. That stands beside them where the page is wide,
// its words under the bars where they have more room there.
func (s *sheet) studyAndShared(of application.StudyPage, at layout.Study) {
	const (
		title     = "What all of them share"
		under     = 72 // the end of the bars to what stands under them
		clear     = 24 // more for words alone, which have no bar over them
		step, px  = 60, 37
		firstDown = atlas.HeadBar + 48
	)
	end, c := s.studyBars(of, at)+under, at.Shared
	beside := c.TitleY > 0
	if !beside {
		c.TitleY = end
	}
	s.Barred(screens.Rect(c.X, c.TitleY, c.Room, atlas.HeadBar), title)
	c.TitleY += firstDown
	if !beside {
		s.halvesAndSaid(of.Shared, of.Words, c, step, px)
		return
	}
	rows, words := s.toWords(of.Shared, of.Words, c.Room)
	below := atlas.Column{X: at.Chart.X, Room: at.Chart.Room, TitleY: end + clear}
	if _, fits := s.setUnder(rows, words, c.Room, c.TitleY, px, 0); fits || below.TitleY+s.tallOf(paragraphs(words), below.Room) > s.g.End() {
		s.factsAndWords(of.Shared, of.Words, c, step, px, atlas.AsidePx, 0, nil)
		return
	}
	s.Rows(rows, c, c.TitleY, step, s.g.End(), px)
	s.wordsIn(paragraphs(words), below, atlas.AsidePx)
}

// barRooms are the rooms beside the bars of a study: for what a group shares, for a name of each bar, 0 where
// it stands on the bar, for the value after it.
type barRooms struct{ group, name, value int }

// The rooms at both ends of the bars, wide where the names need it.
const (
	namesRoom, namesWide = 390, 560
	groupRoom, nameRoom  = 250, 310 // where the names of a group's bars stand beside them
	valueRoom            = 230
	namesAside           = 16
)

func (s *sheet) roomsOf(of application.StudyPage, c atlas.Column) barRooms {
	r := barRooms{value: valueRoom}
	for _, b := range of.Bars {
		r.value = max(r.value, s.WidthOf(b.Value, atlas.KeyPx, canvas.SansBold)+namesAside)
	}
	if of.Bars[0].Group == "" {
		r.name = namesRoom
		if slices.ContainsFunc(of.Bars, func(b application.StudyBar) bool {
			return s.WidthOf(b.Name, atlas.AxisPx, canvas.SansBold) > namesRoom-namesAside
		}) {
			r.name = namesWide
		}
		return r
	}
	r.group = namesRoom
	on := r.scales(of, c, 1)
	for _, b := range of.Bars {
		if left, wide := s.plate(on, b); left+wide > on.Box.Max.X {
			r.group, r.name = groupRoom, nameRoom
		}
	}
	return r
}

// scales are where the values of a study stand between those rooms, so tall.
func (r barRooms) scales(of application.StudyPage, c atlas.Column, tall int) atlas.Scales {
	const down = 22 // under the title
	return atlas.Scales{Box: screens.Rect(c.X+r.group+r.name, c.TitleY+down, c.Room-r.group-r.name-r.value, tall), Across: of.Scale, Up: charted.Scale{To: 1}}
}

// studyBars draws a bar for each value with its name; it answers where they end.
func (s *sheet) studyBars(of application.StudyPage, at layout.Study) int {
	const (
		most, apart     = 980, 14 // how tall the bars may be; between two groups
		grid, labelDown = 2, 40
		valueDown       = 13
	)
	n, groups := len(of.Bars), 1
	last := func(i int) bool { return i == n-1 || of.Bars[i].Group != of.Bars[i+1].Group }
	for i := range n - 1 {
		if last(i) {
			groups++
		}
	}
	rooms := s.roomsOf(of, at.Chart)
	tall := min(at.Tallest, (most-apart*(groups-1))/n)
	on := rooms.scales(of, at.Chart, tall*n+apart*groups)
	for i, m := range of.Scale.Marks {
		x := int(on.To([2]float64{m.At})[0])
		s.Fill(image.Rect(x-grid/2, on.Box.Min.Y, x+grid/2, on.Box.Max.Y), theme.Rule)
		if i%2 == 0 {
			s.Say(m.Label, image.Pt(x, on.Box.Max.Y+labelDown), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	x, y := at.Chart.X, on.Box.Min.Y
	from := y
	for i, b := range of.Bars {
		r := screens.Rect(x, y, at.Chart.Room, tall)
		s.studyBar(on, r, b, rooms.name > 0)
		if rooms.name > 0 {
			s.barNamed(b.Name, screens.Rect(x+rooms.group, y, rooms.name-namesAside, tall))
		}
		s.Label(b.Value, image.Pt(r.Max.X, y+tall/2+valueDown), rooms.value, atlas.KeyPx, canvas.SansBold, canvas.End)
		s.Spot(r, SeeValue, i)
		y += tall
		if last(i) {
			if b.Group != "" {
				s.barNamed(b.Group, image.Rect(x, from, x+rooms.group-namesAside, y))
			}
			y += apart
			from = y
		}
	}
	return on.Box.Max.Y
}

// barNamed draws a bold name about the middle of r, as large as it may be: on one line, with a line for each of
// its two parts, else on as many as r is tall enough for.
func (s *sheet) barNamed(name string, r image.Rectangle) {
	const between, over, comma, slash = 2, 6, ", ", "/" // over is how much taller than r they may be
	fits := func(px int, lines []string) bool {
		return len(lines)*(px+between)-between <= r.Dy()+over && !slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, px, canvas.SansBold) > r.Dx() })
	}
	draw := func(px int, lines []string) {
		y := (r.Min.Y+r.Max.Y)/2 + screens.LabelDrop(px) - (len(lines)-1)*(px+between)/2
		for i, l := range lines {
			s.Label(l, image.Pt(r.Min.X, y+i*(px+between)), r.Dx(), px, canvas.SansBold, canvas.Start)
		}
	}
	first, second, two := strings.Cut(name, comma)
	broken := []string{name}
	for px := atlas.KeyPx; px >= atlas.LeastPx; px-- {
		if fits(px, []string{name}) {
			draw(px, []string{name})
			return
		}
		if parts := []string{first + strings.TrimSpace(comma), second}; two && fits(px, parts) {
			draw(px, parts)
			return
		}
		broken = s.Broken(strings.ReplaceAll(name, slash, slash+" "), r.Dx(), px, canvas.SansBold)
		for i := range broken {
			broken[i] = strings.ReplaceAll(broken[i], slash+" ", slash)
		}
		if fits(px, broken) {
			draw(px, broken)
			return
		}
	}
	s.Cut = append(s.Cut, name)
	draw(atlas.LeastPx, broken)
}

// The white plate on a bar that its name stands on.
const (
	plateIn, plateTall = 10, 44
	plateInside        = 8
)

// plate is where a bar's name stands on it: at its start, past its spread where the bar is too short for that.
func (s *sheet) plate(on atlas.Scales, b application.StudyBar) (left, wide int) {
	const past = 14
	x := func(v float64) int { return int(on.To([2]float64{v})[0]) }
	wide = s.WidthOf(b.Name, atlas.AxisPx, canvas.SansBold) + plateInside + plateInside
	if left = on.Box.Min.X + plateIn; left+wide+past > x(b.Low) {
		left = x(b.High) + past
	}
	return left, wide
}

// studyBar draws a bar in its row with its spread, its name on it unless that stands beside.
func (s *sheet) studyBar(on atlas.Scales, r image.Rectangle, b application.StudyBar, beside bool) {
	const (
		inset, edge = 9, 4
		nameDown    = 12
		most        = 60 // half of the thickest bar
		line, end   = 6, 5
		cap         = 14
	)
	mid := (r.Min.Y + r.Max.Y) / 2
	half := min(r.Dy()/2-inset, most)
	x := func(v float64) float64 { return on.To([2]float64{v})[0] }
	s.filledBox(image.Rect(on.Box.Min.X, mid-half, max(int(x(b.At)), on.Box.Min.X+edge), mid+half), sideFill[b.Fill], edge)
	if !beside {
		left, wide := s.plate(on, b)
		s.Fill(screens.Rect(left, mid-plateTall/2, wide, plateTall), theme.White)
		s.Label(b.Name, image.Pt(left+plateInside, mid+nameDown), wide, atlas.AxisPx, canvas.SansBold, canvas.Start)
	}
	if b.High == b.Low {
		return
	}
	low, high, y := x(b.Low), x(b.High), float64(mid)
	s.Line(low, y, high, y, line, theme.Black)
	for _, at := range []float64{low, high} {
		s.Line(at, y-cap, at, y+cap, end, theme.Black)
	}
}
