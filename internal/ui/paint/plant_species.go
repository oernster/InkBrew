package paint

import (
	"image"
	"image/color"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// Where a species was taken is slanted on the map, so that it is told from its home without its colour.
var (
	native     = atlas.Patterned(theme.Native, "", 1)
	introduced = atlas.Patterned(theme.Introduced, "up", 1)
)

// PlantOne draws the page of one species (FR-031).
func (p *Painter) PlantOne(h worded.Head, of application.SpeciesPage, says string) atlas.Drawn {
	const (
		under   = 22 // the last of the facts
		over    = 26 // what comes next on the page
		keyOver = 38 // the first line of the key from the map
		keyMost = 3  // lines of areas under the map
	)
	s, at := p.head(h), p.g.Plant.One
	x, w := s.g.Across()
	facts, y := at.Facts, 0
	if of.Shown != "" {
		p.framed(s, of.Shown, at.Photo)
		y = at.Photo.Max.Y
	} else {
		facts.Room, facts.X = facts.X+facts.Room-x, x
	}
	last := s.facts(of.Facts, facts, at.Step, at.Px)
	home := atlas.Column{X: facts.X, Room: facts.Room, TitleY: last}
	if len(of.Told) == 0 && s.g.Wide() {
		home = atlas.Column{X: at.Told.X, Room: at.Told.Room, TitleY: at.Told.TitleY - homeOver}
	}
	end := max(last+under, s.home(of, home))
	kin, names := atlas.Leads{Title: "Varieties and crosses that come from it", X: facts.X, Room: x + w - facts.X, TitleY: -over + over/4}, ways(of.Kin)
	told := at.Told
	if !s.g.Wide() { // the words go under the rest, so the ways on do too
		told.TitleY = max(y, end) + over + at.Size
		kin.X, kin.Room = x, w
		if len(of.Told) > 0 {
			end = s.sayWords(of.Told, told, told.TitleY+toldTall, at.Size)
		}
	}
	if len(names) > 0 {
		top := max(end+over, y-s.kinTall(names, kin))
		if s.g.Wide() {
			top = end + over/2
		}
		kin.Top = top - s.Over(names, kin) + kin.Top
		kin.TitleY += kin.Top
		s.LeadOn(names, kin, PlantVariety)
		end = kin.Top + atlas.LeadTall
	}
	if s.g.Wide() && len(of.Told) > 0 {
		foot := max(y, end)
		if len(names) > 0 {
			foot = s.Over(names, kin)
		}
		end = max(end, s.sayWords(of.Told, told, foot, at.Size))
	}
	area, key := at.Map, at.Key
	area.Min.Y = max(y, end) + over
	lines := []string(nil)
	if s.g.Wide() {
		key.TitleY += area.Min.Y
		lines = s.offTheMap(of.Map.Off, key.Room, (area.Max.Y-key.TitleY-s.keyTall(of.Map, nil))/offStep)
	} else {
		lines = s.offTheMap(of.Map.Off, key.Room, keyMost)
		area.Max.Y -= s.keyTall(of.Map, lines) + keyOver/2
		key.TitleY = area.Max.Y + keyOver
	}
	s.speciesMap(area, of.Map)
	s.speciesKey(key, of.Map, lines)
	var own []atlas.Button
	if of.HasNames {
		own = []atlas.Button{{Label: "Its other names", Act: PlantOpen, At: int(application.OtherNames)}}
	}
	s.plantStrip(own, of.HasArticle, says, of.Before, of.After)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// toldTall is the most that the words of a species take under the rest of its page.
const toldTall = 340

// homeOver is from what stands over the home of a species down to its label.
const homeOver = 56

// home says where a species is from under a line; it answers how far that reaches.
func (s *sheet) home(of application.SpeciesPage, at atlas.Column) int {
	const labelPx, px, step, down, most, under = 32, 36, 46, 46, 3, 12
	at.TitleY += homeOver
	s.Label(of.HomeLabel, image.Pt(at.X, at.TitleY), at.Room, labelPx, canvas.Sans, canvas.Start)
	return s.Para(of.Home, image.Pt(at.X, at.TitleY+down), at.Room, most, px, step) - step + under
}

// kinTall is how much height the ways to the varieties take.
func (s *sheet) kinTall(names []string, at atlas.Leads) int {
	return at.Top + atlas.LeadTall - s.Over(names, at)
}

// speciesMap draws where it grows.
func (s *sheet) speciesMap(r image.Rectangle, of application.SpeciesMap) {
	const border = 2
	m := of.On(r.Size())
	s.Mapped(r, m, border, func(code string) color.RGBA {
		switch m.Counts[code] {
		case application.Native:
			return theme.Native
		case application.Introduced:
			return theme.Introduced
		}
		return theme.White
	})
	s.Paint(r, func(x, y float64) (color.RGBA, bool) {
		return introduced(x, y), s.Img.RGBAAt(int(x), int(y)) == theme.Introduced
	})
}

// The key of the map: from a swatch to the next, over the areas that are off the map and between their lines.
const (
	swatchStep = 50
	offOver    = 4
	offStep    = 42
	offPx      = 34
)

// offTheMap are the lines that name the areas which are no whole countries, in at most so many.
func (s *sheet) offTheMap(of application.OffTheMap, room, most int) (lines []string) {
	if of.Many() == 0 {
		return nil
	}
	heading := s.Broken(application.OffHeading, room, offPx, canvas.Sans)
	for n := of.Many(); n >= 0; n-- {
		if lines = append(heading, s.Broken(of.Says(n), room, offPx, canvas.Sans)...); len(lines) <= most+1 {
			break
		}
	}
	return lines
}

// keyTall is how much height the key takes with those lines.
func (s *sheet) keyTall(of application.SpeciesMap, lines []string) int {
	tall := offOver + offStep*len(lines)
	for _, says := range []string{of.Native, of.Introduced} {
		if says != "" {
			tall += swatchStep
		}
	}
	return tall
}

func (s *sheet) speciesKey(at atlas.Column, of application.SpeciesMap, lines []string) {
	const wide, tall, up, words, edge = 54, 38, 30, 70, 3
	y := at.TitleY
	for _, k := range []struct {
		says string
		fill func(x, y float64) color.RGBA
	}{{of.Native, native}, {of.Introduced, introduced}} {
		if k.says == "" {
			continue
		}
		r := image.Rect(at.X, y-up, at.X+wide, y-up+tall)
		s.Paint(r, func(x, y float64) (color.RGBA, bool) { return k.fill(x, y), true })
		s.Outline(r, edge, theme.Black)
		s.Label(k.says, image.Pt(at.X+words, y), at.Room-words, offPx, canvas.Sans, canvas.Start)
		y += swatchStep
	}
	y += offOver
	for _, l := range lines {
		s.Label(l, image.Pt(at.X, y), at.Room, offPx, canvas.Sans, canvas.Start)
		y += offStep
	}
}

// PlantNames draws every other name of a species with every area Kew has it in (FR-031).
func (p *Painter) PlantNames(h worded.Head, of application.OtherNamesPage) atlas.Drawn {
	const (
		px, least, step = 42, atlas.AppNamePx, 56
		down, apart     = 46, 40
		areasPx         = 40
	)
	s, at := p.head(h), p.g.Plant.One
	bar := func(r image.Rectangle, title string) image.Rectangle {
		s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), title)
		r.Min.Y += atlas.HeadBar
		return r
	}
	if !s.g.Wide() { // the areas go under the names, which leave them what room they need
		at.Names.Max.Y = at.Areas.Max.Y - atlas.HeadBar - apart - apart
		for _, a := range of.Areas {
			at.Names.Max.Y -= s.wordsTall(a, at.Areas.Dx(), leastTold)
		}
	}
	names := bar(at.Names, of.Title)
	size, lines := px, []string(nil)
	for ; size >= least; size-- {
		if lines = s.Broken(strings.Join(of.Names, "; ")+".", names.Dx(), size, canvas.SerifItalic); down+len(lines)*size*step/px <= names.Dy() {
			break
		}
	}
	y := names.Min.Y + down
	for _, l := range lines {
		s.Label(l, image.Pt(names.Min.X, y), names.Dx(), size, canvas.SerifItalic, canvas.Start)
		y += size * step / px
	}
	area := bar(p.areasUnder(at, y), of.Places)
	s.sayWords(of.Areas, atlas.Column{X: area.Min.X, Room: area.Dx(), TitleY: area.Min.Y + down + apart/4}, area.Max.Y, areasPx)
	s.plantStrip(nil, false, "", of.Before, of.After)
	return s.Controls(h, atlas.Contents, atlas.Control{Label: "Species", Nav: atlas.NavFirst})
}

// areasUnder is where the areas go: in portrait right under the names.
func (p *Painter) areasUnder(at layout.PlantSpecies, y int) image.Rectangle {
	r := at.Areas
	if !p.g.Wide() {
		r.Min.Y = y
	}
	return r
}
