package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// plantShots are the pages of the plant, each of what its approved drawing shows.
func plantShots(add adds, p *paint.Painter, d *application.Desk) {
	const lastLookedAt = -1
	d.Show(application.Plant)
	add("plant", p.Plant(d.Head(), d.ThePlantPage()))
	d.SeeSpecies("canephora")
	add("species", p.PlantOne(d.Head(), d.TheSpecies(), ""))
	d.SeePlant(application.OtherNames)
	add("species-names", p.PlantNames(d.Head(), d.TheOtherNames()))
	d.SeePlant(application.AllSpecies)
	add("species-list", p.PlantSpecies(d.Head(), d.AllTheSpecies(), lastLookedAt))
	d.SeePlant(application.AllVarieties)
	add("varieties", p.PlantThings(d.Head(), d.TheListOfThePlant()))
	d.SeePlant(application.AllPests)
	add("pests", p.PlantThings(d.Head(), d.TheListOfThePlant()))
	d.SeePlant(application.TheCherry)
	add("cherry", p.PlantCherry(d.Head(), d.TheCherryPage(), ""))
	d.SeeSubject("bourbon")
	add("variety", p.PlantTold(d.Head(), d.OneOfThePlantPage(), ""))
	d.SeeSubject("rust")
	add("pest", p.PlantTold(d.Head(), d.OneOfThePlantPage(), ""))
}
