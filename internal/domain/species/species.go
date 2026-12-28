// Package species is the species of Coffea as Kew's list has them.
package species

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// Area is a part of the world a species grows in, as Kew names it. Country is the ID of the one it
// is, empty where it is none of the growing ones.
type Area struct {
	Name, Country                 string
	Introduced, Doubtful, Extinct bool
}

// Species is one of them. Trade is what its beans are sold as, where they are. Range and Home are where
// it is from, as Kew writes it and in full words. Others are the names it has had. Kew is its number
// there.
type Species struct {
	ID, Name, Authors, Published string
	Trade, Range, Home           string
	Form, Climate                string
	Areas                        []Area
	Others                       []string
	Words                        []cited.Words
	Differ                       []told.Aside
	Photographs                  []string
	Kew                          string
}

// List is the species by name.
type List struct{ *keyed.List[Species] }

// New is a list of species.
func New(all []Species) *List {
	return &List{keyed.New(all, func(s *Species) string { return s.ID })}
}

// In are those that grow in a country, with whether each was brought there.
func (l *List) In(country string) (native, brought []*Species) {
	for i := range l.All() {
		s := &l.All()[i]
		for _, a := range s.Areas {
			if a.Country != country || a.Extinct {
				continue
			}
			if a.Introduced {
				brought = append(brought, s)
			} else {
				native = append(native, s)
			}
			break
		}
	}
	return native, brought
}
