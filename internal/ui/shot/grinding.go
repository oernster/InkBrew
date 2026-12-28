package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// grindingShots are the pages of the grinders.
func grindingShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Grinding)
	add("grinding", p.Grinding(d.Head(), d.TheGrinding()))
	d.SeeThing("burrgrinder")
	add("grinder", p.Grinder(d.Head(), d.TheGrinder(), ""))
	d.SeeGrinds()
	add("grinds", p.Grinds(d.Head(), d.TheGrinds()))
}
