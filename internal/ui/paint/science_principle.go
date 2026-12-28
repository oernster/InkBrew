package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/theme"
)

// scienceExtraction draws the principle that the app has a drawing of: a brew cut open with its parts
// numbered, its formula and two brews that are worked out (FR-064).
func (s *sheet) scienceExtraction(of application.PrinciplePage) {
	const pad, besideKey, drop, lineTall, air = 16, 44, 12, 62, 8
	at := s.g.Science.Extracted
	s.Card(at.Drawing)
	s.scienceBrew(at.Drawing)
	s.scienceFormula(of.Formula, at.Formula, at.Letters.Room, at.FormulaPx)
	s.scienceLetters(of.Formula.Letters, at.Letters, lineTall)
	x, w := s.g.Across()
	for i, k := range of.Keys {
		s.Numbered(at.Keys[i], i+1)
		room := x + w - at.Keys[i].X - besideKey
		if i%2 == 0 {
			room = at.Keys[i+1].X - atlas.NumberReach - at.Keys[i].X - besideKey
		}
		s.Shrunk(k, at.Keys[i].Add(image.Pt(besideKey, drop)), room, canvas.Sans, canvas.Start, atlas.AsidePx, atlas.LeastPx)
	}
	leads := s.g.Leads(x, w)
	worked := s.Over(of.See, leads) - at.Worked - pad
	bar := image.Rect(x, worked-atlas.HeadBar, x+w, worked)
	at.Words.Foot = bar.Min.Y - air
	s.labPassages(scienceWords(of), at.Words)
	s.Barred(bar, "Worked out")
	s.scienceWorked(of.Worked, image.Rect(x, worked, x+w, worked+at.Worked))
	s.LeadOn(of.See, leads, ScienceAlso)
}

// scienceWords are the words of a principle with those that stand under a label of their own.
func scienceWords(of application.PrinciplePage) (out []labPassage) {
	for _, w := range of.Words {
		out = append(out, labPassage{Words: w})
	}
	for _, a := range of.Asides {
		out = append(out, labPassage{Label: a.Label, Words: a.Words})
	}
	return out
}

// scienceWorked draws what is given of some brews with what comes of it, beside each other.
func (s *sheet) scienceWorked(of [][2]string, r image.Rectangle) {
	const edge, inside, two, up, down = 3, 20, 90, 40, 14
	for i, at := range atlas.Grid(r, len(of), 1, 0) {
		s.Panel(at, 0, edge, theme.White, theme.Black)
		if at.Dy() > two { // the result under what is given
			mid := at.Min.X + at.Dx()/2
			s.Shrunk(of[i][0], image.Pt(mid, at.Min.Y+up), at.Dx()-inside, canvas.Sans, canvas.Middle, atlas.AsidePx, atlas.LeastPx)
			s.Label(of[i][1], image.Pt(mid, at.Max.Y-down), at.Dx()-inside, atlas.LongPx, canvas.SansBold, canvas.Middle)
			continue
		}
		y := at.Min.Y + at.Dy()/2
		s.Say(of[i][1], image.Pt(at.Max.X-inside, y+screens.LabelDrop(atlas.LabelPx)), atlas.LabelPx, canvas.SansBold, theme.Black, canvas.End)
		room := at.Dx() - 3*inside - s.WidthOf(of[i][1], atlas.LabelPx, canvas.SansBold)
		s.Shrunk(of[i][0], image.Pt(at.Min.X+inside, y+screens.LabelDrop(atlas.AsidePx)), room, canvas.Sans, canvas.Start, atlas.AsidePx, atlas.LeastPx)
	}
}

// scienceFormula draws a formula about a middle: a fraction with its rule, a power smaller and
// higher.
func (s *sheet) scienceFormula(of *application.FormulaShown, mid image.Point, room, px int) {
	const (
		least, air             = 40, 18
		over, under, rule      = .62, .56, .34 // of the size, from the line
		thick, raised, raisePx = 6, .42, .62
	)
	width := func(px int) (left, part int) {
		left = s.WidthOf(of.Left, px, canvas.SerifBold)
		if of.Over != "" {
			return left + air, max(s.WidthOf(of.Over, px, canvas.SerifBold), s.WidthOf(of.Under, px, canvas.SerifBold)) + 2*air
		}
		return left, s.WidthOf(of.Raised, int(raisePx*float64(px)), canvas.SerifBold)
	}
	left, part := width(px)
	for left+part > room && px > least {
		px--
		left, part = width(px)
	}
	if left+part > room {
		s.Cut = append(s.Cut, of.Left)
	}
	of2 := func(k float64) int { return int(k * float64(px)) }
	x := mid.X - (left+part)/2
	s.Say(of.Left, image.Pt(x, mid.Y), px, canvas.SerifBold, theme.Black, canvas.Start)
	x += left
	switch {
	case of.Over != "":
		y := float64(mid.Y - of2(rule))
		s.Line(float64(x), y, float64(x+part), y, thick, theme.Black)
		s.Say(of.Over, image.Pt(x+part/2, mid.Y-of2(over)), px, canvas.SerifBold, theme.Black, canvas.Middle)
		s.Say(of.Under, image.Pt(x+part/2, mid.Y+of2(under)), px, canvas.SerifBold, theme.Black, canvas.Middle)
	case of.Raised != "":
		s.Say(of.Raised, image.Pt(x, mid.Y-of2(raised)), of2(raisePx), canvas.SerifBold, theme.Black, canvas.Start)
	}
}

