package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"
)

// historyUnder is how long the line under a name that was found may be.
const historyUnder = 60

// Entries are the lists, the moments, the people and the customs, each found by its other names too.
func (t historyTopic) Entries() []atlas.Findable[Page] {
	var all []atlas.Findable[Page]
	add := func(name, under string, at HistoryAt, also ...string) {
		all = append(all, atlas.Findable[Page]{Name: name, Under: atlas.Shortened(under, historyUnder), Also: also, Page: Page{Subject: History, History: at}})
	}
	add("People", "In the order they lived", HistoryAt{View: AllPeople})
	add("Customs", "By country", HistoryAt{View: AllCustoms})
	add("Legends", "Stories with no date", HistoryAt{View: TheLegends})
	for _, m := range t.Moments.All() {
		add(m.Title, text.Capital(joined(m.Date, m.Sort, m.Place)), HistoryAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: m.ID}}, m.Place)
	}
	for i := range t.People.All() {
		p := &t.People.All()[i]
		add(p.Name, "Person: "+joined(p.Role, lifeOf(p)), HistoryAt{View: OnePerson, Person: p.ID})
	}
	for _, c := range t.Customs.All() {
		add(c.Name, "Custom: "+c.Where, HistoryAt{View: OneCustom, Custom: c.ID}, c.Native, c.What)
	}
	return all
}

// Behind is where the page showing is from: of one thing its own sources, else those of the whole
// subject.
func (t historyTopic) Behind() (heading string, words []string) {
	if of, ok := t.oneOfHistory(); ok {
		words = credits.Sources(of.told)
		for _, shown := range of.Pictures {
			p := t.Gallery.One(shown.ID)
			words = append(words, credits.Picture(p.Shows, &p.Picture))
		}
		return of.Name, append(words, of.credit)
	}
	var from []cited.Words
	for _, m := range t.Moments.All() {
		from = append(from, allWords(m.Words, m.Also)...)
	}
	for _, p := range t.People.All() {
		from = append(from, allWords(p.Words, p.Also)...)
		if p.LifeFrom.Name != "" {
			from = append(from, cited.Words{From: p.LifeFrom})
		}
	}
	for _, c := range t.Customs.All() {
		from = append(from, allWords(c.Words, c.Also)...)
	}
	var patents []string
	for _, m := range t.Moments.All() {
		if m.Patent != nil && !slices.Contains(patents, m.Patent.Number) {
			patents = append(patents, m.Patent.Number)
		}
	}
	return History.String(), append([]string{
		fmt.Sprintf("The %d moments stand by date, each with the date its source writes. A legend has no place on a line of time: it is told among the legends.", len(t.Moments.Events.All())),
		atlas.AboutTheDots,
		"Slavery, forced labour and the taking of land are told in the words of their sources, each as a sort of its own.",
		"The people stand in the order they lived. Dates that no source gives are not known. A portrait stands only where one without doubt is held.",
		"Of a patent the number, the title, the days it was filed and granted and the names on it are taken: " + atlas.InARow(patents) + ".",
	}, credits.Sources(from)...)
}
