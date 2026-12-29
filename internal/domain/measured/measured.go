// Package measured is what was measured of the bean and of its grounds: the degrees of roast, four roasts
// by the minute, three grinds by the size of their grains and five drawn through a cone.
package measured

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// The study the grinds were measured in; the file it gives its sizes in.
var (
	GrindStudy = cited.Source{Name: "Lee and Chang, npj Science of Food, 2026", Address: "https://pmc.ncbi.nlm.nih.gov/articles/PMC13812066/", Licence: "CC BY 4.0"}
	GrindFile  = cited.Source{Name: "FilterCoffee, commit 1062daa", Address: "https://github.com/Byoung-Yong/FilterCoffee", Licence: "MIT licence"}
)

// Degree is a degree of roast: the heat at which the beans in its photograph were taken out.
type Degree struct {
	ID, Name   string
	Fahrenheit int
	Photograph string
}

// The point water freezes at on the scale of Fahrenheit and how the two scales go together.
const (
	freezing = 32
	wide     = 9.0
	narrow   = 5.0
)

// Celsius is that heat, to the nearest whole degree.
func (d Degree) Celsius() int {
	const half = 0.5
	return int(float64(d.Fahrenheit-freezing)*narrow/wide + half)
}

// Point is a moment of a roast.
type Point struct {
	Moment  string
	Seconds int
	Celsius float64
}

// Roast is one that was measured from start to end.
type Roast struct {
	ID, Name string
	Points   []Point
}

// Grind is a grind by its grains: which share of its volume, in hundredths, is of each size in
// micrometres. Its source rounds the sizes, so two may be alike.
type Grind struct {
	ID, Name      string
	Sizes, Shares []float64
}

// Drawn is what one grind gave through a cone, as printed: how long it drained in seconds, the mass of
// the drink in grams, its solids and how much of the coffee is in it in hundredths.
type Drawn struct {
	ID, Name                           string
	Drained, Drink, Solids, Extraction string
}

// List is all of it.
type List struct {
	Degrees *keyed.List[Degree]
	Roasts  *keyed.List[Roast]
	Grinds  *keyed.List[Grind]
	Cone    *keyed.List[Drawn]
}

// New is a list of what was measured.
func New(degrees []Degree, roasts []Roast, grinds []Grind, cone []Drawn) *List {
	return &List{
		Degrees: keyed.New(degrees, func(d *Degree) string { return d.ID }), Roasts: keyed.New(roasts, func(r *Roast) string { return r.ID }),
		Grinds: keyed.New(grinds, func(g *Grind) string { return g.ID }), Cone: keyed.New(cone, func(c *Drawn) string { return c.ID }),
	}
}
