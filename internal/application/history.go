package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/moments"
)

// HistoryView is a page of this subject. What is kept has its number, so a new one goes at the end.
type HistoryView int

const (
	ThroughTime HistoryView = iota
	OneMoment               // or a legend
	TheLegends              // which have no date
	AllPeople
	OnePerson
	AllCustoms
	OneCustom
	ChooseAPlace // whose moments are listed
	ChooseASort
	historyViews
)

// HistoryAt is where the reader is in the story of coffee. TimesAt is where they are among the
// moments; Person and Custom are the IDs of those last looked at.
type HistoryAt struct {
	View HistoryView
	atlas.TimesAt
	Person, Custom string
}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at HistoryAt) with(from HistoryAt) HistoryAt {
	at.View = from.View
	switch from.View {
	case ThroughTime, OneMoment, ChooseAPlace, ChooseASort:
		at.TimesAt = from.TimesAt
	case OnePerson:
		at.Person = from.Person
	case OneCustom:
		at.Custom = from.Custom
	}
	return at
}

// historyTopic is the desk as this subject uses it.
type historyTopic struct {
	atlas.Bare
	*Desk
}

func (t historyTopic) at() *HistoryAt { return &t.page.History }

func (t historyTopic) Basis() string { return sourced }

// oneOfHistory is the page showing where it is about one thing; false for a list.
func (d *Desk) oneOfHistory() (HistoryOne, bool) {
	switch d.page.History.View {
	case OneMoment, OnePerson, OneCustom:
		return d.TheOneOfHistory(), true
	}
	return HistoryOne{}, false
}

func (t historyTopic) Heading() string {
	switch t.at().View {
	case OneMoment:
		return headingOf(t.moment())
	case OnePerson, OneCustom:
		return t.TheOneOfHistory().Name
	case TheLegends:
		return "Legends"
	case AllPeople:
		return "People"
	case AllCustoms:
		return "Customs"
	}
	return History.String()
}

func (t historyTopic) Credits() string {
	if of, ok := t.oneOfHistory(); ok {
		return of.credit
	}
	switch t.at().View {
	case AllPeople:
		return "Names, dates: Wikipedia, CC BY-SA 4.0; Wikidata, CC0. Each portrait is credited on its page."
	case AllCustoms:
		return "Words: Wikipedia, CC BY-SA 4.0. Each photograph is credited on its own page."
	}
	return "Wikipedia, CC BY-SA 4.0; W. H. Ukers, 1922, public domain; patents. Each moment names its own."
}

func (t historyTopic) Reading() string {
	of, _ := t.oneOfHistory()
	return of.article
}

func (t historyTopic) Called() string {
	if of, ok := t.oneOfHistory(); ok {
		return of.Name
	}
	return t.Heading()
}

func (t historyTopic) Matter() (atlas.Thing, bool) {
	of, ok := t.oneOfHistory()
	return of.thing, ok
}

func (t historyTopic) Mend(p *Page) {
	at := &p.History
	t.past().Mend(&at.TimesAt)
	if t.Moments.One(at.Moment) == nil {
		at.Moment = ""
	}
	if t.People.One(at.Person) == nil {
		at.Person = ""
	}
	if t.Customs.One(at.Custom) == nil {
		at.Custom = ""
	}
	if at.View < 0 || at.View >= historyViews || at.View == OneMoment && at.Moment == "" || at.View == OnePerson && at.Person == "" || at.View == OneCustom && at.Custom == "" {
		at.View = ThroughTime
	}
}

func (t historyTopic) Enter() { t.at().View = ThroughTime }

// Lead goes from a person to the people, from a custom to the customs and from any other page to the
// line of time.
func (t historyTopic) Lead() {
	switch at := t.at(); at.View {
	case OnePerson:
		at.View = AllPeople
	case OneCustom:
		at.View = AllCustoms
	default:
		at.View = ThroughTime
	}
}

// Step goes on in the order of the list that the page showing belongs to: a legend among the legends,
// a moment among those listed.
func (t historyTopic) Step(n int) {
	at := t.at()
	switch at.View {
	case OneMoment:
		if t.moment().Legend {
			at.Moment = besideIn(t.legends(), t.moment(), n).ID
			return
		}
		t.past().Step(&at.TimesAt, n)
	case OnePerson:
		at.Person = t.People.Beside(at.Person, n)
	case OneCustom:
		at.Custom = besideIn(t.customsByCountry(), t.Customs.One(at.Custom), n).ID
	}
}

// besideIn is the one n places after another of a list, going round.
func besideIn[T any](all []*T, one *T, n int) *T {
	return all[(slices.Index(all, one)+n+len(all))%len(all)]
}

