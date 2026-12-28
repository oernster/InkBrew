// Package app is the app's own pages as the shared run loop shows them: which
// frame is drawn for what the desk is on and what a tap on one of them does.
package app

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "InkBrew hit a problem"

// Painter draws the app's frames in one layout.
type Painter interface {
	loop.Painter
	Geometry() layout.Geometry

	Front(of application.FrontPage) atlas.Drawn
	worldPainter
	plantPainter
	beanPainter
	grindingPainter
	mechanismPainter
	brewingPainter
	drinksPainter
	caffeinePainter
	decafPainter
	sciencePainter
	laboratoryPainter
	historyPainter
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	loop.Tablet
	Desk     *application.Desk
	Painters loop.Painters[Painter]
}

// view is what is showing with all it needs to be drawn again as it was left: the page of a list
// with what each subject keeps of its own, beside its pages.
type view struct {
	page int
}

// pages are the app's own.
type pages struct {
	desk     *application.Desk
	painters loop.Painters[Painter]
	view     view
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: InternalFault, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// Turn goes to a page of the list showing; Leave back to the desk's own page.
func (a *pages) Turn(page int) { a.view.page = page }
func (a *pages) Leave()        { a.view = view{} }

// Page is what is showing, drawn; says is what came of asking for its article.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	p := a.painters.For(l)
	switch a.desk.Page().Subject {
	case application.World:
		return a.world(p, says)
	case application.Plant:
		return a.plant(p, says)
	case application.Bean:
		return a.bean(p, says)
	case application.Grinding:
		if a.desk.OnAMechanism() {
			return a.mechanism(p, says)
		}
		return a.grinding(p, says)
	case application.Brewing:
		if a.desk.OnAMechanism() {
			return a.mechanism(p, says)
		}
		return a.brewing(p, says)
	case application.Hot, application.Cold:
		return a.drinks(p, says)
	case application.Caffeine:
		if a.desk.OnDecaffeination() {
			return a.decaf(p, says)
		}
		return a.caffeine(p, says)
	case application.Science:
		return a.science(p, says)
	case application.Laboratory:
		return a.laboratory(p, says)
	case application.History:
		return a.history(p, says)
	}
	return p.Front(a.desk.TheFront())
}

// Tap answers a tap on a page of a subject.
func (a *pages) Tap(l surface.Layout, s atlas.Spot, at image.Point) {
	p := a.painters.For(l)
	switch s.Act.Block() {
	case paint.WorldActs:
		a.worldTap(p, s, at)
	case paint.PlantActs:
		a.plantTap(p, s, at)
	case paint.BeanActs:
		a.beanTap(p, s, at)
	case paint.GrindingActs:
		a.grindingTap(p, s, at)
	case paint.MechanismActs:
		a.mechanismTap(p, s, at)
	case paint.BrewingActs:
		a.brewingTap(p, s, at)
	case paint.DrinksActs:
		a.drinksTap(p, s, at)
	case paint.CaffeineActs:
		a.caffeineTap(p, s, at)
	case paint.DecafActs:
		a.decafTap(p, s, at)
	case paint.ScienceActs:
		a.scienceTap(p, s, at)
	case paint.LaboratoryActs:
		a.laboratoryTap(p, s, at)
	case paint.HistoryActs:
		a.historyTap(p, s, at)
	case paint.SeeDay:
		a.desk.SeeRef(a.desk.TheFront().Day.ID)
	}
}
