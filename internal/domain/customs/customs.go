// Package customs is how coffee is drunk in one place and another.
package customs

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// Custom is one of them. Native is its own name; What says what it is in a line and Where whose it is.
// Countries are two letters each, not all of them of a country that grows coffee.
type Custom struct {
	ID, Name, Native, What, Where string
	Countries                     []string
	Words                         []cited.Words
	Also                          []told.Aside
	Photographs                   []string
	See                           []told.Ref
}

// List is the customs in their order.
type List struct{ *keyed.List[Custom] }

// New is a list of customs.
func New(all []Custom) *List {
	return &List{keyed.New(all, func(c *Custom) string { return c.ID })}
}

// In are those of a country (FR-070).
func (l *List) In(country string) []*Custom {
	return l.Where(func(c *Custom) bool { return slices.Contains(c.Countries, country) })
}
