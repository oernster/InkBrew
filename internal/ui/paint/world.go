package paint

import (
	"fmt"
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// What a tap on a page of the countries asks for.
const (
	StepYear    = WorldActs + iota // by At
	ZoomMap                        // by At
	OpenOnMap                      // the country at the tap on the map that moves
	OpenOnAbove                    // the one on that of the whole world
	SeeCountries
	SortCountries // by At
	SeeCountry    // the one in the line At
	SeeLargest    // the one of the largest harvests At
	SeePlace      // the words of the place At in the key
	SeeStory      // the moment or the custom At
	SeeFigures
	SeeAllFigures
	SeeMap
)

// The patterns that tell the steps of the harvest apart without their hues; none for the largest.
var harvested = []cutaway.Pattern{"dots", "up", "grid", "level", ""}

// falling is the pattern of a harvest that is not known and slanting that of a bar that is not
// official.
const (
	falling  cutaway.Pattern = "down"
	slanting cutaway.Pattern = "up"
	ground                   = 1.0 // the grain of a pattern on a page
)

// texture is the colour a pattern has at a pixel.
type texture func(x, y float64) color.RGBA

// textures are what the flat colours of a map become once it is drawn.
var textures = func() map[color.RGBA]texture {
	of := map[color.RGBA]texture{theme.Unknown: atlas.Patterned(theme.White, falling, ground)}
	for i, pattern := range harvested {
		if pattern != "" {
			of[theme.Harvests[i]] = atlas.Patterned(theme.Harvests[i], pattern, ground)
		}
	}
	return of
}()

// flat is the colour of what a country has on the map before it has its pattern.
func flat(step int) color.RGBA {
	switch step {
	case application.NoHarvest:
		return theme.White
	case application.NotKnownAt:
		return theme.Unknown
	}
	return theme.Harvests[step]
}

// harvestMap draws the countries by their harvest with their patterns.
func (s *sheet) harvestMap(r image.Rectangle, of worded.MapChart, steps map[string]int, border float32) {
	s.Mapped(r, of, border, func(code string) color.RGBA {
		if step, there := steps[code]; there {
			return flat(step)
		}
		return theme.White
	})
	img := s.Img
	s.Shared(r, func(c canvas.Canvas) {
		c.Paint(r, func(x, y float64) (color.RGBA, bool) {
			if of := textures[img.RGBAAt(int(x), int(y))]; of != nil {
				return of(x, y), true
			}
			return theme.White, false
		})
	})
}

// overMap writes on a map, clear of its lines.
func (s *sheet) overMap(words string, r image.Rectangle) {
	const aside, up, px = 30, 26, 36
	s.Haloed(words, image.Pt(r.Min.X+aside, r.Max.Y-up), px, canvas.SansBold, canvas.Start)
}

// MapRoom is the room a page has for its map.
func (p *Painter) MapRoom(v application.WorldView) application.MapRoom {
	if v == application.OneCountry {
		return application.MapRoom{Map: p.g.World.Country.Map.Size()}
	}
	return application.MapRoom{Map: p.g.World.Harvests.Map.Size(), Above: p.g.World.Harvests.Above.Size()}
}

// World draws the map of a year's harvests.
func (p *Painter) World(h worded.Head, of application.WorldPage) atlas.Drawn {
	const (
		totalPx, underPx, tapPx       = 54, atlas.AxisPx, 36
		totalDown, underDown, tapDown = 58, 112, 178
		keyPx                         = 36
	)
	s, g := p.head(h), p.g.World.Harvests
	whole, on := g.Map, of.Map
	if of.Above != nil {
		whole, on = g.Above, *of.Above
		s.harvestMap(g.Map, of.Map, of.Steps, atlas.NearBorder)
		s.overMap(of.Named, g.Map)
	}
	s.harvestMap(whole, on, of.Steps, atlas.FarBorder)
	if of.Above != nil {
		s.Part(whole, on, *of.Part)
		s.Spot(whole, OpenOnAbove, 0)
	}
	s.Spot(g.Map, OpenOnMap, 0)
	if of.Apart != "" {
		s.overMap(of.Apart, whole)
	}

	s.Stepper(g.Year, of.Year, atlas.Asks{Act: StepYear, At: -1}, atlas.Asks{Act: StepYear, At: 1})
	line := func(words string, down, px int, st canvas.Style) {
		s.Label(words, image.Pt(g.Total.X, g.Total.TitleY+down), g.Total.Room, px, st, canvas.Start)
	}
	line("The world's harvest", 0, atlas.KeyPx, canvas.Sans)
	line(of.Harvest, totalDown, totalPx, canvas.SansBold)
	line("of green coffee, by FAO's own total", underDown, underPx, canvas.Sans)
	line("Tap a country to open it.", tapDown, tapPx, canvas.Sans)

	for i, k := range of.Key {
		s.keyRow(g.Key, i, k, keyPx)
	}
	if g.Rule > 0 {
		x, w := p.g.Across()
		s.Ruled(x, x+w, g.Rule)
	}
	s.Label("The largest harvests", image.Pt(g.Heading.X, g.Heading.TitleY), g.Heading.Room, atlas.KeyPx, canvas.SansBold, canvas.Start)
	for i, c := range g.Largest[:min(len(g.Largest), len(of.Largest))] {
		s.largest(c, of.Largest[i], i, keyPx)
	}
	s.Pressed(p.g.Along(3), atlas.Button{Label: "Closer", Act: ZoomMap, At: 1, Idle: !of.Closer}, atlas.Button{Label: "Wider", Act: ZoomMap, At: -1, Idle: !of.Wider}, atlas.Button{Label: "The list", Act: SeeCountries})
	return s.Finish(h)
}

// keyRow draws a line of the map's key.
func (s *sheet) keyRow(l layout.Lines, i int, k application.KeyRow, px int) {
	const wide, tall, up, edge, toWords, forCount = 62, 40, 33, 3, 80, 70
	y := l.Row(i)
	box := screens.Rect(l.X, y-up, wide, tall)
	s.Panel(box, 0, edge, flat(k.Step), theme.Black)
	if of := textures[flat(k.Step)]; of != nil {
		s.Paint(box.Inset(edge), func(x, y float64) (color.RGBA, bool) { return of(x, y), true })
	}
	s.Label(k.Words, image.Pt(l.X+toWords, y), l.Room-toWords-forCount, px, canvas.Sans, canvas.Start)
	s.Say(k.Count, image.Pt(l.X+l.Room, y), px, canvas.SansBold, theme.Black, canvas.End)
}

// largest draws a country with its harvest, which a tap opens.
func (s *sheet) largest(c atlas.Column, of application.HarvestRow, i, px int) {
	const forValue, up, under = 260, 36, 12
	s.Shrunk(of.Name, image.Pt(c.X, c.TitleY), c.Room-forValue, canvas.Sans, canvas.Start, px, atlas.LeastPx)
	s.Say(of.Harvest, image.Pt(c.X+c.Room, c.TitleY), px, canvas.SansBold, theme.Black, canvas.End)
	s.Spot(image.Rect(c.X, c.TitleY-up, c.X+c.Room, c.TitleY+under), SeeLargest, i)
}

// Countries draws a page of the list (FR-024).
func (p *Painter) Countries(h worded.Head, of application.CountriesPage, page int) atlas.Drawn {
	const (
		sortPx, headPx, unitPx = 42, 36, atlas.AxisPx
		headUp, apart          = 14, 14
		line                   = 4
	)
	s, g := p.head(h), p.g.World.Countries
	s.Stepper(g.Year, of.Year, atlas.Asks{Act: StepYear, At: -1}, atlas.Asks{Act: StepYear, At: 1})
	s.Label("Sort by", image.Pt(g.Sort.X, g.Sort.TitleY), g.Sort.Room, sortPx, canvas.Sans, canvas.Start)
	for i, o := range of.Sorts {
		s.Choice(g.Sorts[i], o.Name, o.On, SortCountries, o.At)
	}
	x, w := p.g.Across()
	each := (w - g.Name) / len(of.Heads)
	end := func(i int) int { return x + g.Name + each*(i+1) }
	for i, head := range of.Heads {
		wide := s.WidthOf(head.Unit, unitPx, canvas.Sans)
		s.Say(head.Unit, image.Pt(end(i), g.Top-headUp), unitPx, canvas.Sans, theme.Black, canvas.End)
		s.Label(head.Name, image.Pt(end(i)-wide-apart, g.Top-headUp), each-wide-apart, headPx, canvas.SansBold, canvas.End)
	}
	s.Fill(image.Rect(x, g.Top-line/2, x+w, g.Top+line/2), theme.Black)
	at := atlas.PlaceIn(len(of.Rows), g.Rows, page, 0)
	for i, r := range of.Rows[at.From:at.To] {
		box := image.Rect(x, g.Top+(p.g.End()-g.Top)*i/g.Rows, x+w, g.Top+(p.g.End()-g.Top)*(i+1)/g.Rows)
		s.countryRow(box, r, g.Name, end)
		s.Spot(box, SeeCountry, at.From+i)
	}
	s.turned(at)
	return s.Finish(h)
}

// countryRow draws a line of the list with what stands under its name and under each figure.
func (s *sheet) countryRow(box image.Rectangle, r application.CountryRow, name int, end func(int) int) {
	const px, underPx, down, up, under, clear = 42, atlas.LeastPx, 15, 20, 33, 20
	mid := box.Min.Y + box.Dy()/2
	raised := func(under string) int {
		if under != "" {
			return mid + down - up
		}
		return mid + down
	}
	if s.WidthOf(r.Name, atlas.LeastPx, canvas.SansBold) > name-clear && r.Under == "" {
		s.InTwo(r.Name, image.Pt(box.Min.X, mid), name-clear, px, canvas.SansBold, canvas.Start)
	} else {
		s.Shrunk(r.Name, image.Pt(box.Min.X, raised(r.Under)), name-clear, canvas.SansBold, canvas.Start, px, atlas.LeastPx)
	}
	s.Label(r.Under, image.Pt(box.Min.X, mid+under), name-clear, underPx, canvas.Sans, canvas.Start)
	for i, c := range r.Cells {
		s.Say(c.Value, image.Pt(end(i), raised(c.Flag)), px, canvas.Sans, theme.Black, canvas.End)
		s.Label(c.Flag, image.Pt(end(i), mid+under), end(1)-end(0)-clear, underPx, canvas.SerifItalic, canvas.End)
	}
	s.Ruled(box.Min.X, box.Max.X, box.Max.Y)
}

// turned draws the strip of a list that is in no order of time: the page before, which one this is and
// the one after. One that leads nowhere is grey.
func (s *sheet) turned(at atlas.Place) {
	if at.Pages == 1 {
		return
	}
	const down = 64
	strip := s.g.Along(3)
	s.Pressed([]image.Rectangle{strip[0], strip[2]}, atlas.Button{Label: "Previous", Act: atlas.Turn, At: at.Page - 1, Idle: at.Page == 0}, atlas.Button{Label: "Next", Act: atlas.Turn, At: at.Page + 1, Idle: at.Page == at.Pages-1})
	s.Label(fmt.Sprintf("%d of %d", at.Page+1, at.Pages), image.Pt((strip[1].Min.X+strip[1].Max.X)/2, strip[1].Min.Y+down), strip[1].Dx(), atlas.LongPx, canvas.SansBold, canvas.Middle)
}
