package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// lastLookedAt is the page of a list that has what was last looked at.
const lastLookedAt = -1

// historyShots are the pages of the moments, the people and the customs, each of what its approved
// drawing shows.
func historyShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeMoment("slavery-abolished-in-brazil")
	d.SeeHistory(application.ThroughTime)
	add("history", p.History(d.Head(), d.TheHistory(), lastLookedAt))
	d.SeeHistory(application.ChooseASort)
	add("history-sorts", p.HistoryChoices(d.Head(), d.TheHistoryChoices()))
	d.SeeHistory(application.TheLegends)
	add("history-legends", p.Legends(d.Head(), d.AllLegends()))
	d.SeeMoment("the-legend-of-kaldi-and-his-goats")
	add("history-moment", p.Moment(d.Head(), d.TheOneOfHistory(), ""))
	d.SeeMoment("coffee-spreads-in-the-para-ba-valley-on-slave-labour")
	add("history-labour", p.Moment(d.Head(), d.TheOneOfHistory(), ""))
	d.SeePerson("moriondo")
	add("history-person", p.Person(d.Head(), d.TheOneOfHistory(), ""))
	d.SeeHistory(application.AllPeople)
	add("history-people", p.People(d.Head(), d.ThePeople(), lastLookedAt))
	d.SeeCustom("ethiopia")
	add("history-custom", p.Custom(d.Head(), d.TheOneOfHistory(), ""))
	d.SeeHistory(application.AllCustoms)
	add("history-customs", p.Customs(d.Head(), d.TheCustoms(), 0))
}