// datedSorts are the sorts a moment with a date may be of.
var datedSorts = slices.DeleteFunc(slices.Clone(moments.Sorts), func(s string) bool { return s == moments.Legend })

// past is all that happened. A legend is no event and stands on no line of time (FR-066).
func (d *Desk) past() atlas.Past[moments.Moment] {
	return atlas.Past[moments.Moment]{
		Of: d.Moments.Events, Regions: moments.Regions, Sorts: datedSorts,
		On: func(m *moments.Moment) ([]string, string) { return []string{m.Region}, m.Sort },
	}
}

// lineCalled is the name of a part of the world where that says more than the record: its line has the
// islands of the Caribbean too. Any other name stays.
func lineCalled(name string) string {
	if name == "North America" {
		return "North and Central America, Caribbean"
	}
	return name
}

// happened is a moment as a list has it. At is its place among all of them, the legends too.
func (d *Desk) happened(m *moments.Moment) atlas.Happened {
	return atlas.Happened{At: d.Moments.Place(m.ID), Year: m.Year, Date: m.Date, Sort: m.Sort, Label: m.Title, Place: m.Place}
}

// HistoryPage is the page the subject opens on (FR-066): a line of time for each part of the world over
// the moments listed. Place and Sort are what was chosen to list alone, empty for all. People, Customs
// and Legends are how many there are of each.
type HistoryPage struct {
	atlas.Times
	Place, Sort              string
	People, Customs, Legends int
}

// TheHistory is that page. Its lines are always those of the parts of the world.
func (d *Desk) TheHistory() HistoryPage {
	at, past := d.page.History.TimesAt, d.past()
	lines := at
	lines.ByEvent, lines.Sort = false, ""
	page := HistoryPage{
		Times: past.Times(lines, moments.Pace, lineCalled, d.happened),
		Place: at.Region, Sort: at.Sort, People: len(d.People.All()), Customs: len(d.Customs.All()), Legends: len(d.legends()),
	}
	page.Rows, page.Chosen = nil, 0
	last := d.Moments.Place(at.Moment)
	for _, m := range past.Listed(at) {
		row := past.Row(lines, m, d.happened)
		if row.At = d.Moments.Place(m.ID); row.At < last {
			page.Chosen++
		}
		page.Rows = append(page.Rows, row)
	}
	page.Chosen = max(0, min(page.Chosen, len(page.Rows)-1))
	return page
}

// ListPlace lists the moments of the line in place i alone; all of them again where it was chosen.
func (d *Desk) ListPlace(i int) {
	at := &d.page.History.TimesAt
	if at.ByEvent {
		at.LayOut(false)
	}
	d.past().Choose(at, i)
}

// listSort lists the moments of a sort alone (FR-068).
func (d *Desk) listSort(sort string) {
	d.SeeHistory(ThroughTime)
	at := &d.page.History.TimesAt
	at.LayOut(true)
	at.Sort = sort
}

// StayAt keeps the list at a moment when what is listed changes.
func (d *Desk) StayAt(i int) { d.page.History.Moment = d.Moments.ID(&d.Moments.All()[i]) }

// SeeMomentAt opens the page of the moment in place i of them all.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Moments.ID(&d.Moments.All()[i])) }

// HistoryChoices is what the list may be of alone: the parts of the world or the sorts of moment, all of
// them first. Sorts says which of the two it is.
type HistoryChoices struct {
	Title string
	Of    []atlas.Option
	Sorts bool
}

// TheHistoryChoices is that page.
func (d *Desk) TheHistoryChoices() HistoryChoices {
	at := d.page.History
	title, names, of := "Moments by place", moments.Regions, func(m *moments.Moment) string { return m.Region }
	if at.View == ChooseASort {
		title, names, of = "Moments by sort", datedSorts, func(m *moments.Moment) string { return m.Sort }
	}
	all := d.Moments.Events
	page := HistoryChoices{Title: title, Sorts: at.View == ChooseASort, Of: []atlas.Option{{Name: "All moments", Count: len(all.All()), On: at.Chosen() == ""}}}
	for i, name := range names {
		many := len(all.Where(func(m *moments.Moment) bool { return of(m) == name }))
		page.Of = append(page.Of, atlas.Option{Name: text.Capital(lineCalled(name)), Count: many, On: name == at.Chosen(), At: i + 1})
	}
	return page
}

// ChooseHistory lists what choice i of that page is of.
func (d *Desk) ChooseHistory(i int) {
	at := &d.page.History
	bySort := at.View == ChooseASort
	at.View = ThroughTime
	at.LayOut(bySort)
	if i > 0 {
		d.past().Choose(&at.TimesAt, i-1)
	}
}
