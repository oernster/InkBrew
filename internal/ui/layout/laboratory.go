package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is the page of all experiments with that of each.
type Laboratory struct {
	Cards      []image.Rectangle
	Ratio      RatioPlaces
	Extraction ExtractionPlaces
	Amount     AmountPlaces
	Dilution   DilutionPlaces
}

// RatioPlaces are those of the ratio. Hold are the two buttons that set both masses or keep their ratio.
type RatioPlaces struct {
	Drawing, Result, Table image.Rectangle
	Settings, Hold         []image.Rectangle
	RowTall                int // of the table
	Told                   atlas.Passage
	Quoted                 bool // there is room for the sentence of the source
}

// ExtractionPlaces are those of the extraction. What stands under Under has no height of its own: the
// warning, the figures, the table where Table is empty, then the words down to Foot.
type ExtractionPlaces struct {
	Drawing, Result, Table image.Rectangle
	Settings               []image.Rectangle
	Under                  atlas.Passage
	RowTall, BarTall       int
}

// AmountPlaces are those of the amount: what each of the two cups has, then the words.
type AmountPlaces struct {
	Cups     [2]CupPlaces
	Compared atlas.Column
	Told     []atlas.Passage // one column or one for each of the three parts
}

// CupPlaces are those of a cup.
type CupPlaces struct {
	Drawing, Value, Result image.Rectangle
	Settings               []image.Rectangle
}

// DilutionPlaces are those of the dilution. Told starts under the figures where its TitleY is 0.
type DilutionPlaces struct {
	Drawing, Result image.Rectangle
	Key, Facts      atlas.Column
	Settings        []image.Rectangle
	Chart           atlas.Charted
	Told            atlas.Passage
}

// The heights that the experiments share.
const (
	labStepTall   = 118 // a setting between its arrows
	labStepGap    = 14
	labResultTall = 104
	labHoldTall   = 90
	labGap        = 20
	labLinkTall   = 78
	labPx         = 38 // the largest that the words are
	labPxTall     = 40
)

func (g *Geometry) laboratory() {
	const foot = 80 // the cards have no buttons under them
	x, w := g.Across()
	g.Laboratory.Cards = atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+foot), 2, 2, atlas.Between)
	if g.Wide() {
		g.Laboratory.Ratio, g.Laboratory.Extraction = g.ratioWide(x, w), g.extractionWide(x, w)
	} else {
		g.Laboratory.Ratio, g.Laboratory.Extraction = g.ratioTall(x, w), g.extractionTall(x, w)
	}
	g.Laboratory.Amount, g.Laboratory.Dilution = g.amount(x, w), g.dilution(x, w)
}

// labBesideWide is where the settings of a wide page stand beside its drawing.
const (
	labDrawnWide  = 1000
	labBesideWide = 40
)

func labPair(x, y, w, tall int) []image.Rectangle {
	return atlas.Grid(rect(x, y, w, tall), 2, 1, labGap)
}

func (g *Geometry) ratioWide(x, w int) RatioPlaces {
	const drawing, rows, under = 416, 92, 52
	right, room := x+labDrawnWide+labBesideWide, w-labDrawnWide-labBesideWide
	top := atlas.PageTop
	table := top + drawing + labGap
	hold := top + labStepTall + labStepGap
	result := hold + labHoldTall + labStepGap
	return RatioPlaces{
		Drawing: rect(x, top, labDrawnWide, drawing), Table: image.Rect(x, table, x+labDrawnWide, g.End()), RowTall: rows, Settings: labPair(right, top, room, labStepTall), Hold: labPair(right, hold, room, labHoldTall),
		Result: rect(right, result, room, labResultTall), Told: atlas.Passage{Column: atlas.Column{X: right, Room: room, TitleY: result + labResultTall + under}, Foot: g.End(), Px: labPx}, Quoted: true,
	}
}

func (g *Geometry) ratioTall(x, w int) RatioPlaces {
	const drawing, rows, table, under = 440, 54, 434, 50
	top := atlas.PageTop
	settings := top + drawing + labGap
	hold := settings + labStepTall + labStepGap
	result := hold + labHoldTall + labStepGap
	listed := result + labResultTall + labGap
	return RatioPlaces{
		Drawing: rect(x, top, w, drawing), Settings: labPair(x, settings, w, labStepTall), Hold: labPair(x, hold, w, labHoldTall), Result: rect(x, result, w, labResultTall), Table: rect(x, listed, w, table), RowTall: rows,
		Told: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: listed + table + under}, Foot: g.End(), Px: labPxTall},
	}
}

