package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/caffeine"
)

// naming is how the values of one chart are told apart: by what a group of them shares and by what each
// is within it. No group where one part alone tells them apart.
type naming struct{ group, own []given }

// The parts that tell values apart, those of the coffee before those of the brewing.
var (
	ofTheCoffee = []given{
		{of: func(v *caffeine.Value) string { return shortCoffee(coffeeOf(v)) }},
		{of: func(v *caffeine.Value) string { return degree(v.Roast, "roast") }},
		{of: func(v *caffeine.Value) string { return degree(v.Grind, "grind") }},
	}
	ofTheBrewing = []given{{of: func(v *caffeine.Value) string { return howBrewed(v).short }}, itsTime, {name: itsHeat.name, of: func(v *caffeine.Value) string { return firstOf(heatOf(v), ", ") }}}
)

// The words for a roast or a grind that say what they are with the word after them.
var degreeWords = []string{"light", "medium light", "medium", "medium dark", "dark", "darker", "hard", "coarse"}

// degree is a roast or a grind as it stands alone: "medium roast". Green beans have none.
func degree(of, what string) string {
	const green = "green"
	switch {
	case of == green:
		return green + " beans"
	case slices.Contains(degreeWords, of):
		return of + " " + what
	}
	return firstOf(of, " (")
}

// firstOf is what stands before a sign in some words, all of them where it is not there.
func firstOf(words, sign string) string {
	first, _, _ := strings.Cut(words, sign)
	return first
}

// shortCoffee is a food as a table names it with no more than tells it from the others.
func shortCoffee(of string) string {
	for _, all := range []string{"Beverages, coffee, ", "Coffee, "} {
		if short, ok := strings.CutPrefix(of, all); ok {
			return text.Capital(short)
		}
	}
	return of
}

// inParts is some parts of a value in words.
func inParts(v *caffeine.Value, parts []given) string {
	var words []string
	for _, g := range parts {
		words = append(words, g.of(v))
	}
	return strings.Join(words, ", ")
}

// apart is how many of some values some parts tell apart.
func apart(of []*caffeine.Value, parts []given) int {
	seen := map[string]bool{}
	for _, v := range of {
		seen[inParts(v, parts)] = true
	}
	return len(seen)
}

// namingOf takes each part that tells more of the values apart than those before it. One that a value has
// not cannot name it.
func namingOf(of []*caffeine.Value) (by naming) {
	var all []given
	for i, g := range append(slices.Clone(ofTheCoffee), ofTheBrewing...) {
		missing := slices.ContainsFunc(of, func(v *caffeine.Value) bool { return g.of(v) == "" })
		if missing || apart(of, append(slices.Clone(all), g)) == apart(of, all) {
			continue
		}
		all = append(all, g)
		if i < len(ofTheCoffee) {
			by.group = append(by.group, g)
		} else {
			by.own = append(by.own, g)
		}
	}
	if last := len(by.group) - 1; len(by.own) == 0 && last >= 0 {
		by.group, by.own = by.group[:last], by.group[last:]
	}
	return by
}

// ownNames are what the values of some studies are called by where no such part tells them apart: the marks
// of the paper and the settings of an espresso.
func (d *Desk) ownNames(v *caffeine.Value) (group, name string, own bool) {
	switch v.Study {
	case theCapsules:
		_, mark, _ := strings.Cut(v.Where, ", ")
		return mark[:1], mark, true
	case theEspresso:
		s := d.settings()[experimentOf(v)-1]
		return "", fmt.Sprintf("%g mL/s, grinder at %g, %g °C", s.flow, s.grind, s.heat), true
	}
	return "", "", false
}

// experimentOf is the number of the experiment of an espresso, by which the paper lists its settings.
func experimentOf(v *caffeine.Value) (n int) {
	_, of, _ := strings.Cut(v.Where, "experiment ")
	n, _ = leading(of)
	return n
}

// leading is the whole number that some words begin with.
func leading(of string) (n int, ok bool) {
	for _, r := range of {
		if r < '0' || r > '9' {
			break
		}
		n, ok = n*10+int(r-'0'), true
	}
	return n, ok
}
