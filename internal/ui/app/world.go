package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// worldPainter draws the pages of the countries that grow coffee.
type worldPainter interface {
	MapRoom(v application.WorldView) application.MapRoom
	World(h worded.Head, of application.WorldPage) atlas.Drawn
	Countries(h worded.Head, of application.CountriesPage, page int) atlas.Drawn
	Country(h worded.Head, of application.CountryPage, page int, article bool, says string) atlas.Drawn
	Figures(h worded.Head, of application.FiguresPage, article bool, says string) atlas.Drawn
	Fit(h worded.Head, of application.FitPage) atlas.Drawn
}

func (a *pages) world(p Painter, says string) atlas.Drawn {
	h, article := a.desk.Head(), a.desk.Article() != ""
	switch a.desk.Page().World.View {
	case application.AllCountries:
		return p.Countries(h, a.desk.TheCountries(), a.view.page)
	case application.OneCountry:
		return p.Country(h, a.desk.TheCountry(p.MapRoom(a.desk.Page().World.View)), a.view.page, article, says)
	case application.CountryFigures:
		return p.Figures(h, a.desk.TheFigures(), article, says)
	case application.CountryFit:
		return p.Fit(h, a.desk.TheFit())
	}
	return p.World(h, a.desk.TheWorld(p.MapRoom(a.desk.Page().World.View)))
}

// worldTap answers a tap on one of them. A list opens at its first page.
func (a *pages) worldTap(p Painter, s atlas.Spot, at image.Point) {
	room, d := p.MapRoom(a.desk.Page().World.View), a.desk
	page := a.view.page
	a.Leave()
	switch at = at.Sub(s.Box.Min); s.Act {
	case paint.StepYear:
		d.StepYear(s.At)
	case paint.ZoomMap:
		d.ZoomMap(s.At, room)
		a.view.page = page
	case paint.OpenOnMap:
		if d.Page().World.View == application.OneCountry {
			d.TapCountry(at, d.TheCountry(room))
			return
		}
		d.OpenAt(at, d.TheWorld(room).Map)
	case paint.OpenOnAbove:
		d.OpenAt(at, *d.TheWorld(room).Above)
	case paint.SeeCountries:
		d.SeeCountries()
	case paint.SortCountries:
		d.SortCountries(application.CountrySort(s.At))
	case paint.SeeCountry:
		d.SeeCountry(d.TheCountries().Rows[s.At].ID)
	case paint.SeeLargest:
		d.SeeCountry(d.TheWorld(room).Largest[s.At].ID)
	case paint.SeePlace:
		d.SeePlace(d.TheCountry(room).Places[s.At].ID)
		a.view.page = page
	case paint.SeeStory:
		d.SeeRef(d.TheCountry(room).Ways[s.At].Ref)
	case paint.SeeFigures:
		d.SeeFigures()
	case paint.SeeAllFigures:
		d.SeeAllFigures()
	case paint.SeeMap:
		d.SeeMap()
	}
}

// Drag moves a map with the finger; on every other page the drag is a tap.
func (a *pages) Drag(l surface.Layout, d surface.Drag) (moved bool) {
	p, at := a.painters.For(l), a.desk.Page()
	g := p.Geometry()
	on := g.World.Harvests.Map
	switch {
	case at.Subject != application.World:
		return false
	case at.World.View == application.OneCountry && a.desk.Growers.One(at.World.Country).Outline:
		on = g.World.Country.Map
	case at.World.View != application.HarvestMap:
		return false
	}
	if !d.From.In(on) {
		return false
	}
	a.desk.DragMap(d.By(), p.MapRoom(at.World.View))
	return true
}
