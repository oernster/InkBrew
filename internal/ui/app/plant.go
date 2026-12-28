package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// plantPainter draws the pages of the plant.
type plantPainter interface {
	Plant(h worded.Head, of application.PlantPage) atlas.Drawn
	PlantSpecies(h worded.Head, of application.SpeciesList, page int) atlas.Drawn
	PlantOne(h worded.Head, of application.SpeciesPage, says string) atlas.Drawn
	PlantNames(h worded.Head, of application.OtherNamesPage) atlas.Drawn
	PlantThings(h worded.Head, of application.PlantList) atlas.Drawn
	PlantCherry(h worded.Head, of application.CherryPage, says string) atlas.Drawn
	PlantTold(h worded.Head, of application.PlantTold, says string) atlas.Drawn
}

func (a *pages) plant(p Painter, says string) atlas.Drawn {
	d, h := a.desk, a.desk.Head()
	switch d.Page().Plant.View {
	case application.AllSpecies:
		return p.PlantSpecies(h, d.AllTheSpecies(), a.view.page)
	case application.OneSpecies:
		return p.PlantOne(h, d.TheSpecies(), says)
	case application.OtherNames:
		return p.PlantNames(h, d.TheOtherNames())
	case application.AllVarieties, application.AllGrowing, application.AllPests:
		return p.PlantThings(h, d.TheListOfThePlant())
	case application.TheCherry:
		return p.PlantCherry(h, d.TheCherryPage(), says)
	case application.OneOfThePlant:
		return p.PlantTold(h, d.OneOfThePlantPage(), says)
	}
	return p.Plant(h, d.ThePlantPage())
}

// plantTap answers a tap on one of them. A list opens on the page of what was last looked at.
func (a *pages) plantTap(_ Painter, s atlas.Spot, _ image.Point) {
	d := a.desk
	a.Turn(0)
	switch s.Act {
	case paint.PlantOpen:
		a.Turn(loop.LastLookedAt)
		d.SeePlant(application.PlantView(s.At))
	case paint.PlantGenus:
		d.SeeRef(d.ThePlantPage().Genus.To)
	case paint.PlantOne:
		d.SeeRef(d.AllTheSpecies().Rows[s.At].To)
	case paint.PlantThing:
		of := d.TheListOfThePlant()
		d.SeeRef(append(of.Cards, of.Rows...)[s.At].To)
	case paint.PlantVariety:
		d.SeeRef(d.TheSpecies().Kin[s.At].To)
	case paint.PlantLayer:
		d.SeeLayer(s.At)
	case paint.PlantPart:
		d.SeeRef(d.TheCherryPage().Others[s.At].To)
	case paint.PlantProcess:
		d.SeeBean(application.TheBean)
	default:
		a.toldTap(d.OneOfThePlantPage(), s.Act-paint.PlantTold, s.At)
	}
}

// toldTap answers a tap on a way on from a page told in words.
func (a *pages) toldTap(of application.PlantTold, act atlas.Act, at int) {
	to := of.Species
	switch act {
	case paint.ToldKin:
		to = of.Kin[at]
	case paint.ToldStory:
		to = of.Story[at]
	case paint.ToldSee:
		to = of.See[at]
	}
	a.desk.SeeRef(to.To)
}
