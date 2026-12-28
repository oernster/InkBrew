package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// labRatio draws one part of coffee beside the water it has (FR-073).
func (s *sheet) labRatio(of application.LaboratoryPage) {
	const inside, titleDown, top, foot, across, keyUp = 24, 52, 78, 84, 8, 30
	at, r := s.g.Laboratory.Ratio, of.Ratio
	s.Card(at.Drawing)
	s.Shrunk(r.Says, at.Drawing.Min.Add(image.Pt(inside, titleDown)), at.Drawing.Dx()-2*inside, canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.LeastPx)
	s.labSquares(image.Rect(at.Drawing.Min.X+inside, at.Drawing.Min.Y+top, at.Drawing.Max.X-inside, at.Drawing.Max.Y-foot), 1+r.Water, across, r.One)
	y := at.Drawing.Max.Y - keyUp
	half := at.Drawing.Dx() / 2
	s.labKeyed(image.Pt(at.Drawing.Min.X+inside, y), atlas.AsidePx, half, labKey{labSolid, "coffee"}, labKey{labPoured, "water"})
	s.Label(r.Each, image.Pt(at.Drawing.Max.X-inside, y), half, atlas.AsidePx, canvas.Sans, canvas.End)

	s.labSettings(at.Settings, of.Settings)
	s.Pressed(at.Hold, atlas.Button{Label: "Set both", Act: LabHold, On: !r.Held}, atlas.Button{Label: "Hold the ratio", Act: LabHold, At: 1, On: r.Held})
	s.labAnswer(at.Result, of.Label, of.Result)
	s.labFigured(at.Table, of.Table, at.RowTall)
	words := labExplained(of.Told)
	if at.Quoted {
		words[0].Words += " " + of.Told.Quoted
	}
	s.labPassages(words, at.Told)
}

// labExtraction draws how much of the coffee is in the drink (FR-074), else that there would be more of
// it than there was (FR-075).
func (s *sheet) labExtraction(of application.LaboratoryPage) {
	at := s.g.Laboratory.Extraction
	s.labDissolved(at, of.Drink)
	s.labSettings(at.Settings, of.Settings)
	s.labAnswer(at.Result, of.Label, of.Result)
	under := at.Under
	if of.Drink.Over != "" {
		const tall, edge, inside, gap = 92, 8, 20, 8
		r := image.Rect(under.X, under.TitleY, under.X+under.Room, under.TitleY+tall)
		s.Panel(r, 0, edge, theme.White, theme.Excess)
		px := s.Fitting(of.Drink.Over, r.Dx()-2*inside, canvas.SansBold, atlas.LabelPx, atlas.AxisPx)
		s.Label(of.Drink.Over, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+tall/2+screens.LabelDrop(px)), r.Dx()-2*inside, px, canvas.SansBold, canvas.Middle)
		under.TitleY = r.Max.Y + gap
	}
	const factDown, factStep, wordsDown, tableDown = 46, 62, 14, 30
	under.TitleY += factDown
	s.Rows(of.Facts, under.Column, under.TitleY, factStep, under.TitleY+factStep*len(of.Facts), atlas.SmallPx)
	under.TitleY += factStep * len(of.Facts)
	if at.Table.Empty() {
		y := under.TitleY - tableDown
		under.TitleY = s.labFigured(image.Rect(under.X, y, under.X+under.Room, y), of.Table, at.RowTall) + factDown + wordsDown/2
	} else {
		s.labFigured(at.Table, of.Table, at.RowTall)
		under.TitleY += wordsDown
	}
	words := labExplained(of.Told)
	if of.Told.Quoted != "" {
		words = append(words, labPassage{Words: of.Told.Quoted})
	}
	s.labPassages(words, under)
}

