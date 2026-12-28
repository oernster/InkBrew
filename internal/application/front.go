package application

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// FrontPage is what the front page shows: the coffee of the day and what the drawings on its tiles
// are made of.
type FrontPage struct {
	Day   DayTile
	Under []string // the line of each of Subjects, in their order
	// Faces are the photographs on the tile of a subject, by their IDs.
	Faces map[Subject][]string
	// Grown is the map of the countries that harvested any in the last year known: each of them
	// counts 1.
	Grown    WorldTile
	Molecule *molecules.Molecule // nil for none
	Years    []int               // those of every moment
	Foot     string
}

// WorldTile is the map of the subject's tile before its size is known.
type WorldTile struct{ of atlas.MapChart }

// The tile's map: the middle of it and the least of the world it shows, in degrees.
const (
	tileWest, tileEast = -172, 178
	tileMiddle         = 10
	tileLeast          = 124
)

// On is the map as it lies on room.
func (t WorldTile) On(room image.Point) atlas.MapChart {
	const half = 2
	tall := max((tileEast-tileWest)*float64(room.Y)/float64(room.X), tileLeast) / half
	e := geography.Extent{West: tileWest, East: tileEast, South: tileMiddle - tall, North: tileMiddle + tall, Squeeze: 1}
	t.of.Frame = e.On(e.Whole(), room.X, room.Y)
	return t.of
}

// faced are the degrees of roast on the tile of the bean, by their place from the palest; the last
// stands beside them.
var faced = []int{0, 3, 6}

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	grown := map[string]int{}
	for _, c := range d.Growers.Growing(d.Growers.Last()) {
		grown[c.ID] = 1
	}
	of := FrontPage{
		Day: d.coffeeOfTheDay(), Faces: map[Subject][]string{Bean: d.facesOfTheBean()}, Grown: WorldTile{atlas.MapChart{Outlines: d.Outlines, Counts: grown}},
		Foot: fmt.Sprintf("Green: countries that grew coffee in %d, FAO. Each photograph is credited on its own page.", d.Growers.Last()),
	}
	for s, id := range map[Subject]string{Plant: "front-plant", Grinding: "front-grinding", Brewing: "front-brewing", Hot: "front-hot", Cold: "front-cold"} {
		if g := d.Groups.One(id); g != nil {
			of.Faces[s] = g.Faces
		}
	}
	if all := d.Caffeine.Molecules.All(); len(all) > 0 {
		of.Molecule = &all[0]
	}
	under := d.under()
	for _, s := range Subjects {
		of.Under = append(of.Under, under[s])
	}
	for _, m := range d.Moments.Dated() {
		of.Years = append(of.Years, m.Year)
	}
	return of
}

func (d *Desk) facesOfTheBean() (out []string) {
	all := d.Measured.Degrees.All()
	for _, i := range append(faced[:len(faced):len(faced)], len(all)-1) {
		if i >= 0 && i < len(all) {
			out = append(out, all[i].Photograph)
		}
	}
	return out
}

// principles is how many subjects the pages of the science list.
func (d *Desk) principles() (n int) {
	for _, g := range d.Groups.Of(groups.Science) {
		n += len(g.Members)
	}
	return n
}

// DayTile is the coffee of the day as the front page shows it, with the first sentences its source
// has of it. ID names its page; it is empty where nothing has all it takes. Under is what else is
// said of it in a line: its own name and where it is from.
type DayTile struct {
	ID                          told.Ref
	Name, Under, Shown, Caption string
	Told                        string
}

// DayHeading stands over it.
const DayHeading = "Coffee of the day"

// The words told of it may have so many letters: fewer say too little, more do not fit.
const (
	leastTold = 40
	mostTold  = 200
)

// Words that open a sentence which leans on the one before it.
var leaning = []string{"It ", "Its ", "They ", "Their ", "This ", "These ", "Such "}

// toldOf are as many whole sentences as fit, from the first that stands alone; empty where that one
// does not fit or says too little.
func toldOf(some []cited.Words) (told string) {
	if len(some) == 0 {
		return ""
	}
	for _, s := range some[0].Sentences {
		if told == "" && slices.ContainsFunc(leaning, func(w string) bool { return strings.HasPrefix(s, w) }) {
			continue
		}
		longer := strings.TrimSpace(told + " " + s)
		if utf8.RuneCountInString(longer) > mostTold {
			break
		}
		told = longer
	}
	if utf8.RuneCountInString(told) < leastTold {
		return ""
	}
	return told
}

// joined are the words of a line that are there, each once.
func joined(some ...string) string {
	var out []string
	for _, s := range some {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return strings.Join(out, ", ")
}

// theDays are the brewers, the drinks, the plants and the customs that have a photograph and words
// that fit, in an order that mixes the sorts.
func (d *Desk) theDays() (out []DayTile) {
	add := func(sort, id, name, under string, words []cited.Words, shots []string) {
		held, says := d.Gallery.Held(shots), toldOf(words)
		if len(held) > 0 && says != "" {
			out = append(out, DayTile{ID: told.Ref(sort + "/" + id), Name: name, Under: under, Shown: held[0].ID, Caption: held[0].Shows, Told: says})
		}
	}
	for _, v := range d.Wares.Of(things.Brewer, things.Plain, things.Milk, things.Spirit, things.Steeped, things.Cooled) {
		add("thing", v.ID, v.Named(), joined(v.Own, v.Place), v.Words, v.Photographs)
	}
	for _, v := range d.Species.All() {
		add("species", v.ID, v.Name, joined(v.Trade, "a species of coffee"), v.Words, v.Photographs)
	}
	for _, v := range d.Subjects.Of(subjects.Variety) {
		add("subject", v.ID, v.Title, "a variety of coffee", v.Words, v.Photographs)
	}
	for _, v := range d.Customs.All() {
		add("custom", v.ID, v.Name, joined(v.Native, v.Where), v.Words, v.Photographs)
	}
	last := func(r told.Ref) string { sort, id := r.Of(); return id + "/" + sort }
	slices.SortFunc(out, func(p, q DayTile) int { return cmp.Compare(last(p.ID), last(q.ID)) })
	return out
}

// coffeeOfTheDay goes by the date alone, so it stays all day and changes at midnight (FR-019).
func (d *Desk) coffeeOfTheDay() DayTile {
	of := d.theDays()
	if len(of) == 0 {
		return DayTile{}
	}
	return of[d.own.Today().Turn(len(of))]
}
