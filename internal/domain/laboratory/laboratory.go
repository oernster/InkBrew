// Package laboratory is what the experiments work out: the ratio of a brew, how much of the coffee is in
// the drink, how much caffeine a cup holds and what water added to it does.
package laboratory

import "math"

const hundred = 100

// Ratio is how many parts of water there are to one of coffee, by mass (FR-073).
func Ratio(coffee, water float64) float64 { return water / coffee }

// Extraction is the share of the dry coffee that is in the drink, in hundredths: a drink of some mass
// whose solids are given in hundredths (FR-074).
func Extraction(dry, drink, solids float64) float64 { return drink * solids / dry }

// Dissolved is the mass of the solids in such a drink.
func Dissolved(drink, solids float64) float64 { return drink * solids / hundred }

// Amount is the caffeine in some millilitres of a drink with so many milligrams in 100 mL (FR-076).
func Amount(concentration, millilitres float64) float64 {
	return concentration * millilitres / hundred
}

// Diluted is the concentration of a drink that is made up from one volume to another (FR-077).
func Diluted(concentration, from, to float64) float64 { return concentration * from / to }

// MarkMilligrams is the caffeine that one mark in a drawn cup stands for.
const MarkMilligrams = 5

// Marks is how many of them an amount has, to the nearest.
func Marks(milligrams float64) int { return int(math.Round(milligrams / MarkMilligrams)) }
