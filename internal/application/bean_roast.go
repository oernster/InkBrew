package application

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/measured"
)

// What is said of the degrees and of the measured roasts wherever they are shown.
const (
	workedCelsius = "The photographer gives each temperature in Fahrenheit; the Celsius beside it is worked out."
	onlyJoined    = "The dashed lines only join the points: nothing between them was measured."
	ofTheRoaster  = "The study takes the first point as the heat of the roaster and the other four as that of the beans."
	notTheSame    = "Names for roasts are not the same everywhere."
	oneCoffee     = "One Brazilian coffee, stopped at eleven temperatures."
)

func inFahrenheit(f int) string { return fmt.Sprintf("%d °F", f) }

func inCelsius(d *measured.Degree) string { return fmt.Sprintf("%d °C", d.Celsius()) }

func degreeShown(shot string) func(measured.Degree) bool {
	return func(d measured.Degree) bool { return d.Photograph == shot }
}

// DegreeTile is a degree among the eleven.
type DegreeTile struct {
	Shot, Fahrenheit, Celsius string
	On                        bool
}

// DegreePage is a degree of roast large, then all of them (FR-036). Near are sentences of what
// happens to a bean near that heat; none where nothing told of does.
type DegreePage struct {
	Shot, Fahrenheit, Celsius string
	Name                      string
	NotTheSame, Coffee        string
	Worked                    string
	Near                      []string
	All                       []DegreeTile
	Place                     string
	Less, More                bool
}

func (d *Desk) degree() *measured.Degree { return &d.Measured.Degrees.All()[d.page.Bean.Degree] }

// cracks are the subjects whose sentences name the heat at which a bean cracks; printedHeat finds it.
var (
	cracks      = []string{"first-crack", "second-crack"}
	printedHeat = regexp.MustCompile(`\((\d+) °F\)`)
)

// nearHeat is how far in Fahrenheit a crack may be from a degree to be told of beside it: the least
// step between two degrees is twice that.
const nearHeat = 5

func (d *Desk) crackWords() (out []cited.Words) {
	for _, id := range cracks {
		out = append(out, d.Subjects.One(id).Words...)
	}
	return out
}

// near are the sentences of the crack told of near a heat.
func (d *Desk) near(fahrenheit int) (out []string) {
	for _, w := range d.crackWords() {
		if of := printedHeat.FindStringSubmatch(strings.Join(w.Sentences, " ")); of != nil {
			if at, _ := strconv.Atoi(of[1]); max(at-fahrenheit, fahrenheit-at) <= nearHeat {
				out = append(out, w.Sentences...)
			}
		}
	}
	return out
}

// TheDegree is that page.
func (d *Desk) TheDegree() DegreePage {
	at, of, all := d.page.Bean.Degree, d.degree(), d.Measured.Degrees.All()
	page := DegreePage{
		Shot: of.Photograph, Fahrenheit: inFahrenheit(of.Fahrenheit), Celsius: inCelsius(of), Name: "Its photographer's name for it: " + of.Name + ".",
		NotTheSame: notTheSame, Coffee: oneCoffee, Worked: workedCelsius, Near: d.near(of.Fahrenheit),
		Place: fmt.Sprintf("%d of %d", at+1, len(all)), Less: at > 0, More: at < len(all)-1,
	}
	for i := range all {
		page.All = append(page.All, DegreeTile{Shot: all[i].Photograph, Fahrenheit: inFahrenheit(all[i].Fahrenheit), Celsius: inCelsius(&all[i]), On: i == at})
	}
	return page
}

// SeeDegreeAt shows a degree by its place among them.
func (d *Desk) SeeDegreeAt(place int) { d.page.Bean.Degree = place }

// roastStudy is the ID of the study the measured roasts are from.
const roastStudy = "beansfour2026"

// RoastPoint is a moment of a roast: in minutes and in degrees Celsius, with both as printed.
type RoastPoint struct {
	Minutes, Celsius float64
	Time, Heat       string
}

// RoastLine is one of the measured roasts: where its coffee is from and what species it is of.
type RoastLine struct {
	Name, From, Sort string
	Points           []RoastPoint
}

// RoastsPage is all of them (FR-037).
type RoastsPage struct {
	Across, Up         atlas.Scale
	Moments            []string
	Lines              []RoastLine
	Joined, TheRoaster string
}

// The scales of the chart: minutes and degrees Celsius.
const (
	lastMinute, minuteSteps      = 16, 8
	coolest, hottest, coolToHeat = 60, 240, 6
	aMinute                      = 60 // seconds
)

// TheRoasts is that page.
func (d *Desk) TheRoasts() RoastsPage {
	page := RoastsPage{Across: atlas.ScaleOf(0, lastMinute, minuteSteps, ""), Up: atlas.ScaleOf(coolest, hottest, coolToHeat, ""), Joined: onlyJoined, TheRoaster: ofTheRoaster}
	for i, r := range d.Measured.Roasts.All() {
		from, sort, _ := strings.Cut(strings.TrimSuffix(r.Name, ")"), " (")
		line := RoastLine{Name: r.Name, From: from, Sort: sort}
		for _, p := range r.Points {
			if i == 0 {
				page.Moments = append(page.Moments, p.Moment)
			}
			line.Points = append(line.Points, RoastPoint{
				Minutes: float64(p.Seconds) / aMinute, Celsius: p.Celsius,
				Time: fmt.Sprintf("%d:%02d", p.Seconds/aMinute, p.Seconds%aMinute), Heat: fmt.Sprintf("%.1f °C", p.Celsius),
			})
		}
		page.Lines = append(page.Lines, line)
	}
	return page
}
