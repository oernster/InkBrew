package application

// Subject is a part of the app with a tile of its own. What is kept has its number, so a new
// one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	World
	Plant
	Bean
	Grinding
	Brewing
	Hot
	Cold
	Caffeine
	Science
	History
	Laboratory
	subjectCount
)

// Subjects are those with a tile on the front page, in the order of the tiles (FR-001).
var Subjects = []Subject{World, Plant, Bean, Grinding, Brewing, Hot, Cold, Caffeine, Science, History, Laboratory}

// Page is what is showing with where each subject was left since the app opened. A bookmark is
// one with its own subject's place alone. What is kept has the names of its fields, so a new
// one is added and none is renamed.
type Page struct {
	Subject    Subject
	World      WorldAt
	Plant      PlantAt
	Bean       BeanAt
	Grinding   GrindingAt
	Brewing    BrewingAt
	Hot, Cold  DrinksAt
	Caffeine   CaffeineAt
	Science    ScienceAt
	History    HistoryAt
	Laboratory LaboratoryAt
}

// Of is the subject showing; At the page with another in its place.
func (p Page) Of() Subject { return p.Subject }

func (p Page) At(s Subject) Page {
	p.Subject = s
	return p
}

// With is p gone to from's subject at the place from has in it.
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case World:
		p.World = p.World.with(from.World)
	case Plant:
		p.Plant = p.Plant.with(from.Plant)
	case Bean:
		p.Bean = p.Bean.with(from.Bean)
	case Grinding:
		p.Grinding = p.Grinding.with(from.Grinding)
	case Brewing:
		p.Brewing = p.Brewing.with(from.Brewing)
	case Hot:
		p.Hot = p.Hot.with(from.Hot)
	case Cold:
		p.Cold = p.Cold.with(from.Cold)
	case Caffeine:
		p.Caffeine = p.Caffeine.with(from.Caffeine)
	case Science:
		p.Science = p.Science.with(from.Science)
	case History:
		p.History = p.History.with(from.History)
	case Laboratory:
		p.Laboratory = p.Laboratory.with(from.Laboratory)
	}
	return p
}
