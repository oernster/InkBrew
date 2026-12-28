package laboratory

import "math"

// Dial is a quantity the reader sets, in whole steps of its smallest: the least and the most it may be,
// what it is at the first start and how many of the steps make one of its unit. Taps say how far one tap
// goes, finer for the small: each up to which setting, then how far.
type Dial struct {
	Least, First, Most int
	Per                float64
	Taps               [][2]int
}

// To is the nearest setting to v that the dial has: past a limit it is the limit (FR-072).
func (d Dial) To(v int) int { return min(max(v, d.Least), d.Most) }

// Has says that v is within the limits.
func (d Dial) Has(v int) bool { return d.To(v) == v }

// In is a setting in its unit; Of the setting nearest to so much of the unit, whatever the limits.
func (d Dial) In(v int) float64 { return float64(v) / d.Per }
func (d Dial) Of(v float64) int { return int(math.Round(v * d.Per)) }

// The dials (FR-072). The name of each has the step it counts in; solids are in hundredths of a
// hundredth and caffeine in hundredths of a milligram in 100 mL, which every value of a study fits.
var (
	CoffeeTenths     = Dial{10, 200, 1000, 10, [][2]int{{200, 5}, {1000, 10}}}
	WaterTenths      = Dial{100, 3000, 20000, 10, [][2]int{{1000, 50}, {5000, 100}, {20000, 500}}}
	DrinkTenths      = Dial{50, 360, 20000, 10, [][2]int{{500, 10}, {5000, 100}, {20000, 500}}}
	SolidsHundredths = Dial{0, 900, 2000, 100, [][2]int{{200, 5}, {2000, 50}}}
	StrongHundredths = Dial{0, 15000, 40000, 100, [][2]int{{10000, 500}, {40000, 1000}}}
	CupMillilitres   = Dial{10, 40, 500, 1, [][2]int{{100, 5}, {500, 10}}}
	// MadeUpMillilitres never goes below the volume it is made up from (FR-078).
	MadeUpMillilitres = Dial{10, 160, 1000, 1, [][2]int{{100, 5}, {1000, 20}}}
)

// What the amount experiment has first in its second cup.
const (
	weakFirst = 4000 // hundredths of a milligram in 100 mL
	longFirst = 250  // millilitres
)

// The settings of the experiments, each in the steps of its dial.
type (
	// RatioSet is of one ratio that is held where HeldCoffee is not 0: that of the two masses it was
	// held at.
	RatioSet      struct{ Coffee, Water, HeldCoffee, HeldWater int }
	ExtractionSet struct{ Coffee, Drink, Solids int }
	Cup           struct{ Strong, Volume int }
	AmountSet     struct{ First, Second Cup }
	DilutionSet   struct{ Strong, Volume, MadeUp int }
)

// The settings of the first start, which Reset gives back (FR-071).
var (
	FirstRatio      = RatioSet{Coffee: CoffeeTenths.First, Water: WaterTenths.First}
	FirstExtraction = ExtractionSet{Coffee: 180, Drink: DrinkTenths.First, Solids: SolidsHundredths.First}
	FirstAmount     = AmountSet{First: Cup{StrongHundredths.First, CupMillilitres.First}, Second: Cup{weakFirst, longFirst}}
	FirstDilution   = DilutionSet{Strong: StrongHundredths.First, Volume: CupMillilitres.First, MadeUp: MadeUpMillilitres.First}
)

// Held says that the ratio is.
func (s RatioSet) Held() bool { return s.HeldCoffee > 0 }

// Hold is s with its ratio held from now on; Free with each mass set by itself.
func (s RatioSet) Hold() RatioSet {
	if !s.Held() {
		s.HeldCoffee, s.HeldWater = s.Coffee, s.Water
	}
	return s
}

func (s RatioSet) Free() RatioSet {
	s.HeldCoffee, s.HeldWater = 0, 0
	return s
}

