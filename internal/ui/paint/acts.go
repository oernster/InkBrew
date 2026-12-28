package paint

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
)

// Where the acts of each subject's own pages start; they are beside those pages.
const (
	WorldActs = atlas.Own + atlas.Each*iota
	PlantActs
	BeanActs
	GrindingActs
	MechanismActs // a grinder or a brewer cut open
	BrewingActs
	DrinksActs
	CaffeineActs
	DecafActs // how caffeine is taken out
	ScienceActs
	LaboratoryActs
	HistoryActs
	FrontActs
)

// SeeDay opens the page of the coffee of the day.
const SeeDay = FrontActs

// firsts are the foot's second control: from an inner page of a subject the way back to the one it
// opens on, from that one the way on to another subject.
var firsts = atlas.Firsts{Control: map[int]atlas.Control{}, Onward: map[int]atlas.Control{}}

func init() {
	for _, of := range []struct {
		from  application.Subject
		first string // what the page it opens on is called at the foot
		on    application.Subject
	}{
		{application.World, "World", application.Plant}, {application.Plant, "Plant", application.Bean},
		{application.Bean, "Steps", application.Grinding}, {application.Grinding, "Grinders", application.Brewing},
		{application.Brewing, "Brewers", application.Hot}, {application.Hot, application.Hot.String(), application.Cold},
		{application.Cold, application.Cold.String(), application.Hot}, {application.Caffeine, application.Caffeine.String(), application.Laboratory},
		{application.Science, "Science", application.Laboratory}, {application.History, "History", application.World},
		{application.Laboratory, atlas.ToList.Label, application.Science},
	} {
		firsts.Control[int(of.from)] = atlas.Control{Label: of.first, Nav: atlas.NavFirst}
		if of.first == atlas.ToList.Label {
			firsts.Control[int(of.from)] = atlas.ToList
		}
		firsts.Onward[int(of.from)] = atlas.Control{Label: of.on.String(), Act: atlas.Open, At: slices.Index(application.Subjects, of.on)}
	}
}
