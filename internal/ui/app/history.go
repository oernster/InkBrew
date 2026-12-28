package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// historyPainter draws the pages of the moments, the people and the customs.
type historyPainter interface {
	History(h worded.Head, of application.HistoryPage, page int) atlas.Drawn
	FirstListed(of application.HistoryPage, page int) int
	HistoryChoices(h worded.Head, of application.HistoryChoices) atlas.Drawn
	Legends(h worded.Head, of application.LegendsPage) atlas.Drawn
	People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn
	Customs(h worded.Head, of application.CustomsPage, page int) atlas.Drawn
	Moment(h worded.Head, of application.HistoryOne, says string) atlas.Drawn
	Person(h worded.Head, of application.HistoryOne, says string) atlas.Drawn
	Custom(h worded.Head, of application.HistoryOne, says string) atlas.Drawn
}

func (a *pages) history(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().History.View {
	case application.OneMoment:
		return p.Moment(h, a.desk.TheOneOfHistory(), says)
	case application.OnePerson:
		return p.Person(h, a.desk.TheOneOfHistory(), says)
	case application.OneCustom:
		return p.Custom(h, a.desk.TheOneOfHistory(), says)
	case application.TheLegends:
		return p.Legends(h, a.desk.AllLegends())
	case application.AllPeople:
		return p.People(h, a.desk.ThePeople(), a.view.page)
	case application.AllCustoms:
		return p.Customs(h, a.desk.TheCustoms(), a.view.page)
	case application.ChooseAPlace, application.ChooseASort:
		return p.HistoryChoices(h, a.desk.TheHistoryChoices())
	}
	return p.History(h, a.desk.TheHistory(), a.view.page)
}

// historyTap answers a tap on one of them. A list of other moments opens at the date of the page that was
// turned to, else at the moment last looked at.
func (a *pages) historyTap(p Painter, s atlas.Spot, _ image.Point) {
	at := a.desk.Page().History.View
	if (s.Act == paint.ChooseLine || s.Act == paint.OpenHistory && at == application.ThroughTime) && a.view.page != loop.LastLookedAt {
		a.desk.StayAt(p.FirstListed(a.desk.TheHistory(), a.view.page))
	}
	a.Turn(loop.LastLookedAt)
	switch s.Act {
	case paint.OpenHistory:
		a.desk.SeeHistory(application.HistoryView(s.At))
	case paint.ChooseLine:
		a.desk.ListPlace(s.At)
	case paint.ChooseListed:
		a.desk.ChooseHistory(s.At)
	case paint.OpenMoment:
		a.desk.SeeMomentAt(s.At)
	case paint.OpenPerson:
		a.desk.SeePersonAt(s.At)
	case paint.OpenCustom:
		a.desk.SeeCustomAt(s.At)
	case paint.FollowHistory:
		a.desk.FollowHistory(s.At)
	}
}