// Ratio is that of the two masses, else the one that is held.
func (s RatioSet) Ratio() float64 {
	if s.Held() {
		return Ratio(CoffeeTenths.In(s.HeldCoffee), WaterTenths.In(s.HeldWater))
	}
	return Ratio(CoffeeTenths.In(s.Coffee), WaterTenths.In(s.Water))
}

// WithCoffee and WithWater are s with another mass; where the ratio is held the other goes with it. At
// the limit of either both stop.
func (s RatioSet) WithCoffee(v int) RatioSet {
	s.Coffee = CoffeeTenths.To(v)
	if s.Held() {
		s.Coffee, s.Water = together(s.Coffee, s.HeldCoffee, s.HeldWater, CoffeeTenths, WaterTenths)
	}
	return s
}

func (s RatioSet) WithWater(v int) RatioSet {
	s.Water = WaterTenths.To(v)
	if s.Held() {
		s.Water, s.Coffee = together(s.Water, s.HeldWater, s.HeldCoffee, WaterTenths, CoffeeTenths)
	}
	return s
}

// together is a setting of one dial with that of another that keeps to it as with does to by. Where the
// other would pass its limit it stands there and the first goes back to it.
func together(v, by, with int, one, other Dial) (int, int) {
	scaled := func(v, by, with int) int { return int(math.Round(float64(v) * float64(with) / float64(by))) }
	next := scaled(v, by, with)
	if other.Has(next) {
		return v, next
	}
	next = other.To(next)
	return one.To(scaled(next, with, by)), next
}

// Result is how much of the coffee is in the drink, in hundredths; Too that it is more than there was
// (FR-075).
func (s ExtractionSet) Result() float64 {
	return Extraction(CoffeeTenths.In(s.Coffee), DrinkTenths.In(s.Drink), SolidsHundredths.In(s.Solids))
}

func (s ExtractionSet) Too() bool { return s.Result() > hundred }

// Milligrams is the caffeine in a cup.
func (c Cup) Milligrams() float64 {
	return Amount(StrongHundredths.In(c.Strong), CupMillilitres.In(c.Volume))
}

// Cup is what is diluted; Result the concentration there is then.
func (s DilutionSet) Cup() Cup { return Cup{s.Strong, s.Volume} }

func (s DilutionSet) Result() float64 {
	return Diluted(StrongHundredths.In(s.Strong), CupMillilitres.In(s.Volume), MadeUpMillilitres.In(s.MadeUp))
}

// WithVolume is s with another volume to begin with, which the last one goes up with where it would be
// less; WithMadeUp with another last one, which stops at the first (FR-078).
func (s DilutionSet) WithVolume(v int) DilutionSet {
	s.Volume = CupMillilitres.To(v)
	s.MadeUp = max(s.MadeUp, s.Volume)
	return s
}

func (s DilutionSet) WithMadeUp(v int) DilutionSet {
	s.MadeUp = max(MadeUpMillilitres.To(v), s.Volume)
	return s
}

// Holds says that every setting is within its limits. A set with nothing in it does not hold.
func (s RatioSet) Holds() bool {
	return CoffeeTenths.Has(s.Coffee) && WaterTenths.Has(s.Water) &&
		(s.HeldCoffee == 0 && s.HeldWater == 0 || CoffeeTenths.Has(s.HeldCoffee) && WaterTenths.Has(s.HeldWater))
}

func (s ExtractionSet) Holds() bool {
	return CoffeeTenths.Has(s.Coffee) && DrinkTenths.Has(s.Drink) && SolidsHundredths.Has(s.Solids)
}

func (c Cup) Holds() bool { return StrongHundredths.Has(c.Strong) && CupMillilitres.Has(c.Volume) }

func (s AmountSet) Holds() bool { return s.First.Holds() && s.Second.Holds() }

func (s DilutionSet) Holds() bool {
	return s.Cup().Holds() && MadeUpMillilitres.Has(s.MadeUp) && s.MadeUp >= s.Volume
}
