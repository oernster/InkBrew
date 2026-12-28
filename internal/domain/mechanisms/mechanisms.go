// Package mechanisms is how the brewers and the grinders work, cut open and drawn stage by stage.
package mechanisms

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/outlines"
)

// The patterns of what flows and of what is ground, which the drawings have besides the shared ones:
// each is a Tile.
const (
	Water  cutaway.Pattern = "water"
	Coffee cutaway.Pattern = "coffee"
	Loose  cutaway.Pattern = "loose" // grounds in the drink
	Rings  cutaway.Pattern = "rings"
	Grains cutaway.Pattern = "grains"
)

// Tiled are those that are tiles.
var Tiled = []cutaway.Pattern{Water, Coffee, Loose, Rings, Grains}

// Mark is a stroke of a tile along its points, closed and filled where Fill has a colour; one with a
// Round is a ring of that radius about its one point.
type Mark struct {
	Points       []outlines.Point
	Round, Width float64
	Colour, Fill string
}

// Tile is a pattern by the marks on a square of it, whose side is in pixels of the page.
type Tile struct {
	ID    cutaway.Pattern
	Side  int
	Marks []Mark
}

// LineStyle is how the lines of a style are drawn, in pixels of the page. Moves says it ends in an
// arrow; Casing is the width of the paler line under it. A stream has a Core of its liquid with a dashed Thread along
// it.
type LineStyle struct {
	ID            cutaway.Style
	Width, Casing float64
	Moves         bool
	On, Off       float64
	Core, Thread  float64
}

// Role is what a surface is, which gives its colour and pattern in the key.
type Role struct {
	ID, Name, Colour string
	Pattern          cutaway.Pattern
}

// Stage is what is told of one of the drawings. One has no words.
type Stage struct {
	Name  string
	Words []cited.Words
}

// Mechanism is one of them. Title is what its page is called. Pressure says that it works under some, so
// that its page says it is no guide to opening one. Key are the IDs of the roles in the order of the key.
// Credit is what the page's credit line has to add.
type Mechanism struct {
	ID, Name, Title string
	Pressure        bool
	Key             []string
	Credit          string
	Stages          []Stage
}

// List is the mechanisms with their drawings and what those are drawn with.
type List struct {
	*keyed.List[Mechanism]
	Roles    *keyed.List[Role]
	Tiles    []Tile
	Lines    []LineStyle
	drawings map[string][]cutaway.Stage
}

// New is a list of mechanisms with the drawings of each by its ID.
func New(all []Mechanism, drawings map[string][]cutaway.Stage, roles []Role, tiles []Tile, lines []LineStyle) *List {
	return &List{
		List: keyed.New(all, func(m *Mechanism) string { return m.ID }), Roles: keyed.New(roles, func(r *Role) string { return r.ID }),
		Tiles: tiles, Lines: lines, drawings: drawings,
	}
}

// Drawn are the drawings of a mechanism, one a stage.
func (l *List) Drawn(id string) []cutaway.Stage { return l.drawings[id] }

// KeyTo are the roles that a stage of a mechanism shows, in the order of its key.
func (l *List) KeyTo(m *Mechanism, stage int) (out []*Role) {
	there := map[string]bool{}
	for _, v := range l.drawings[m.ID][stage].Surfaces {
		there[v.Role] = true
	}
	for _, id := range m.Key {
		if there[id] {
			out = append(out, l.Roles.One(id))
		}
	}
	return out
}