// labDissolved draws the dry coffee and what is dissolved of it on one scale of grams, then the drink on
// a scale of its own.
func (s *sheet) labDissolved(at layout.ExtractionPlaces, of application.DrinkDrawing) {
	const inside, first, down, gap, drinkDown, drinkGap, keyDown = 30, 56, 18, 44, 62, 80, 66
	r, h := at.Drawing, at.BarTall
	s.Card(r)
	x, w := r.Min.X+inside, r.Dx()-2*inside
	name := func(words string, y int) {
		s.Shrunk(words, image.Pt(x, y), w, canvas.SansBold, canvas.Start, atlas.AsidePx, atlas.LeastPx)
	}
	most := max(of.Dry, of.Dissolved)
	wide := func(v float64) int { return int(v / most * float64(w)) }
	bar := func(from, to, y int, with labSurface) { s.labBoxed(image.Rect(x+from, y, x+to, y+h), with) }
	left := wide(min(of.Dry, of.Dissolved))

	y := r.Min.Y + first
	name(of.SaysDry, y)
	y += down
	bar(0, wide(of.Dry), y, labGrounds)
	bar(0, left, y, labSolid)
	s.Dashed([][2]float64{{float64(x + left), float64(y + h)}, {float64(x + left), float64(y + h + gap)}}, labEdge, atlas.Dashes{On: 12, Off: 9}, theme.Black)
	y += h + gap
	bar(0, wide(of.Dissolved), y, labSolid)
	if of.Over != "" {
		bar(left, w, y, labExcess)
	}
	s.labBesideBar(of, image.Rect(x, y, x+left, y+h), x+w)
	y += h
	name(of.SaysDrink, y+drinkDown)
	y += drinkGap
	bar(0, w, y, labPoured)
	bar(0, int(of.Share*float64(w)), y, labSolid)
	key := []labKey{{labSolid, "dissolved"}, {labGrounds, "not in the drink"}, {labPoured, "water"}}
	if of.Over != "" {
		key[1] = labKey{labExcess, "more than there was"}
	}
	s.labKeyed(image.Pt(x, y+h+keyDown), atlas.AxisPx, w, key...)
}

// labBesideBar names the bar of what is dissolved: within it where it is long enough, else after it. What
// there is too much of stands in its own part.
func (s *sheet) labBesideBar(of application.DrinkDrawing, bar image.Rectangle, end int) {
	const air = 24
	mid := bar.Min.Y + bar.Dy()/2
	say := func(words string, x, room int, on labSurface) bool {
		px := s.Fitting(words, room, canvas.SansBold, atlas.AsidePx, atlas.LeastPx)
		if s.WidthOf(words, px, canvas.SansBold) > room {
			return false
		}
		ground := on(float64(x), float64(mid))
		s.Say(words, image.Pt(x, mid+screens.LabelDrop(px)), px, canvas.SansBold, theme.On(ground), canvas.Start)
		return true
	}
	after := labPlain(theme.White)
	if of.Over != "" {
		after = labExcess
	}
	room := end - bar.Max.X - 2*air
	named := false
	for _, words := range []string{of.SaysDissolved, of.Short} {
		if named = say(words, bar.Min.X+air, bar.Dx()-2*air, labSolid); named {
			break
		}
		if named = say(words, bar.Max.X+air, room, after); named {
			if of.Over != "" {
				return
			}
			break
		}
	}
	if !named {
		s.Cut = append(s.Cut, of.Short)
	}
	if of.Over != "" {
		px := s.Fitting(of.More, room, canvas.SansBold, atlas.AsidePx, atlas.LeastPx)
		if wide := s.WidthOf(of.More, px, canvas.SansBold); wide <= room {
			s.Say(of.More, image.Pt((bar.Max.X+end)/2, mid+screens.LabelDrop(px)), px, canvas.SansBold, theme.On(theme.Excess), canvas.Middle)
		}
	}
}

