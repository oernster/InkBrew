// Package readings is when the sources were read.
package readings

import (
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
)

// Reading is one of them: what was read and the day.
type Reading struct {
	ID, Of string
	Day    dates.Date
}

// List is all of them.
type List struct{ *keyed.List[Reading] }

// New is a list of readings.
func New(all []Reading) *List {
	return &List{keyed.New(all, func(r *Reading) string { return r.ID })}
}

// On is the day one of them was read in words; empty for one there is none of.
func (l *List) On(id string) string {
	if r := l.One(id); r != nil {
		return r.Day.Format("2 January 2006")
	}
	return ""
}
