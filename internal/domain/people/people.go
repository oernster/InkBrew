// Package people is who had a part in the story of coffee.
package people

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// Person is one of them. Life is the dates as a source prints them, empty where none does; LifeFrom that
// source, with no name where it is that of the words. Year sorts them, 0 where nobody knows it. Legend says that he is told of and no
// more; Contested what is not settled about what somebody did. Photograph is the ID of a picture: Face says
// that it shows the person, House that it is the house alone; else it is of something they made.
type Person struct {
	ID, Name, Role, Life string
	LifeFrom             cited.Source
	Year                 int
	Legend               bool
	Contested            string
	Words                []cited.Words
	Also                 []told.Aside
	Moments              []string
	Photograph           string
	Face, House          bool
}

// List is the people in the order they lived.
type List struct{ *keyed.List[Person] }

// New is a list of people.
func New(all []Person) *List {
	return &List{keyed.New(all, func(p *Person) string { return p.ID })}
}