// scienceLetters draws what the letters of a formula are, a rule under each; it answers where a line
// more would stand.
func (s *sheet) scienceLetters(of []worded.Row, at atlas.Column, tall int) int {
	const namePx, px, step, beside, rule = atlas.LabelPx, atlas.AsidePx, 42, 24, 20
	names := 0
	for _, l := range of {
		names = max(names, s.WidthOf(l.Label, namePx, canvas.SerifBold)+beside)
	}
	y := at.TitleY
	for _, l := range of {
		s.Say(l.Label, image.Pt(at.X, y), namePx, canvas.SerifBold, theme.Black, canvas.Start)
		for i, words := range s.Broken(l.Value, at.Room-names, px, canvas.Sans) {
			if i > 0 {
				y += step
			}
			s.Label(words, image.Pt(at.X+names, y), at.Room-names, px, canvas.Sans, canvas.Start)
		}
		s.Ruled(at.X, at.X+at.Room, y+rule)
		y += tall
	}
	return y
}

// scienceBrew draws water over ground coffee, the filter and the drink, cut open, with four numbers.
func (s *sheet) scienceBrew(r image.Rectangle) {
	const (
		middle, topDown, bed, mouth, baseUp = .42, 60, .34, .56, 50
		half, slope, brim, wall, line       = 60, .62, 40, 9, 6
		glassHalf, glassTop, empty          = 190, .66, .3
		marks, marked, right, reach         = 24, 9, 60, 26
		dropFrom, dropTo, dropWide          = 8, 4, 24
	)
	x, y, w, h := float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy())
	m := x + w*middle
	top, beds, mouths, base := y+topDown, y+h*bed, y+h*mouth, y+h-baseUp
	lean := func(q float64) float64 { return half + (mouths-q)*slope }
	cone := func(from, to float64) [][2]float64 {
		return [][2]float64{{m - lean(from), from}, {m + lean(from), from}, {m + lean(to), to}, {m - lean(to), to}}
	}
	atlas.Filled(s.Canvas, [][][2]float64{cone(top+brim, beds)}, labPoured)
	ground := cone(beds, mouths)
	atlas.Filled(s.Canvas, [][][2]float64{ground}, labGrounds)
	s.Edged(ground, labEdge, theme.Black)
	screens.Strokes(s.Canvas, theme.Black, wall, [][2]float64{{m - lean(top), top}, {m - half, mouths}}, [][2]float64{{m + half, mouths}, {m + lean(top), top}})
	s.Dashed([][2]float64{{m - half, mouths}, {m + half, mouths}}, line, atlas.Dashes{On: 10, Off: 8}, theme.Black)
	glass := y + h*glassTop
	level := glass + (base-glass)*empty
	for _, k := range []float64{-dropWide, 0, dropWide} {
		s.Dashed([][2]float64{{m + k, mouths + dropFrom}, {m + k, level - dropTo}}, line+1, atlas.Dashes{On: 22, Off: 14}, theme.Black)
	}
	s.labGlass(m-glassHalf, base, 2*glassHalf, base-level, base-glass, labDrink, marks, marked)
	at := x + w - right
	for i, p := range [][2]float64{{(top + brim + beds) / 2, lean((top + brim + beds) / 2)}, {(beds + mouths) / 2, lean((beds + mouths) / 2)}, {mouths, half}, {(level + base) / 2, glassHalf}} {
		s.Line(m+p[1]+dropFrom, p[0], at-reach, p[0], labEdge, theme.Black)
		s.Numbered(image.Pt(int(math.Round(at)), int(math.Round(p[0]))), i+1)
	}
}

