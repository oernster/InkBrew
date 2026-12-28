package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/people"
)

// espresso are the people whose machines followed one another. No one of them is called the inventor:
// the page of each has the moments of them all (FR-069).
var espresso = []string{"moriondo", "bezzera", "pavoni", "gaggia"}

// PersonCard is somebody in the list: Shown is a portrait of them, empty where none is held.
type PersonCard struct {
	ID, Name, Life, Role string
	Legend               bool
	Shown                string
}

// PeoplePage is the people in the order they lived (FR-069). Chosen is the place of the one last looked
// at.
type PeoplePage struct {
	Of     []PersonCard
	Chosen int
}

// ThePeople is that page. Only what shows somebody's face stands beside a name.
func (d *Desk) ThePeople() PeoplePage {
	page := PeoplePage{Chosen: max(0, d.People.Place(d.page.History.Person))}
	for i := range d.People.All() {
		p := &d.People.All()[i]
		card := PersonCard{ID: p.ID, Name: p.Name, Life: lifeOf(p), Role: p.Role, Legend: p.Legend}
		if shown := d.Gallery.Held([]string{p.Photograph}); p.Face && len(shown) > 0 {
			card.Shown = p.Photograph
		}
		page.Of = append(page.Of, card)
	}
	return page
}

// SeePersonAt opens the page of the one in place i of that list.
func (d *Desk) SeePersonAt(i int) { d.SeePerson(d.People.ID(&d.People.All()[i])) }

// lifeOf is somebody's dates.
func lifeOf(p *people.Person) string { return cmp.Or(p.Life, "dates "+NotKnown) }

// personPage is somebody's page (FR-069).
func (d *Desk) personPage(p *people.Person) HistoryOne {
	page := HistoryOne{
		ID: p.ID, Name: p.Name, Legend: p.Legend, Date: lifeOf(p), Under: p.Role,
		List: d.theirMoments(p), Also: d.personWays(p).Names(), told: allWords(p.Words, p.Also),
	}
	if p.Legend {
		page.Date = "" // the word stands over the page
	}
	if len(p.Words) > 0 {
		who := partOf("", p.Words)
		who.Words = []string{strings.Join(who.Words, " ")} // one passage, as somebody is told of
		page.Parts = append(page.Parts, who)
	}
	disputed, with := []string{unsaid(p.Contested, page.told)}, d.Moments.With(p.ID)
	for _, m := range with {
		if unsaid(m.Contested, page.told) != "" {
			disputed = append(disputed, m.Title+": "+m.Contested)
		}
	}
	if p.Legend {
		disputed = nil // the word stands over the page
	}
	page.Parts = append(append(page.Parts, asideParts(p.Also)...), unsettled(disputed...)...)
	switch {
	case len(with) == 0:
	case slices.Contains(espresso, p.ID):
		page = page.withWords(HistoryPart{Title: "His machine", Aside: true}, with[0].Words)
	default:
		page = page.withWords(HistoryPart{Title: with[0].Title, More: true}, with[0].Words)
	}
	shot := "photograph"
	if p.Face {
		shot = portrait
	}
	var dates []credits.Share
	if p.LifeFrom.Name != "" {
		dates = []credits.Share{{What: "dates", From: p.LifeFrom.Name, Licence: p.LifeFrom.Licence}}
	}
	return page.finished("Person", shot, d.Gallery.Held([]string{p.Photograph}), nil, dates...)
}

// withWords is a page with a part more that has the words of something else, no sentence twice.
func (p HistoryOne) withWords(part HistoryPart, words []cited.Words) HistoryOne {
	has := partOf(part.Title, words)
	part.Words, part.From, part.told = has.Words, has.From, has.told
	for _, has := range p.Parts {
		part.Words = slices.DeleteFunc(part.Words, func(s string) bool {
			return slices.ContainsFunc(has.Words, func(told string) bool { return strings.Contains(told, s) })
		})
	}
	if len(part.Words) > 0 {
		p.Parts, p.told = append(p.Parts, part), append(p.told, words...)
	}
	return p
}

// followed are the people whose moments stand on somebody's page.
func followed(p *people.Person) []string {
	if slices.Contains(espresso, p.ID) {
		return espresso
	}
	return []string{p.ID}
}

// theirMoments are the moments somebody had a part in, by date.
func (d *Desk) theirMoments(p *people.Person) HistoryList {
	title, who := "Moments, by date", followed(p)
	if len(who) > 1 {
		title = "Espresso machines, by date"
	} else if p.Legend {
		title = theStory
	}
	of := d.Moments.Where(func(m *moments.Moment) bool {
		return slices.ContainsFunc(m.People, func(id string) bool { return slices.Contains(who, id) })
	})
	l := d.momentsListed(title, of, len(of))
	for i, m := range of {
		if len(who) > 1 || len(m.People) > 1 {
			l.Rows[i].Who = d.named(m.People)
		}
	}
	return l
}

// named are the names of some people.
func (d *Desk) named(ids []string) string {
	var names []string
	for _, id := range ids {
		if p := d.People.One(id); p != nil {
			names = append(names, p.Name)
		}
	}
	return strings.Join(names, ", ")
}

// personWays are what somebody is joined to: what is named with them, the people of the same moments
// and the countries of theirs.
func (d *Desk) personWays(p *people.Person) (ways atlas.Ways) {
	refs := []told.Ref{told.Ref("person/" + p.ID)}
	with, others := d.Moments.With(p.ID), followed(p)
	for _, m := range with {
		refs, others = append(refs, told.Ref("moment/"+m.ID)), append(others[:len(others):len(others)], m.People...)
	}
	ways = d.toNaming(ways, refs...)
	ways = d.toPeople(ways, onceEach(others, p.ID))
	var countries []string
	for _, m := range with {
		countries = append(countries, m.Countries...)
	}
	return d.toCountries(ways, onceEach(countries))
}

// onceEach are some IDs in their order, each once, without some others.
func onceEach(ids []string, without ...string) (out []string) {
	for _, id := range ids {
		if !slices.Contains(out, id) && !slices.Contains(without, id) {
			out = append(out, id)
		}
	}
	return out
}
