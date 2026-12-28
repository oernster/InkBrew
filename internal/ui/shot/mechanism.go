package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// mechanismShots are the pages of the grinders and the brewers cut open: one that holds pressure and one
// that does not, each at its second stage.
func mechanismShots(add adds, p *paint.Painter, d *application.Desk) {
	for _, of := range []struct{ id, name string }{{"moka", "mechanism"}, {"cafetiere", "mechanism-press"}} {
		d.SeeMechanism(of.id)
		d.Move(1)
		add(of.name, p.Mechanism(d.Head(), d.TheMechanism(), ""))
	}
}