// sciencePrinciple draws any other principle: its photographs, its formula and its figures where it
// has them, with its words beside or under them (FR-064).
func (s *sheet) sciencePrinciple(from *atlas.Photographs, of application.PrinciplePage) {
	const first, air, under = 44, 40, 60
	at := s.g.Science.Principle
	x, w := s.g.Across()
	leads := s.g.Leads(x, w)
	foot := s.g.End()
	if len(of.See) > 0 {
		foot = s.Over(of.See, leads)
		s.LeadOn(of.See, leads, ScienceAlso)
	}
	words := atlas.Passage{Column: atlas.Column{X: at.Alone.Min.X, Room: at.Alone.Dx(), TitleY: at.Alone.Min.Y + under}, Foot: foot, Px: at.Px}
	figures := of.Formula != nil || of.Table != nil || len(of.Facts) > 0
	switch {
	case !figures && len(of.Photographs) == 0:
	case !at.Beside.Empty():
		at.Shown.Max.Y = foot
		y := at.Shown.Min.Y
		if len(of.Photographs) > 0 {
			tall := at.Shown.Dy()
			if figures {
				tall -= s.scienceFigures(of, at.Shown, false) - at.Shown.Min.Y + air
			}
			r := at.Shown
			r.Max.Y = r.Min.Y + min(tall, at.Photograph*len(of.Photographs))
			s.sciencePhotographs(from, of.Photographs, r, 1)
			y = r.Max.Y + air
		}
		if figures {
			at.Shown.Min.Y = y
			s.scienceFigures(of, at.Shown, true)
		}
		words.X, words.Room, words.TitleY = at.Beside.Min.X, at.Beside.Dx(), at.Beside.Min.Y+first
	default:
		r := at.Shown
		if figures && len(of.Photographs) > 0 {
			r = atlas.Grid(at.Shown, 2, 1, air)[1]
		}
		end := r.Min.Y
		if figures {
			end = s.scienceFigures(of, r, true)
		}
		if len(of.Photographs) > 0 {
			shown := at.Shown
			shown.Max.Y = max(end, shown.Min.Y+at.Photograph)
			if figures {
				shown.Max.X = r.Min.X - air
			}
			s.sciencePhotographs(from, of.Photographs, shown, len(of.Photographs))
			end = shown.Max.Y
		}
		words.TitleY = end + under
	}
	s.labPassages(scienceWords(of), words)
}

// sciencePhotographs draws some photographs, so many beside each other, each over what it shows.
func (s *sheet) sciencePhotographs(from *atlas.Photographs, of []application.SciencePicture, r image.Rectangle, across int) {
	const apart = 24
	for i, at := range atlas.Grid(r, across, len(of)/across, apart) {
		s.Credited(from, atlas.Shown{Key: of[i].ID, Held: true}, of[i].Shows, at)
	}
}

// scienceFigures draws the formula, the facts and the table of a principle under each other in r, as
// low as they reach; it answers where they end. draws is false to ask that alone.
func (s *sheet) scienceFigures(of application.PrinciplePage, r image.Rectangle, draws bool) int {
	const (
		formulaPx, formulaMid, formulaTall, lineTall = 60, 96, 200, 60
		factDown                                     = 46
		most, least, heads                           = 60, 41, 108 // of a row of the table; its title and heads
	)
	on := s
	if !draws { // on a sheet that nobody sees
		blank := *s.Sheet
		blank.Canvas = canvas.NewWhite(s.fonts, 1, 1)
		on = &sheet{Sheet: &blank, g: s.g, fonts: s.fonts}
	}
	y := r.Min.Y
	if f := of.Formula; f != nil {
		on.scienceFormula(f, image.Pt(r.Min.X+r.Dx()/2, y+formulaMid), r.Dx(), formulaPx)
		y = on.scienceLetters(f.Letters, atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: y + formulaTall}, lineTall)
	}
	if len(of.Facts) > 0 {
		y = on.scienceFacts(of.Facts, atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: y + factDown})
	}
	if t := of.Table; t != nil {
		shown := *t
		shown.Title = "As the source prints it"
		tall := max(least, min(most, (r.Max.Y-y-heads)/len(t.Rows)))
		y = on.labFigured(image.Rect(r.Min.X, y, r.Max.X, y), shown, tall)
	}
	return y
}

// scienceFacts draws figures with their names, what each is of small beside the name. One that has no
// room for all of it in a line has its note and its value under the name. It answers where they end.
func (s *sheet) scienceFacts(of []worded.Row, at atlas.Column) int {
	const px, notePx, apart, second, step, rule = atlas.SmallPx, atlas.AppNamePx, 16, 46, 62, 18
	y := at.TitleY
	for _, f := range of {
		name, note, value := s.WidthOf(f.Label, px, canvas.Sans), s.WidthOf(f.Note, notePx, canvas.Sans), s.WidthOf(f.Value, px, canvas.SansBold)
		s.Shrunk(f.Label, image.Pt(at.X, y), at.Room, canvas.Sans, canvas.Start, px, atlas.LeastPx)
		from := at.X + name + apart
		if name+note+value+2*apart > at.Room {
			from = at.X
			y += second
		}
		s.Label(f.Note, image.Pt(from, y), at.Room-value-apart, notePx, canvas.Sans, canvas.Start)
		s.Label(f.Value, image.Pt(at.X+at.Room, y), at.Room, px, canvas.SansBold, canvas.End)
		s.Ruled(at.X, at.X+at.Room, y+rule)
		y += step
	}
	return y - step + rule
}