func (g *Geometry) extractionWide(x, w int) ExtractionPlaces {
	const drawing, rows, bars = 640, 86, 100
	right, room := x+labDrawnWide+labBesideWide, w-labDrawnWide-labBesideWide
	top := atlas.PageTop
	second := labPair(right, top+labStepTall+labStepGap, room, labStepTall)
	return ExtractionPlaces{
		Drawing: rect(x, top, labDrawnWide, drawing), Table: image.Rect(x, top+drawing+labGap, x+labDrawnWide, g.End()), RowTall: rows, BarTall: bars,
		Settings: append(labPair(right, top, room, labStepTall), second[0]), Result: second[1],
		Under: atlas.Passage{Column: atlas.Column{X: right, Room: room, TitleY: second[1].Max.Y + labStepGap}, Foot: g.End(), Px: atlas.AsidePx},
	}
}

func (g *Geometry) extractionTall(x, w int) ExtractionPlaces {
	const drawing, rows, bars = 500, 54, 66
	settings := atlas.PageTop + drawing + labGap
	second := labPair(x, settings+labStepTall+labStepGap, w, labStepTall)
	return ExtractionPlaces{
		Drawing: rect(x, atlas.PageTop, w, drawing), RowTall: rows, BarTall: bars, Settings: append(labPair(x, settings, w, labStepTall), second[0]), Result: second[1],
		Under: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: second[1].Max.Y + labStepGap}, Foot: g.End(), Px: labPxTall},
	}
}

func (g *Geometry) amount(x, w int) (at AmountPlaces) {
	drawing, across, said, under := 640, 1, 60, 64
	if g.Wide() {
		drawing, across, said, under = 476, 2, 46, 62
	}
	y := 0
	for i, r := range labPair(x, atlas.PageTop, w, drawing) {
		c := CupPlaces{Drawing: r}
		y = r.Max.Y + labGap
		rows := 2 / across
		c.Settings = atlas.Grid(rect(r.Min.X, y, r.Dx(), rows*(labStepTall+labStepGap)-labStepGap), across, rows, labStepGap)
		y += rows * (labStepTall + labStepGap)
		c.Value = rect(r.Min.X, y, r.Dx(), labLinkTall)
		y += labLinkTall + labStepGap
		c.Result = rect(r.Min.X, y, r.Dx(), labResultTall)
		y += labResultTall
		at.Cups[i] = c
	}
	at.Compared = atlas.Column{X: x, Room: w, TitleY: y + said}
	box := image.Rect(x, at.Compared.TitleY+under, x+w, g.End())
	columns, px := 1, labPxTall
	if g.Wide() {
		columns, px = 3, labPx
	}
	for _, c := range atlas.Columned(box, columns) {
		at.Told = append(at.Told, atlas.Passage{Column: c, Foot: g.End(), Px: px})
	}
	return at
}

func (g *Geometry) dilution(x, w int) DilutionPlaces {
	const keyDown, factsDown, axis, marks = 46, 56, 110, 60 // axis and marks are the room of the chart's names
	top := atlas.PageTop
	if g.Wide() {
		const drawing, drawn, chart, title = 600, 1120, 300, 40
		right, room := x+drawn+labBesideWide, w-drawn-labBesideWide
		settings := atlas.Grid(rect(right, top, room, 3*(labStepTall+labStepGap)-labStepGap), 1, 3, labStepGap)
		result := rect(right, settings[2].Max.Y+labStepGap, room, labResultTall)
		box := rect(x+axis, g.End()-marks-chart, drawn-axis-marks, chart)
		return DilutionPlaces{
			Drawing: rect(x, top, drawn, drawing), Key: atlas.Column{X: x, Room: drawn, TitleY: top + drawing + keyDown}, Settings: settings, Result: result,
			Facts: atlas.Column{X: right, Room: room, TitleY: result.Max.Y + factsDown}, Chart: atlas.Charted{Title: atlas.Column{X: x, Room: drawn, TitleY: box.Min.Y - title}, Box: box},
			Told: atlas.Passage{Column: atlas.Column{X: right, Room: room}, Foot: g.End(), Px: labPx},
		}
	}
	const drawing, chart, underKey, underFacts, title, under = 480, 220, 24, 172, 26, 86
	key := top + drawing + keyDown
	first := labPair(x, key+underKey, w, labStepTall)
	second := labPair(x, first[0].Max.Y+labStepGap, w, labStepTall)
	facts := second[1].Max.Y + factsDown
	box := rect(x+axis, facts+underFacts, w-axis-marks, chart)
	return DilutionPlaces{
		Drawing: rect(x, top, w, drawing), Key: atlas.Column{X: x, Room: w, TitleY: key}, Settings: append(first, second[0]), Result: second[1], Facts: atlas.Column{X: x, Room: w, TitleY: facts},
		Chart: atlas.Charted{Title: atlas.Column{X: x, Room: w, TitleY: box.Min.Y - title}, Box: box}, Told: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: box.Max.Y + under}, Foot: g.End(), Px: labPxTall},
	}
}
