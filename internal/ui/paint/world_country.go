package paint

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// Country draws one country. page is that of the ways to its moments and customs, which are turned
// where there are more than have room; says is what came of asking for its article.
func (p *Painter) Country(h worded.Head, of application.CountryPage, page int, article bool, says string) atlas.Drawn {
	s, g := p.head(h), p.g.World.Country
	if of.Map != nil {
		s.countryMap(g.Map, of)
	}
	s.country(g, of)
	s.waysOn(g.Ways, of.Ways, page)
	own := []atlas.Button{{Label: "Its figures", Act: SeeFigures}}
	if of.Map != nil {
		own = append([]atlas.Button{{Label: "Closer", Act: ZoomMap, At: 1, Idle: !of.Closer}, {Label: "Wider", Act: ZoomMap, At: -1, Idle: !of.Wider}}, own...)
	}
	s.Footed(own, article, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// countryMap draws the country among its neighbours with the numbers of its places on it.
func (s *sheet) countryMap(r image.Rectangle, of application.CountryPage) {
	const leader = 4
	s.Mapped(r, *of.Map, atlas.NearBorder, func(code string) color.RGBA {
		if code == of.Map.Here {
			return theme.Shown
		}
		return theme.White
	})
	s.Spot(r, OpenOnMap, 0)
	for _, m := range of.Marks {
		if dot, at := m.Dot.Add(r.Min), m.At.Add(r.Min); m.Led() {
			s.Line(float64(dot.X), float64(dot.Y), float64(at.X), float64(at.Y), leader, theme.Black)
			s.Disc(float64(dot.X), float64(dot.Y), application.DotRound, theme.Black)
		}
	}
	for _, m := range of.Marks {
		s.placeMark(m.At.Add(r.Min), m.PlaceRow, application.MarkRound)
	}
}

// placeMark draws the number of a place: a disc that is red where coffee grows now and white where
// its source tells of it only in the past, which the key says too.
func (s *sheet) placeMark(at image.Point, of application.PlaceRow, round float64) {
	const edge, px = 4, atlas.LeastPx
	fill := theme.Now
	if of.Past {
		fill = theme.Past
	}
	x, y := float64(at.X), float64(at.Y)
	s.Disc(x, y, round+edge/2, theme.Black)
	s.Disc(x, y, round-edge/2, fill)
	s.Say(strconv.Itoa(of.Number), at.Add(image.Pt(0, screens.LabelDrop(px))), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// tapAPlace is how the numbers are used.
const tapAPlace = "Tap a number to read about that place."

// country draws what stands under the map: the key to the places with the words of one of them, then
// the harvest. A country with no places has its harvest from side to side right under the map, one with
// no map in the place of it and one with no ways on goes down to the foot.
func (s *sheet) country(g layout.Country, of application.CountryPage) {
	const noMapDown, chartOver, keyUnder, px = 46, 60, 60, 40
	chart := g.Harvest
	x, w := s.g.Across()
	if len(of.Places) == 0 {
		chart = image.Rect(x, g.Map.Max.Y+chartOver, x+w, chart.Max.Y)
	}
	if len(of.Ways) == 0 {
		chart.Max.Y = g.Ways[len(g.Ways)-1].Max.Y - keyUnder
	}
	if of.Map == nil {
		chart.Min.Y = g.Map.Min.Y + noMapDown + chartOver + chartOver
		s.Label(of.NoMap, image.Pt(x, g.Map.Min.Y+noMapDown), w, px, canvas.Sans, canvas.Start)
	}
	if len(of.Places) > 0 {
		s.places(g, of)
	}
	s.harvest(chart, of.Harvest)
}

// harvest draws a chart with its title over it and its key under it.
func (s *sheet) harvest(r image.Rectangle, of application.Bars) {
	const over, keyDown, lastPx = 12, 42, atlas.AxisPx
	title := s.Label(of.Title+", tonnes", image.Pt(r.Min.X, r.Min.Y-over), r.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	s.Shrunk(of.Short, image.Pt(r.Max.X, r.Min.Y-over), r.Max.X-title-over, canvas.Sans, canvas.End, lastPx, atlas.LeastPx)
	s.bars(r, of, kindOf(of.Kind))
	s.barKey(image.Pt(r.Min.X, r.Max.Y+keyDown), r.Dx(), of)
}

// places draws the key to the numbers with the words of a place under it. Words that have no room
// there stand in the place of the key, under the name of their own place.
func (s *sheet) places(g layout.Country, of application.CountryPage) {
	const under, readPx, leastPx, labelPx, step = 60, atlas.KeyPx, 34, atlas.AxisPx, 46
	k := s.keyed(g.Key, of.Places, g.Columns)
	told, label := []atlas.Said{{Words: of.Told}}, of.Label
	flow := func(y int) atlas.Flow {
		if label != "" {
			y += step
		}
		return atlas.Flow{Beside: atlas.Column{X: g.Key.X, Room: g.Key.Room, TitleY: y}, Foot: g.Words}
	}
	y := k.foot() + under
	hint := func(y int) {
		s.Label(tapAPlace, image.Pt(g.Key.X, y), g.Key.Room, labelPx, canvas.Sans, canvas.Start)
	}
	switch {
	case of.Told != "" && s.FlowEnd(told, flow(y), leastPx) <= g.Words:
		s.key(k, of.Places)
	case of.Chosen:
		i := slices.IndexFunc(of.Places, func(p application.PlaceRow) bool { return p.On })
		k = s.keyed(g.Key, of.Places[i:i+1], 1)
		s.key(k, of.Places[i:i+1])
		s.Label(label, image.Pt(g.Key.X+g.Key.Room, g.Key.TitleY), g.Key.Room, labelPx, canvas.Sans, canvas.End)
		y, label = k.foot()+step, ""
	default:
		s.key(k, of.Places)
		if y = k.foot() + step; y <= g.Words {
			hint(y)
		}
		return
	}
	if label != "" {
		s.Label(label, image.Pt(g.Key.X, y), g.Key.Room, labelPx, canvas.SansBold, canvas.Start)
	}
	if end := s.Flowed(told, flow(y), readPx, leastPx); end+step <= g.Words {
		hint(end + step)
	}
}

const (
	// mostInAColumn is how many places a column of the key has before there is one more; where there
	// are no more than fewest there is one column.
	mostInAColumn, fewest = 7, 3
	// What stands beside a name in the key: its number before it and a gap after it.
	keyToWords, keyClear = 58, 14
	keyPx, twoLines      = 36, 64 // the size of a name; from row to row where a name has two lines
)

// keyed is a key to some places as it is laid out: its columns, the size of its names and how many
// rows deep it is. Broken says that a name has two lines.
type keyed struct {
	layout.Lines
	widths []int
	px     int
	deep   int
	broken bool
}

func (k keyed) foot() int { return k.Row(k.deep - 1) }

// keyed lays out a key. Its columns are of one width where the longest name has room in it, else each
// is as wide as its own names; what even that has no room for is broken into two lines.
func (s *sheet) keyed(l layout.Lines, of []application.PlaceRow, columns int) keyed {
	switch n := len(of); {
	case n <= fewest:
		columns = 1
	case n > columns*mostInAColumn:
		columns++
	}
	k := s.columned(l, of, columns)
	for k.broken && columns > 1 && s.crowded(k, of) {
		columns--
		k = s.columned(l, of, columns)
	}
	return k
}

// crowded says that a name has more than the two lines there is room for.
func (s *sheet) crowded(k keyed, of []application.PlaceRow) bool {
	const most = 2
	for i, p := range of {
		if len(s.Broken(p.Name, k.widths[i/k.deep]-keyToWords-keyClear, atlas.LeastPx, styleOf(p))) > most {
			return true
		}
	}
	return false
}

// columned is a key in so many columns.
func (s *sheet) columned(l layout.Lines, of []application.PlaceRow, columns int) keyed {
	k := keyed{Lines: l, px: keyPx, deep: (len(of) + columns - 1) / columns}
	measure := func() (all int) {
		k.widths = make([]int, columns)
		for i, p := range of {
			at := i / k.deep
			k.widths[at] = max(k.widths[at], keyToWords+s.WidthOf(p.Name, k.px, styleOf(p))+keyClear)
		}
		for _, w := range k.widths {
			all += w
		}
		return all
	}
	even, all := l.Room/columns, measure()
	if slices.Max(k.widths) <= even {
		k.widths = slices.Repeat([]int{even}, columns)
		return k
	}
	for all > l.Room && k.px > atlas.LeastPx {
		k.px--
		all = measure()
	}
	if all > l.Room {
		k.widths, k.broken, k.Step = shared(l.Room, k.widths), true, twoLines
		return k
	}
	for i := range k.widths {
		k.widths[i] += (l.Room - all) / columns
	}
	return k
}

// shared gives each of some columns what it asks of a room where that is less than its share; the
// others have the rest between them.
func shared(room int, asked []int) []int {
	out := slices.Clone(asked)
	slices.Sort(asked)
	most := 0
	for i, w := range asked {
		most = room / (len(asked) - i)
		if w > most {
			break
		}
		room -= w
	}
	for i := range out {
		out[i] = min(out[i], most)
	}
	return out
}

// styleOf is how a name in the key is written: the one whose words are shown is bold.
func styleOf(p application.PlaceRow) canvas.Style {
	if p.On {
		return canvas.SansBold
	}
	return canvas.Sans
}

// key draws the places by their numbers, down one column and then the next.
func (s *sheet) key(k keyed, of []application.PlaceRow) {
	const round, inside, up, under = 21, 24, 12, 12
	left := k.X
	for i, p := range of {
		if i > 0 && i%k.deep == 0 {
			left += k.widths[i/k.deep-1]
		}
		wide := k.widths[i/k.deep]
		at := image.Pt(left, k.Row(i%k.deep))
		s.placeMark(at.Add(image.Pt(inside, -up)), p, round)
		style := styleOf(p)
		words := wide - keyToWords - keyClear
		if k.broken {
			s.InTwo(p.Name, at.Add(image.Pt(keyToWords, -up)), words, k.px, style, canvas.Start)
		} else {
			s.Label(p.Name, at.Add(image.Pt(keyToWords, 0)), words, k.px, style, canvas.Start)
		}
		s.Spot(image.Rect(at.X, at.Y-keyPx, at.X+wide-keyClear, at.Y+under), SeePlace, p.Number-1)
	}
}

// waysOn draws the ways to moments and customs. Where there are more than places for them, the last
// place turns to the next of them.
func (s *sheet) waysOn(at []image.Rectangle, of []application.Way, page int) {
	each := len(at)
	if len(of) > each {
		each--
	}
	in := atlas.PlaceIn(len(of), each, max(0, page), 0)
	for i, w := range of[in.From:in.To] {
		s.Linked(at[i], w.Words, SeeStory, in.From+i)
	}
	if in.Pages > 1 {
		s.Choice(at[len(at)-1], fmt.Sprintf("More: %d of %d", in.Page+1, in.Pages), false, atlas.Turn, (in.Page+1)%in.Pages)
	}
}
