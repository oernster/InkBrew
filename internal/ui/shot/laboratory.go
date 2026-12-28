package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/internal/ui/paint"
)

// laboratoryShots are the pages of the experiments with the settings of the approved drawings.
func laboratoryShots(add adds, p *paint.Painter, d *application.Desk) {
	draw := func(name string) { add(name, p.Laboratory(d.Head(), d.TheLaboratory())) }
	d.Show(application.Laboratory)
	draw("laboratory")
	d.SeeExperiment(application.TheRatio)
	draw("ratio")
	d.SeeExperiment(application.TheExtraction)
	draw("yield")
	d.Set(func(at *application.LaboratoryAt) { at.Extraction = tooMuch })
	draw("yield-too-much")
	d.SeeExperiment(application.TheAmount)
	draw("amount")
	d.SeeExperiment(application.TheDilution)
	draw("dilution")
}

// tooMuch is a drink with more in it than there was coffee: 10 g of it with 200 g of drink, 6% solids.
var tooMuch = laboratory.ExtractionSet{Coffee: 100, Drink: 2000, Solids: 600}
