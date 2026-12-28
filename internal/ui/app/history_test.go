package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

func (p drawn) History(h worded.Head, of application.HistoryPage, page int) atlas.Drawn {
	return p.Said(p.Painter.History(h, of, page), "history: %d listed, page %d, at %d, %s%s", len(of.Rows), page, of.Rows[of.Chosen].Year, of.Place, of.Sort)
}

func (p drawn) HistoryChoices(h worded.Head, of application.HistoryChoices) atlas.Drawn {
	return p.Said(p.Painter.HistoryChoices(h, of), "history: %s", of.Title)
}

func (p drawn) Legends(h worded.Head, of application.LegendsPage) atlas.Drawn {
	return p.Said(p.Painter.Legends(h, of), "history: %d legends", len(of.Of))
}

func (p drawn) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	return p.Said(p.Painter.People(h, of, page), "history: people, page %d, at %s", page, of.Of[of.Chosen].ID)
}

func (p drawn) Customs(h worded.Head, of application.CustomsPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Customs(h, of, page), "history: customs, at %s", of.Of[of.Chosen].ID)
}

func (p drawn) Moment(h worded.Head, of application.HistoryOne, says string) atlas.Drawn {
	return p.Said(p.Painter.Moment(h, of, says), "history: moment %s", of.ID)
}

func (p drawn) Person(h worded.Head, of application.HistoryOne, says string) atlas.Drawn {
	return p.Said(p.Painter.Person(h, of, says), "history: person %s", of.ID)
}

func (p drawn) Custom(h worded.Head, of application.HistoryOne, says string) atlas.Drawn {
	return p.Said(p.Painter.Custom(h, of, says), "history: custom %s", of.ID)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestHistoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.History)
	r.Sees("history: 185 listed")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("history: 185 listed")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-066: a line or a choice lists its moments alone; the line that is chosen lists them all again.
func TestTheMomentsAreChosen(t *testing.T) {
	t.Parallel()
	const africa, asia = 0, 2
	r := opened(t, application.History)
	r.Sees("history: 185 listed")
	r.Does(paint.ChooseLine, africa)
	r.Sees("history: 33 listed", "Africa")
	r.Does(paint.ChooseLine, africa)
	r.Sees("history: 185 listed")
	r.Does(paint.OpenHistory, int(application.ChooseAPlace))
	r.Sees("history: Moments by place")
	r.Does(paint.ChooseListed, asia+1)
	r.Sees("history: 24 listed", "Asia")
	r.Does(paint.OpenHistory, int(application.ChooseASort))
	r.Sees("history: Moments by sort")
	r.Does(paint.ChooseListed, 0)
	r.Sees("history: 185 listed")
}

// FR-066: a list of other moments opens where the reader had turned to, not at its start.
func TestTheListStaysWhereItWasTurnedTo(t *testing.T) {
	t.Parallel()
	const europe, last = 3, 20
	r := opened(t, application.History)
	r.Sees("page 0, at 14")
	r.Does(atlas.Turn, last)
	r.Sees("page 20, at 14")
	r.Does(paint.ChooseLine, europe)
	r.Sees("page -1, at 20", "Europe")
}

// FR-067, FR-069, FR-070: each list opens a page about one thing, whose buttons lead on and whose
// second control leads back to the list.
func TestThePagesOfHistory(t *testing.T) {
	t.Parallel()
	r := opened(t, application.History)
	r.Sees("history: 185 listed")
	r.Does(paint.OpenHistory, int(application.TheLegends))
	r.Sees("history: 5 legends")
	r.Does(paint.OpenHistory, int(application.AllPeople))
	r.Sees("history: people, page -1")
	r.Does(paint.OpenPerson, 0)
	r.Sees("history: person kaldi")
	r.Does(paint.FollowHistory, 0)
	r.Sees("country Ethiopia")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.History))
	r.Sees("history: 185 listed")
	r.Does(paint.OpenHistory, int(application.AllCustoms))
	r.Sees("history: customs, at arabia")
	r.Does(paint.OpenCustom, 0)
	r.Sees("history: custom arabia")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("history: customs, at arabia")
	r.Does(paint.OpenHistory, int(application.ThroughTime))
	r.Sees("history: 185 listed")
	r.Does(paint.OpenMoment, 1)
	r.Sees("history: moment ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("history: 185 listed")
}
