// Package subjects is what has a page of its own words: the plant with its varieties, parts and pests,
// the steps from the cherry to the bean, the principles, caffeine and the beliefs that were tested.
package subjects

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// Sort is what a subject is, which says whose page shows it.
type Sort string

// The sorts there are.
const (
	Plant          Sort = "plant"
	Variety        Sort = "variety"
	Part           Sort = "part" // of the plant or the cherry
	Growing        Sort = "growing"
	Pest           Sort = "pest"
	Step           Sort = "step" // from the cherry to the bean
	Heat           Sort = "heat" // what roasting does
	Science        Sort = "science"
	Caffeine       Sort = "caffeine"
	Decaffeination Sort = "decaffeination"
	Belief         Sort = "belief"
)

// Sorts are all of them.
var Sorts = []Sort{Plant, Variety, Part, Growing, Pest, Step, Heat, Science, Caffeine, Decaffeination, Belief}

// Table is figures as their source prints them.
type Table struct {
	Heads []string
	Rows  [][]string
	From  cited.Source
}

// Letter is one of a formula's with what it stands for.
type Letter struct{ Name, Value string }

// Formula is a law in its letters.
type Formula struct {
	Text    string
	Letters []Letter
	From    cited.Source
}

// Subject is one of them. Line stands under its name in a list. Parents are what a variety comes from,
// Children the varieties from it. See names pages of other sorts, as "thing/moka". Differ are the words
// of sources that do not agree. Shows are the places of the sentences of its Words that its page shows, the
// weightiest first; none for all that have room.
type Subject struct {
	ID          string
	Sort        Sort
	Title, Line string
	Parents     string
	Children    []string
	Words       []cited.Words
	Shows       []int
	Also        []told.Aside
	Differ      []told.Aside
	Photographs []string
	Facts       []told.Fact
	Moments     []string
	See         []told.Ref
	Table       *Table
	Formula     *Formula
}

// List is all of them, those of one sort in the order they are shown.
type List struct{ *keyed.List[Subject] }

// New is a list of subjects.
func New(all []Subject) *List {
	return &List{keyed.New(all, func(s *Subject) string { return s.ID })}
}

// Of are those of one sort.
func (l *List) Of(sort Sort) []*Subject {
	return l.Where(func(s *Subject) bool { return s.Sort == sort })
}
