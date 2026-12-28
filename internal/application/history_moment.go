package application

import (
	"cmp"
	"slices"
	"unicode"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/moments"
)

// plainly are the sorts that are told plainly and lead to one another (FR-068).
var plainly = []string{moments.Slavery, moments.ForcedLabour, moments.Land}

// besideMost is how many moments stand beside one on its page.
const besideMost = 4

// moment is the one last looked at.
func (d *Desk) moment() *moments.Moment { return d.Moments.One(d.page.History.Moment) }

// legends are the stories that are no events (FR-066).
func (d *Desk) legends() []*moments.Moment {
	return d.Moments.Where(func(m *moments.Moment) bool { return m.Legend })
}

// dateOf is a moment's date as its source writes it. A year alone would make an event of a legend, so there
// it is the year the story is told of (FR-066).
func dateOf(m *moments.Moment) string {
	if m.Legend && m.Date != "" && unicode.IsDigit(rune(m.Date[0])) {
		return "Told of " + m.Date
	}
	return text.Capital(m.Date)
}

// headingOf is the title of a moment's page: what sort of moment it is.
func headingOf(m *moments.Moment) string {
	switch {
	case m.Legend:
		return "A legend"
	case slices.Contains(plainly, m.Sort):
		return "Coffee and " + m.Sort
	}
	return text.Capital(m.Sort)
}

// momentPage is a moment's page (FR-067).
func (d *Desk) momentPage(m *moments.Moment) HistoryOne {
	page := HistoryOne{
		ID: m.ID, Name: m.Title, Legend: m.Legend, Title: m.Title, Date: dateOf(m), Under: joined(text.Capital(m.Sort), m.Place),
		List: d.around(m), Also: d.momentWays(m).Names(), told: allWords(m.Words, m.Also),
	}
	sort, first := "Moment", ""
	if m.Legend {
		page.Under, sort, first = m.Place, "Legend", theStory
	}
	if len(m.Words) > 0 {
		page.Parts = append(page.Parts, partOf(first, m.Words))
	}
	page.Parts = append(append(append(page.Parts, asideParts(m.Also)...), unsettled(unsaid(m.Contested, page.told))...), patentOf(m.Patent)...)
	return page.finished(sort, "photograph", d.Gallery.Held(m.Photographs), m.Patent)
}

// patentOf are the facts of a patent: the day it was filed apart from the day it was granted.
func patentOf(p *moments.Patent) []HistoryPart {
	if p == nil {
		return nil
	}
	facts := []atlas.Row{atlas.Plain("Number", p.Number)}
	add := func(label, value string) {
		if value != "" {
			facts = append(facts, atlas.Plain(label, value))
		}
	}
	add("Title", p.Title)
	add("Filed", cmp.Or(p.Filed, NotGiven))
	add("Granted", cmp.Or(p.Granted, NotGiven))
	add("Inventor", cmp.Or(p.Inventor, NotGiven))
	add("Assigned to", p.Assigned)
	return []HistoryPart{{Title: thePatent, Facts: facts}}
}

// around are the moments beside one: the other legends; else those after it in its country, those
// before it where it is the last. One that is told plainly has those of its own sort there.
func (d *Desk) around(m *moments.Moment) HistoryList {
	if m.Legend {
		others := slices.DeleteFunc(d.legends(), func(l *moments.Moment) bool { return l.ID == m.ID })
		return d.momentsListed("The other legends", others, len(others))
	}
	where := ""
	if len(m.Countries) > 0 {
		where = d.countryName(m.Countries[0])
	}
	if where == "" {
		return HistoryList{}
	}
	in := slices.DeleteFunc(d.Moments.In(m.Countries[0]), func(o *moments.Moment) bool { return o.Legend })
	what := ""
	if slices.Contains(plainly, m.Sort) {
		of := slices.DeleteFunc(slices.Clone(in), func(o *moments.Moment) bool { return o.Sort != m.Sort })
		if len(of) > 1 {
			in, what = of, ": "+m.Sort
		}
	}
	at := slices.Index(in, m)
	before, after := in[:at], in[at+1:]
	var l HistoryList
	switch {
	case len(after) > 0:
		l = d.momentsListed(where+", later"+what, after[:min(besideMost, len(after))], len(after))
	case len(before) > 0:
		l = d.momentsListed(where+", earlier"+what, before[max(0, len(before)-besideMost):], len(before))
		l.before = true
	}
	if what != "" {
		for i := range l.Rows {
			l.Rows[i].Sort = "" // the title says it
		}
	}
	return l
}

// momentWays are the brewer, the people and the countries that a moment is about (FR-067), the customs
// there and the lists of what is told plainly (FR-068).
func (d *Desk) momentWays(m *moments.Moment) (ways atlas.Ways) {
	ways = d.toPeople(d.toNaming(ways, told.Ref("moment/"+m.ID)), m.People)
	ways = d.toCountries(ways, m.Countries)
	if !slices.Contains(plainly, m.Sort) {
		return d.toCustoms(ways, m.Countries, "")
	}
	all := "All moments of " + m.Sort
	ways = ways.To(all, all, func() { d.listSort(m.Sort) })
	for _, sort := range plainly {
		if sort != m.Sort {
			ways = ways.To(text.Capital(sort), "All moments of "+sort, func() { d.listSort(sort) })
		}
	}
	return ways
}

// toPeople are ways with those to some people.
func (d *Desk) toPeople(ways atlas.Ways, ids []string) atlas.Ways {
	for _, id := range ids {
		if p := d.People.One(id); p != nil {
			ways = ways.To(p.Name, "Person: "+p.Name, func() { d.SeePerson(id) })
		}
	}
	return ways
}

// LegendsPage is the stories that have no place on a line of time, each with what is known of it.
// Chosen is the place of the one last looked at.
type LegendsPage struct {
	Of     []LegendCard
	Chosen int
}

// LegendCard is one of them. At is its place among all the moments; Told is where and since when it
// is told and Settled what is said against it.
type LegendCard struct {
	At                  int
	Name, Told, Settled string
	Shown               string
}

// AllLegends is that page.
func (d *Desk) AllLegends() (page LegendsPage) {
	for i, m := range d.legends() {
		if m.ID == d.page.History.Moment {
			page.Chosen = i
		}
		card := LegendCard{At: d.Moments.Place(m.ID), Name: m.Title, Told: joined(dateOf(m), m.Place), Settled: text.Capital(m.Contested)}
		if shown := d.Gallery.Held(m.Photographs); len(shown) > 0 {
			card.Shown = shown[0].ID
		}
		page.Of = append(page.Of, card)
	}
	return page
}
