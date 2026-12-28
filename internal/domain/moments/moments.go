// Package moments is the story of coffee: dated events and a few legends, each as its source tells it.
package moments

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// The sorts that are told plainly and can each be chosen (FR-068), with that of a story that is no
// event (FR-066).
const (
	Slavery      = "slavery"
	ForcedLabour = "forced labour"
	Land         = "land"
	Legend       = "legend"
)

// Sorts are what a moment may be, in the order they are offered.
var Sorts = []string{
	"trade", "planting", "founding", "ruling", "opening", "patent filed", "patent granted", "making", "sale", Slavery, ForcedLabour, Land, "labour", "disease", "adoption", "publication", "transfer", "politics",
	"independence", "custom", "naming", "recognition", "account", "performance", "experiment", "demonstration", Legend,
}

// Regions are the parts of the world, in the order of their lines of time.
var Regions = []string{"Africa", "Middle East", "Asia", "Europe", "South America", "North America", "Oceania"}

// Pace is how the line of time goes: closer together where less is told.
var Pace = dates.Pace{{From: 1400, To: 1600, Step: 100, Share: 14}, {From: 1600, To: 1800, Step: 50, Share: 28}, {From: 1800, To: 2025, Step: 10, Share: 58}}

// Patent is a record of which only the number, the title and the dates are taken. Filed is empty where
// the record prints none; Title where what is held of it is misprinted.
type Patent struct {
	Number, Title      string
	Filed, Granted     string
	Inventor, Assigned string
	Address            string
}

// Moment is one of them. Date is as its source writes it, Year what sorts it and Order what sorts those of
// one year. A Legend is no event and is never drawn as a date. Contested is what is not settled about it. Countries are IDs.
type Moment struct {
	ID, Title, Date string
	Year, Order     int
	Sort            string
	Legend          bool
	Region, Place   string
	Countries       []string
	Words           []cited.Words
	Also            []told.Aside
	People          []string
	Contested       string
	Patent          *Patent
	Photographs     []string
}

// List is the moments by date. Events are those that are no legend.
type List struct {
	*keyed.List[Moment]
	Events *keyed.List[Moment]
}

// New is a list of moments.
func New(all []Moment) *List {
	id := func(m *Moment) string { return m.ID }
	events := slices.DeleteFunc(slices.Clone(all), func(m Moment) bool { return m.Legend })
	return &List{keyed.New(all, id), keyed.New(events, id)}
}

// Dated are those that are no legend.
func (l *List) Dated() []*Moment { return l.Where(func(m *Moment) bool { return !m.Legend }) }

// In are the moments of a country; With those somebody had a part in.
func (l *List) In(country string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.Countries, country) })
}

func (l *List) With(person string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.People, person) })
}
