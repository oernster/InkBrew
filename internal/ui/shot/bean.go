package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// beanShots are the pages of the bean: those of the approved drawings, then a step with no drawing.
func beanShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Bean)
	add("bean", p.Bean(d.Head(), d.TheBeanPage()))
	d.SeeSubject("washed")
	add("step", p.Step(d.Head(), d.TheStep(), ""))
	d.SeeSubject("civet")
	add("step-civet", p.Step(d.Head(), d.TheStep(), ""))
	d.SeeDegree("full-city")
	add("roast", p.Degree(d.Head(), d.TheDegree(), ""))
	d.SeeBean(application.MeasuredRoasts)
	add("roasts", p.Roasts(d.Head(), d.TheRoasts()))
}
