package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Mechanism is the pages of the grinders and the brewers cut open.
type Mechanism struct {
	Panel image.Rectangle // with the drawing, its names and what it says of itself
	Room  image.Rectangle // of the drawing with the names beside it
	Drawn image.Rectangle // of the drawing alone
	Names int             // the room a name has beside it
	NoteY int             // the first line of what the drawing says of itself
	// Side is what stands beside the panel, its first heading's top at TitleY.
	Side atlas.Column
	// Keys are the samples of the key side by side; Across says how many stages stand so.
	Keys int
	// Split is where the arrows of the stages end; Rest where the button beside them starts.
	Split, Rest int
	// WaysAcross says that the ways to other pages stand side by side.
	WaysAcross bool
	// StageFoot and KeyFoot are what stands free under the stages and under the key.
	StageFoot, KeyFoot int
	TitleRoom          int // beside the icon and the word for the kind of page
	WordsPx            int
}

// StagesAcross is how many names of so many stages stand side by side.
func (m Mechanism) StagesAcross(n int) int {
	const two, three = 2, 3
	switch {
	case !m.WaysAcross:
		return 1
	case n == three:
		return three
	}
	return two
}

func (g *Geometry) mechanism() {
	const (
		aside, down, foot = 12, 20, 146 // the drawing with its names from the panel's edges
		column            = 240         // what the names take on each side
		note              = 66          // from the panel's foot up to the first note
		apart             = 16
	)
	var m Mechanism
	if g.Wide() {
		m = Mechanism{Panel: rect(atlas.Margin, atlas.PageTop, 1300, 1112), Names: 250, Keys: 2, Split: 1340, Rest: 1376, StageFoot: 22, KeyFoot: 44, TitleRoom: 1220, WordsPx: atlas.SmallPx}
		m.Side = atlas.Column{X: m.Rest, Room: 744, TitleY: atlas.PageTop}
	} else {
		m = Mechanism{Panel: rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 1070), Names: 330, Keys: 4, Split: 960, Rest: 976, WaysAcross: true, StageFoot: 14, KeyFoot: 32, TitleRoom: 980, WordsPx: atlas.KeyPx}
		m.Side = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: m.Panel.Max.Y + apart}
	}
	p := m.Panel
	m.Room = image.Rect(p.Min.X+aside, p.Min.Y+down, p.Max.X-aside, p.Max.Y-foot)
	m.Drawn = image.Rect(m.Room.Min.X+column, m.Room.Min.Y, m.Room.Max.X-column, m.Room.Max.Y)
	m.NoteY = p.Max.Y - note
	g.Mechanism = m
}