// labAmount draws two cups with their caffeine (FR-076).
func (s *sheet) labAmount(of application.LaboratoryPage) {
	const inside, titleDown, standUp, saysUp, line, marked, aside = 24, 52, 87, 30, 6, 11, 40
	at := s.g.Laboratory.Amount
	each := len(of.Settings) / len(of.Cups)
	for i, c := range of.Cups {
		here := at.Cups[i]
		r := here.Drawing
		s.Card(r)
		s.Say(c.Name, r.Min.Add(image.Pt(inside, titleDown)), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Start)
		s.Say(c.Volume, image.Pt(r.Max.X-inside, r.Min.Y+titleDown), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.End)
		s.labCup(float64(r.Min.X+r.Dx()/2)-aside*c.Tall, float64(r.Max.Y-standUp), c.Tall*s.labLargest(r.Dy()-titleDown-standUp), c.Marks, marked)
		s.Fill(image.Rect(r.Min.X+aside, r.Max.Y-standUp, r.Max.X-aside, r.Max.Y-standUp+line), theme.Black)
		s.Label(c.Says, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-saysUp), r.Dx()-2*inside, atlas.AsidePx, canvas.Sans, canvas.Middle)
		s.labSettings(here.Settings, of.Settings[i*each:(i+1)*each])
		s.Linked(here.Value, c.From, LabValue, i)
		s.labAnswer(here.Result, of.Label, c.Holds)
	}
	s.Shrunk(of.Compared, image.Pt(at.Compared.X+at.Compared.Room/2, at.Compared.TitleY), at.Compared.Room, canvas.SansBold, canvas.Middle, atlas.LabelPx, atlas.AxisPx)
	words := labExplained(of.Told)
	if len(at.Told) == 1 {
		s.labPassages(words, at.Told[0])
		return
	}
	s.labColumns(words, at.Told)
}

// labLargest is the size of the largest cup there is in a place so tall.
func (s *sheet) labLargest(room int) float64 {
	const tall, air = 330, 20
	return float64(room-air) / tall
}

// labDilution draws a drink, the water that is added and both (FR-077).
func (s *sheet) labDilution(of application.LaboratoryPage) {
	const (
		footUp, headDown, over = 74, 100, 54
		share, full, marked    = .19, .92, 11
		under, factStep, words = 50, 62, 16
		signs                  = .55
	)
	at, g := s.g.Laboratory.Dilution, of.Glasses
	r := at.Drawing
	s.Card(r)
	foot, tall := float64(r.Max.Y-footUp), float64(r.Dy()-footUp-headDown)
	w := float64(r.Dx()) * share
	seen := true
	for _, v := range []struct {
		mid, part   float64
		with        labSurface
		n           int
		says, named string
	}{{.17, g.First, labDrink, g.Marks, g.Before, "coffee"}, {.5, 1 - g.First, labPoured, 0, g.Added, "water"}, {.83, 1, labDrink, g.Marks, g.Both, "both"}} {
		mid := float64(r.Min.X) + v.mid*float64(r.Dx())
		seen = s.labGlass(mid-w/2, foot, w, v.part*full*tall, tall, v.with, v.n, marked) && seen
		s.Say(v.says, image.Pt(int(mid), int(foot)+under), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Middle)
		s.Say(v.named, image.Pt(int(mid), r.Min.Y+over), atlas.AsidePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	s.labSigns(r, signs)
	key := g.Key
	if !seen {
		key = g.Thin
	}
	s.Shrunk(key, image.Pt(at.Key.X, at.Key.TitleY), at.Key.Room, canvas.Sans, canvas.Start, atlas.AsidePx, atlas.LeastPx)

	s.labSettings(at.Settings, of.Settings)
	s.labAnswer(at.Result, of.Label, of.Result)
	s.Rows(of.Facts, at.Facts, at.Facts.TitleY, factStep, at.Facts.TitleY+factStep*len(of.Facts), atlas.SmallPx)
	s.Chart(g.Chart, at.Chart)
	if at.Told.TitleY == 0 {
		at.Told.TitleY = at.Facts.TitleY + factStep*len(of.Facts) + words
	}
	s.labPassages(labExplained(of.Told), at.Told)
}
