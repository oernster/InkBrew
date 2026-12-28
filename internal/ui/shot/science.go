package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// scienceShots are the pages of the principles and the beliefs.
func scienceShots(add adds, p *paint.Painter, d *application.Desk) {
	draw := func(name string, page int) {
		add(name, p.Science(d.Head(), d.TheScience(), page, d.Article() != "", ""))
	}
	d.Show(application.Science)
	for i, name := range []string{"science", "science-2", "science-3"} {
		draw(name, i)
	}
	for _, of := range []struct{ name, id string }{{"principle", "extraction"}, {"principle-photograph", "darcy"}, {"principle-table", "vapour-pressure"}, {"belief", "belief-dark"}, {"belief-words", "belief-cold-acid"}} {
		d.SeeSubject(of.id)
		draw(of.name, 0)
	}
}
