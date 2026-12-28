package fit

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// historyParts is how many the pages of one thing are cut into, to be laid side by side.
const historyParts = 4

// FR-066: the lines of time over every page of the list hold their words, whatever is chosen; no line
// that is chosen changes how many moments stand on another.
func TestTheHistoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.History)
		for _, l := range r.TheHistory().Lines {
			r.Letters("a line of time", l.Name)
		}
		r.EachPage("history", func(page int) atlas.Drawn { return r.p.History(r.Head(), r.TheHistory(), page) })
		for _, v := range []application.HistoryView{application.ChooseAPlace, application.ChooseASort} {
			r.SeeHistory(v)
			choices := r.TheHistoryChoices()
			for i, o := range choices.Of {
				r.SeeHistory(v)
				r.Fits(choices.Title, r.p.HistoryChoices(r.Head(), r.TheHistoryChoices()))
				r.ChooseHistory(i)
				if got := len(r.TheHistory().Rows); got != o.Count {
					t.Errorf("%s lists %d moments, not %d", o.Name, got, o.Count)
				}
				r.EachPage(o.Name, func(page int) atlas.Drawn { return r.p.History(r.Head(), r.TheHistory(), page) })
			}
		}
	})
}

// FR-066, FR-069, FR-070: the lists of the legends, the people and the customs hold their words.
func TestTheListsOfHistoryFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeHistory(application.TheLegends)
		for _, l := range r.AllLegends().Of {
			r.Letters(l.Name, l.Name+l.Told+l.Settled)
		}
		r.Fits("the legends", r.p.Legends(r.Head(), r.AllLegends()))
		r.SeeHistory(application.AllPeople)
		for _, p := range r.ThePeople().Of {
			r.Letters(p.Name, p.Name+p.Life+p.Role)
		}
		r.EachPage("the people", func(page int) atlas.Drawn { return r.p.People(r.Head(), r.ThePeople(), page) })
		r.SeeHistory(application.AllCustoms)
		for _, c := range r.TheCustoms().Of {
			r.Letters(c.Name, c.Name+c.Native+c.Where)
		}
		r.EachPage("the customs", func(page int) atlas.Drawn { return r.p.Customs(r.Head(), r.TheCustoms(), page) })
	})
}

// FR-067 to FR-070, FR-012: the page of every moment, legend, person and custom holds its words with
// whatever comes of asking for its article.
func TestEveryPageOfHistoryFits(t *testing.T) {
	parted(t, historyParts, func(r rig, part int) {
		n := 0
		each := func(id string, see func(string), draw func(application.HistoryOne, string) atlas.Drawn) {
			if n++; n%historyParts != part {
				return
			}
			see(id)
			of := r.TheOneOfHistory()
			words := []string{of.Title, of.Date, of.Under, of.List.Title}
			for _, p := range of.Parts {
				words = append(append(words, p.Title, p.From), p.Words...)
				for _, f := range p.Facts {
					words = append(words, f.Label, f.Value)
				}
			}
			r.Letters(id, strings.Join(words, ""))
			says := []string{""}
			if of.Article {
				says = atlaskit.Coming
			}
			r.Fits(id, draw(of, says[n%len(says)]))
		}
		for _, m := range r.Moments.All() {
			each(m.ID, r.SeeMoment, func(of application.HistoryOne, says string) atlas.Drawn { return r.p.Moment(r.Head(), of, says) })
		}
		for _, p := range r.People.All() {
			each(p.ID, r.SeePerson, func(of application.HistoryOne, says string) atlas.Drawn { return r.p.Person(r.Head(), of, says) })
		}
		for _, c := range r.Customs.All() {
			each(c.ID, r.SeeCustom, func(of application.HistoryOne, says string) atlas.Drawn { return r.p.Custom(r.Head(), of, says) })
		}
	})
}

// FR-068, FR-069: what is drawn beside the passage on slave labour and beside each of the four of the espresso
// machine stands there whole, in both layouts.
func TestTheListsThatLeaveNothingOut(t *testing.T) {
	const later, machines = 3, 7
	over(t, func(r rig) {
		listed := func(id string, d atlas.Drawn, want int) {
			n := 0
			for _, s := range d.Spots {
				if s.Act == paint.OpenMoment {
					n++
				}
			}
			if n != want {
				t.Errorf("%s has %d moments beside it, not %d", id, n, want)
			}
		}
		const labour = "coffee-spreads-in-the-para-ba-valley-on-slave-labour"
		r.SeeMoment(labour)
		listed(labour, r.p.Moment(r.Head(), r.TheOneOfHistory(), ""), later)
		for _, id := range []string{"moriondo", "bezzera", "pavoni", "gaggia"} {
			r.SeePerson(id)
			listed(id, r.p.Person(r.Head(), r.TheOneOfHistory(), ""), machines)
		}
	})
}

// FR-021: every button of a page of history leads somewhere else: each way on and each moment beside it.
func TestEveryWayOfHistoryLeads(t *testing.T) {
	over(t, func(r rig) {
		for _, m := range r.Moments.All() {
			r.SeeMoment(m.ID)
			here := r.Page()
			d := r.p.Moment(r.Head(), r.TheOneOfHistory(), "")
			ways := 0
			for _, s := range d.Spots {
				if s.Act != paint.FollowHistory && s.Act != paint.OpenMoment {
					continue
				}
				if r.SeeMoment(m.ID); s.Act == paint.OpenMoment {
					r.SeeMomentAt(s.At)
				} else {
					ways++
					r.FollowHistory(s.At)
				}
				if r.Page() == here {
					t.Errorf("%s: %d of %d leads to itself", m.ID, s.At, s.Act)
				}
			}
			r.SeeMoment(m.ID)
			if of := r.TheOneOfHistory(); ways != len(of.Also) || slices.Contains(of.Also, "") {
				t.Error(fmt.Sprint(m.ID, ": ", ways, " buttons for ", of.Also))
			}
		}
	})
}
