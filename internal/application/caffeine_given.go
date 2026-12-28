package application

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/caffeine"
)

// brewed is a way of brewing in short, with what a time or a heat goes with: "steeped" for, "steeped" at.
type brewed struct{ short, how string }

// waysOfBrewing are those whose name is not short enough to stand in a bar.
var waysOfBrewing = map[string]brewed{
	"cold brew (steeped)":   {"cold", "steeped"},
	"cafetiere (hot)":       {"hot", "cafetière"},
	"plain infusion (hot)":  {"hot", "infused"},
	"cold brew from a shop": {"cold, from a shop", "steeped"},
	"ice drip":              {"ice drip", "dripped"},
	"V60":                   {"V60", "poured"},
}

// howBrewed is how a value's drink was brewed in short.
func howBrewed(v *caffeine.Value) brewed {
	return cmp.Or(waysOfBrewing[v.Method], brewed{v.Method, "brewed"})
}

// The parts of what a study says of a value, each with its name on the page of one.
type given struct {
	name     string
	brewing  bool // of a drink that was made: a study of beans made none
	of       func(*caffeine.Value) string
	together string // after how the drink was brewed, as "at"
}

var (
	itsCoffee  = given{name: "Coffee", of: coffeeOf}
	itsSpecies = given{name: "Species", of: func(v *caffeine.Value) string { return text.Capital(v.Species) }}
	itsRoast   = given{name: "Roast", of: func(v *caffeine.Value) string { return v.Roast }}
	itsGrind   = given{name: "Grind", of: func(v *caffeine.Value) string { return v.Grind }}
	itsWay     = given{name: "Way of brewing", of: wayOf}
	itsDose    = given{name: "Dry coffee", brewing: true, of: doseOf, together: "dry coffee"}
	itsWater   = given{name: "Water", brewing: true, of: func(v *caffeine.Value) string { return v.Water }, together: "water"}
	itsDrink   = given{name: "Drink made", brewing: true, of: func(v *caffeine.Value) string { return v.Made }, together: "drink made"}
	itsTime    = given{name: "Time", brewing: true, of: func(v *caffeine.Value) string { return lasting(v.Time) }, together: "for"}
	itsHeat    = given{name: "Temperature", brewing: true, of: heatOf, together: "at"}
	itsSamples = given{name: "Samples", of: samplesOf}
	itsMethod  = given{name: "Analysis", of: func(v *caffeine.Value) string { return v.Analysis }}

	allGiven = []given{itsCoffee, itsSpecies, itsRoast, itsGrind, itsWay, itsDose, itsWater, itsDrink, itsTime, itsHeat, itsSamples, itsMethod}
)

// unbrewed is what stands for a way of brewing where a study measured beans or a table lists food.
var unbrewed = []string{"roasted bean", "green bean", "food table"}

// wayOf is the way of brewing as a study names it.
func wayOf(v *caffeine.Value) string {
	if slices.Contains(unbrewed, v.Method) {
		return ""
	}
	return strings.NewReplacer("cafetiere", "cafetière", " (steeped)", ", steeped", " (hot)", ", hot").Replace(v.Method)
}

// coffeeOf is the coffee that was measured.
func coffeeOf(v *caffeine.Value) string {
	if of, ok := strings.CutPrefix(v.Sample, "Total ("); ok {
		return strings.TrimSuffix(of, ")")
	}
	return v.Sample
}

// number is what stands before the first space of some words, where that is a figure.
var number = regexp.MustCompile(`^[0-9.]+`)

// doseOf is the mass of the dry coffee with its unit.
func doseOf(v *caffeine.Value) string {
	return number.ReplaceAllString(v.Dose, "$0 g")
}

// heats are the temperatures that a study gives with words of their own.
var heats = map[string]string{
	"room": "room temperature", "boiling": "boiling", "4 (poured at 23 to 25)": "4 °C, poured at 23 to 25 °C",
	"19.3 water, steeped at 10": "10 °C, with water of 19.3 °C", "100 (212 °F)": "100 °C",
}

// heatOf is the temperature with its unit.
func heatOf(v *caffeine.Value) string {
	if v.Heat == "" {
		return ""
	}
	return cmp.Or(heats[v.Heat], v.Heat+" °C")
}

// anHour is in minutes. From long on a time is told in hours.
const anHour, long = 60, 90

// lasting is a time as it reads best: "400 min" is 6 h 40 min.
func lasting(t string) string {
	n, whole := minutes(t)
	if !whole || !strings.HasSuffix(t, " min") || n < long {
		return strings.ReplaceAll(strings.TrimSuffix(t, ")"), " (", ", ")
	}
	if n%anHour == 0 {
		return fmt.Sprintf("%d h", n/anHour)
	}
	return fmt.Sprintf("%d h %d min", n/anHour, n%anHour)
}

// minutes are how many a time lasts; false for one that is no whole number of minutes or hours.
func minutes(t string) (int, bool) {
	n, unit, _ := strings.Cut(t, " ")
	of, err := strconv.Atoi(n)
	if unit == "h" {
		of *= anHour
	}
	return of, err == nil
}

// samplesOf is how many times it was measured with what was counted.
func samplesOf(v *caffeine.Value) string {
	const one = "1"
	switch is := v.CountIs; {
	case v.Count == "":
		return ""
	case strings.HasPrefix(is, "as "):
		return v.Count + ", " + is
	case number.MatchString(is):
		return v.Count + ": " + is
	case v.Count == one:
		return one + " " + strings.Replace(is, "points", "point", 1)
	}
	return v.Count + " " + v.CountIs
}

// shared is what a part of some values is for all of them; false where they differ.
func (g given) shared(of []*caffeine.Value) (string, bool) {
	first := g.of(of[0])
	return first, !slices.ContainsFunc(of, func(v *caffeine.Value) bool { return g.of(v) != first })
}
