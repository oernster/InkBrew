package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// worldShots are the pages of the countries that grow coffee: those of the approved drawings.
func worldShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.World)
	add("world", p.World(d.Head(), d.TheWorld(p.MapRoom(application.HarvestMap))))
	d.SeeCountries()
	add("countries", p.Countries(d.Head(), d.TheCountries(), 0))
	d.SeeCountry("ID")
	add("country", p.Country(d.Head(), d.TheCountry(p.MapRoom(application.OneCountry)), 0, d.Article() != "", ""))
	d.SeeCountry("NI")
	d.SeeAllFigures()
	add("country-figures", p.Figures(d.Head(), d.TheFigures(), d.Article() != "", ""))
	d.SeeFit("CF")
	add("country-fit", p.Fit(d.Head(), d.TheFit()))
}
