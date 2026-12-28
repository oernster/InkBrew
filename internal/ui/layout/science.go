package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Science is the pages of the principles and the beliefs.
type Science struct {
	List      PrincipleList
	Extracted ExtractedPlaces
	Principle PrinciplePlaces
	Belief    BeliefPlaces
}

// PrincipleList is where the groups stand: so many lines Across beside what shows them, which is Side
// wide, with Gap under each group.
type PrincipleList struct {
	Of                image.Rectangle
	Across, Side, Gap int
}

// ExtractedPlaces are those of the principle that has a drawing. Letters starts at the first line of
// what the letters of its formula are.
type ExtractedPlaces struct {
	Drawing   image.Rectangle
	Formula   image.Point // the middle of its line
	FormulaPx int
	Letters   atlas.Column
	Keys      [4]image.Point
	Words     atlas.Passage
	Worked    int // how tall the examples are
}

// PrinciplePlaces are those of any other: the photographs and the figures of one that has any, Shown
// in all, with the words Beside them, else the words alone. Where Beside is empty they stand under.
type PrinciplePlaces struct {
	Shown, Beside, Alone image.Rectangle
	Photograph           int // the most a photograph is tall
	Px                   int
}

// BeliefPlaces are those of a belief: the question, the chart with what stands under it, the
// conditions with what stands under those.
type BeliefPlaces struct {
	Question        image.Rectangle
	Chart           image.Rectangle
	Conditions      atlas.Column
	Columns         int // the conditions stand in
	Words           atlas.Passage
	ChartTall, Bars int // the box of the chart; its place from the left of Chart
	Below           int // from the foot of that box to the first line under it
}

func (g *Geometry) science() {
	x, w := g.Across()
	top, foot := atlas.PageTop, g.End()
	if g.Wide() {
		g.Science = scienceWide(x, w, top, foot)
		return
	}
	g.Science = scienceTall(x, w, top, foot)
}

// scienceSide is how wide the drawings and the photographs beside a group are; axisRoom is what the
// names of a scale take.
const (
	scienceSide = 260
	axisRoom    = 100
)

func scienceWide(x, w, top, foot int) Science {
	const (
		drawn, tall, apart      = 900, 580, 40
		formula, letters, keys  = 104, 204, 474 // under the top
		keyAcross, keyDown      = 330, 66
		question, chart, column = 132, 596, 1090
		below                   = 174
		titles, worked          = 48, 62
		heading                 = 62 // from the question to what is under it
	)
	right := x + drawn + apart
	of := Science{
		List:      PrincipleList{Of: image.Rect(x, top, x+w, foot), Across: 3, Side: scienceSide, Gap: 20},
		Principle: PrinciplePlaces{Shown: image.Rect(x, top, x+drawn, foot), Beside: image.Rect(right, top, x+w, foot), Alone: image.Rect(x, top, x+w, foot), Photograph: 700, Px: atlas.ReadPx},
	}
	of.Extracted = ExtractedPlaces{
		Drawing: rect(x, top, drawn, tall), Formula: image.Pt((right+x+w)/2, top+formula), FormulaPx: 68, Letters: atlas.Column{X: right, Room: x + w - right, TitleY: top + letters}, Worked: worked,
		Words: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: top + tall + titles}, Px: atlas.SmallPx},
	}
	for i := range of.Extracted.Keys {
		of.Extracted.Keys[i] = image.Pt(right+30+keyAcross*(i%2), top+keys+keyDown*(i/2))
	}
	second := x + column + apart
	of.Belief = BeliefPlaces{
		Question: rect(x, top, w, question), Chart: image.Rect(x, top+question+heading, x+column, foot), ChartTall: chart, Below: below, Bars: axisRoom,
		Conditions: atlas.Column{X: second, Room: x + w - second, TitleY: top + question + heading}, Columns: 1, Words: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: top + question + heading}, Foot: foot, Px: 48},
	}
	return of
}

func scienceTall(x, w, top, foot int) Science {
	const (
		drawn, tall, apart     = 820, 640, 40
		formula, letters, keys = 110, 250, 48
		keyAcross, keyDown     = 480, 64
		question, chart        = 132, 520
		below                  = 160
		titles, worked         = 62, 104
	)
	right := x + drawn + apart
	of := Science{
		List:      PrincipleList{Of: image.Rect(x, top, x+w, foot), Across: 2, Side: scienceSide, Gap: 24},
		Principle: PrinciplePlaces{Shown: image.Rect(x, top, x+w, foot), Alone: image.Rect(x, top, x+w, foot), Photograph: 760, Px: atlas.ReadPx},
	}
	of.Extracted = ExtractedPlaces{
		Drawing: rect(x, top, drawn, tall), Formula: image.Pt((right+x+w)/2, top+formula), FormulaPx: 80, Letters: atlas.Column{X: right, Room: x + w - right, TitleY: top + letters}, Worked: worked,
		Words: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: top + tall + keys + keyDown + 84}, Px: atlas.SmallPx + 4},
	}
	for i := range of.Extracted.Keys {
		of.Extracted.Keys[i] = image.Pt(x+27+keyAcross*(i%2), top+tall+keys+keyDown*(i/2))
	}
	of.Belief = BeliefPlaces{
		Question: rect(x, top, w, question), Chart: image.Rect(x, top+question+titles, x+w, foot), ChartTall: chart, Below: below, Bars: axisRoom,
		Conditions: atlas.Column{X: x, Room: w}, Columns: 2, Words: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: top + question + titles}, Foot: foot, Px: 48},
	}
	return of
}
