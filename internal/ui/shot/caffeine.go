package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// caffeineShots are the pages of caffeine and what was measured of it.
func caffeineShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Caffeine)
	add("caffeine", p.Caffeine(d.Head(), d.TheCaffeinePage(), ""))
	d.SeeOfCaffeine()
	add("caffeine-told", p.CaffeineTold(d.Head(), d.TheToldOfCaffeine(), d.Article() != "", ""))
	d.SeeStudies(false)
	add("studies", p.Studies(d.Head(), d.TheStudies(), 0))
	d.SeeStudy("fuller2017")
	add("study", p.Study(d.Head(), d.TheStudy()))
	d.SeeStudy("capsules2018")
	add("study-many", p.Study(d.Head(), d.TheStudy()))
	d.SeeValue("fuller2017-009")
	add("value", p.Value(d.Head(), d.TheValue()))
	d.SeeCaffeine(application.ThroughEspresso)
	add("espresso", p.Espresso(d.Head(), d.TheEspresso()))
	d.SeeCaffeine(application.WhatIsMissing)
	add("gaps", p.Gaps(d.Head(), d.TheGaps()))
}
