// Package groups is what the pages that open a subject put together: the brewers of one kind, the drinks
// with milk, the principles of water.
package groups

import (
	"slices"

	"remarkablepro-common/domain/keyed"
)

// The subjects that have groups. Front holds the photographs of the tiles.
const (
	Bean     = "bean"
	Grinding = "grinding"
	Brewing  = "brewing"
	Hot      = "hot"
	Cold     = "cold"
	Science  = "science"
	Front    = "front"
)

// On are all of them.
var On = []string{Bean, Grinding, Brewing, Hot, Cold, Science, Front}

// Group is one of them. On is the subject it is of; Members are the IDs of what is in it, in their
// order. Faces are the photographs it is shown by.
type Group struct {
	ID, On, Name, Line string
	Members, Faces     []string
}

// List is the groups in their order.
type List struct{ *keyed.List[Group] }

// New is a list of groups.
func New(all []Group) *List {
	return &List{keyed.New(all, func(g *Group) string { return g.ID })}
}

// Of are those of one subject.
func (l *List) Of(on string) []*Group {
	return l.Where(func(g *Group) bool { return g.On == on })
}

// With is the group of a subject that something is in; nil for none.
func (l *List) With(on, member string) *Group {
	for _, g := range l.Of(on) {
		if slices.Contains(g.Members, member) {
			return g
		}
	}
	return nil
}
