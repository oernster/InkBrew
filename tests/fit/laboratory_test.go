package fit

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/testkit"
)

// tried are settings of a dial: its limits, its first and one with every digit it can have.
func tried(d laboratory.Dial) []int {
	const uneven = 7
	return []int{d.Least, d.Least + 1, d.First, (d.Least + d.Most) / 2 / uneven * uneven, d.Most - 1, d.Most}
}

// laboratoryFits draws an experiment with some settings.
func (r rig) laboratoryFits(v application.LaboratoryView, what string, change func(*application.LaboratoryAt)) {
	r.SeeExperiment(v)
	r.Set(change)
	r.Fits(what, r.p.Laboratory(r.Head(), r.TheLaboratory()))
}

// FR-072, NFR-LEGIBLE-001: the pages of the experiments hold their words at every limit of every setting.
func TestLaboratoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Laboratory)
		r.Fits("the laboratory", r.p.Laboratory(r.Head(), r.TheLaboratory()))
		for _, coffee := range tried(laboratory.CoffeeTenths) {
			for _, water := range tried(laboratory.WaterTenths) {
				for _, held := range []bool{false, true} {
					r.laboratoryFits(application.TheRatio, fmt.Sprint("the ratio ", coffee, water, held), func(at *application.LaboratoryAt) {
						at.Ratio = laboratory.RatioSet{Coffee: coffee, Water: water}
						if held {
							at.Ratio = at.Ratio.Hold()
						}
					})
				}
			}
		}
		for _, dry := range tried(laboratory.CoffeeTenths) {
			for _, drink := range tried(laboratory.DrinkTenths) {
				for _, solids := range tried(laboratory.SolidsHundredths) {
					r.laboratoryFits(application.TheExtraction, fmt.Sprint("the extraction ", dry, drink, solids), func(at *application.LaboratoryAt) {
						at.Extraction = laboratory.ExtractionSet{Coffee: dry, Drink: drink, Solids: solids}
					})
				}
			}
		}
	})
}

// FR-076, FR-077: two cups and a dilution hold their words at every limit, whichever study a value is of.
func TestCupsFit(t *testing.T) {
	over(t, func(r rig) {
		values := testkit.Sources().Caffeine.Values.All()
		dice := rand.New(rand.NewPCG(1, 2))
		for _, strong := range tried(laboratory.StrongHundredths) {
			for _, volume := range tried(laboratory.CupMillilitres) {
				r.laboratoryFits(application.TheAmount, fmt.Sprint("the amount ", strong, volume), func(at *application.LaboratoryAt) {
					at.Amount = laboratory.AmountSet{First: laboratory.Cup{Strong: strong, Volume: volume}, Second: laboratory.Cup{Strong: laboratory.StrongHundredths.Most - strong, Volume: volume}}
					at.Value, at.SecondValue = values[dice.IntN(len(values))].ID, values[dice.IntN(len(values))].ID
				})
				for _, last := range tried(laboratory.MadeUpMillilitres) {
					r.laboratoryFits(application.TheDilution, fmt.Sprint("the dilution ", strong, volume, last), func(at *application.LaboratoryAt) {
						at.Dilution = laboratory.DilutionSet{Strong: strong, Volume: volume}.WithMadeUp(last)
					})
				}
			}
		}
	})
}
