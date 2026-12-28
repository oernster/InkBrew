package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// decafShots are the pages of how caffeine is taken out.
func decafShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeCaffeine(application.TakingItOut)
	add("decaf", p.Decaf(d.Head(), d.TheDecaf()))
	d.SeeSubject("decaf-water")
	add("decaf-way", p.DecafTold(d.Head(), d.OneWayOutPage(), ""))
}
