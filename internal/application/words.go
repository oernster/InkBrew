package application

import (
	"fmt"

	"inkbrew/internal/domain/things"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Everything about coffee, from bean to pot."

// Kinds of page (FR-002).
const (
	sourced = "Sources"
	// measuredHere is of the figures of a study.
	measuredHere = "Measured"
	worked       = "Worked out"
	// schematic is of a drawing of the app's own.
	schematic = "Schematic"
)

const (
	// notFor ends every subject's part of About these figures (FR-079).
	notFor = "This is for finding out about coffee. It does not hold every place, drink or brewer there is. What was measured is of the coffee of one study and not of your cup. Nothing here is advice about health or about how much to drink. InkBrew is not connected with any maker or seller of coffee."
)

// What stands for a value that is not there.
const (
	NotKnown = "not known" // no source gives it (FR-005)
	NotGiven = "not given" // the study or the recipe does not say it
)

var names = [subjectCount]string{
	World: "World", Plant: "Plant", Bean: "Bean", Grinding: "Grinding", Brewing: "Brewing", Hot: "Hot coffee", Cold: "Cold coffee",
	Caffeine: "Caffeine", Science: "Science", History: "History", Laboratory: "Laboratory",
}

func (s Subject) String() string { return names[s] }

// under are the lines under the subjects' names on their tiles, with how many of each are built
// in.
func (d *Desk) under() (out [subjectCount]string) {
	drinks := func(s Subject) string {
		sorts, _ := drinksOf(s)
		return fmt.Sprintf("%d drinks", len(d.Wares.Of(sorts...)))
	}
	return [subjectCount]string{
		World:      fmt.Sprintf("%d growing places", len(d.Growers.Growing(d.Growers.Last()))),
		Plant:      fmt.Sprintf("%d species", len(d.Species.All())),
		Bean:       fmt.Sprintf("%d degrees of roast", len(d.Measured.Degrees.All())),
		Grinding:   fmt.Sprintf("%d grinders", len(d.Wares.Of(things.Grinder))),
		Brewing:    fmt.Sprintf("%d brewers", len(d.Wares.Of(things.Brewer))),
		Hot:        drinks(Hot),
		Cold:       drinks(Cold),
		Caffeine:   fmt.Sprintf("%d measurements", len(d.Caffeine.Values.All())),
		Science:    fmt.Sprintf("%d subjects", d.principles()),
		History:    fmt.Sprintf("%d moments", len(d.Moments.Dated())),
		Laboratory: fmt.Sprintf("%d experiments", len(experiments)),
	}
}
