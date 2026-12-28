package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/moments"
)

// HistoryOne is the page of one moment, legend, person or custom. Name is what it is called; Title stands
// over its words where that is not the title of the page already. Date is as its source writes it,
// Under the line below. Legend says that it is no more than told (FR-067, FR-069).
type HistoryOne struct {
	ID, Name           string
	Legend             bool
	Title, Date, Under string
	Pictures           []HistoryPicture
	Parts              []HistoryPart
	List               HistoryList
	Also               []string // the names of the pages it leads to
	Article            bool
	From               string // the sources of all its parts together

	credit, article string
	thing           atlas.Thing
	told            []cited.Words
}

// HistoryPicture is a photograph with what it shows. Portrait says that it is somebody's face.
type HistoryPicture struct {
	ID, Caption string
	Portrait    bool
}

// HistoryPart is a piece of what is told: paragraphs or facts under a heading of their own, which the first
// has not. From names the sources of it. More says that a page with no room leaves it out, Brief that the
// heading stands before the words and not over them, Aside that it has a place of its own under a photograph
// where the page has one.
type HistoryPart struct {
	Title string
	Words []string
	Facts []atlas.Row
	From  string
	More  bool
	Brief bool
	Aside bool
	told  []cited.Words
}

// HistoryList is moments under a heading.
type HistoryList struct {
	Title string
	Rows  []HistoryRow
	All   int // how many there are

	before bool
}

// HistoryRow is one of them. Who had a part in it is named where the list is of more people than one.
type HistoryRow struct {
	atlas.Happened
	Who string
}

// Less is the list without the one farthest from the page it stands on.
func (l HistoryList) Less() HistoryList {
	if l.before {
		l.Rows = l.Rows[1:]
	} else {
		l.Rows = l.Rows[:len(l.Rows)-1]
	}
	return l
}

// The headings of what is told and of what is not known.
const (
	notSettledYet = "Not settled"
	thePatent     = "The patent"
	theStory      = "The story"
)

// portrait is what the photograph of a face is called.
const portrait = "portrait"

// TheOneOfHistory is the page of the moment, the person or the custom last looked at.
func (d *Desk) TheOneOfHistory() HistoryOne {
	at := d.page.History
	switch at.View {
	case OnePerson:
		return d.personPage(d.People.One(at.Person))
	case OneCustom:
		return d.customPage(d.Customs.One(at.Custom))
	}
	return d.momentPage(d.moment())
}

// FollowHistory goes where way i of the page showing leads.
func (d *Desk) FollowHistory(i int) {
	at := d.page.History
	var ways atlas.Ways
	switch at.View {
	case OnePerson:
		ways = d.personWays(d.People.One(at.Person))
	case OneCustom:
		ways = d.customWays(d.Customs.One(at.Custom))
	default:
		ways = d.momentWays(d.moment())
	}
	ways[i].See()
}

// partOf is some words as a part of a page: every sentence of theirs is a paragraph.
func partOf(title string, of []cited.Words) HistoryPart {
	p := HistoryPart{Title: title, From: sourcesNamed(of), told: of}
	for _, w := range of {
		p.Words = append(p.Words, w.Sentences...)
	}
	return p
}

// Together are parts with the sources of them all under the last.
func Together(parts []HistoryPart) []HistoryPart {
	out := slices.Clone(parts)
	var all []cited.Words
	for i := range out {
		all, out[i].From = append(all, out[i].told...), ""
	}
	if len(out) > 0 {
		out[len(out)-1].From = sourcesNamed(all)
	}
	return out
}

// asideParts are the parts that stand under a label of their own.
func asideParts(of []told.Aside) (out []HistoryPart) {
	for _, a := range of {
		out = append(out, partOf(a.Label, []cited.Words{a.Words}))
	}
	return out
}

// unsaid is what is not settled of something, empty where one of the sentences told of it says as much.
func unsaid(contested string, told []cited.Words) string {
	for _, w := range told {
		for _, s := range w.Sentences {
			if strings.Contains(strings.ToLower(s), strings.ToLower(contested)) {
				return ""
			}
		}
	}
	return contested
}

// unsettled is what is not settled of something, in the few words the record has of it.
func unsettled(of ...string) (out []HistoryPart) {
	var words []string
	for _, w := range of {
		if w != "" {
			words = append(words, text.Capital(w)+".")
		}
	}
	if len(words) == 0 {
		return nil
	}
	return []HistoryPart{{Title: notSettledYet, Words: words, Brief: true}}
}

// sourcesNamed are the sources of some words as they stand under those: the articles of Wikipedia together.
func sourcesNamed(of []cited.Words) string {
	var articles, out []string
	for _, s := range cited.Sources(of) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			articles = append(articles, title)
		} else {
			out = append(out, s.Name)
		}
	}
	if len(articles) > 0 {
		out = append([]string{cited.FromWiki + strings.Join(articles, "; ")}, out...)
	}
	return strings.Join(out, ". ")
}

// historyPictures are photographs as the page of name shows them. Whoever made one is named in the credit, so
// not under it as well; a portrait of the one over whose page it stands needs no name.
func historyPictures(name string, of []*gallery.Photograph) (out []HistoryPicture) {
	for _, p := range of {
		shows := HistoryPicture{ID: p.ID, Caption: strings.TrimSuffix(p.Shows, ", "+p.Picture.Maker)}
		if shows.Caption == name {
			shows.Caption = ""
		}
		out = append(out, shows)
	}
	return out
}

// finished is a page with what stands round it: the credit of its words, its photographs and a patent,
// its article and what a note on it is kept under. The photograph is called shot.
func (p HistoryOne) finished(sort, shot string, shown []*gallery.Photograph, patent *moments.Patent, more ...credits.Share) HistoryOne {
	p.Pictures, p.thing = historyPictures(p.Name, shown), atlas.Thing{Key: strings.ToLower(sort) + "/" + p.ID, Name: p.Name, Sort: sort}
	for i := range p.Pictures {
		p.Pictures[i].Portrait = shot == portrait
	}
	p.article = credits.Article(p.Name, p.told)
	p.Article, p.From = p.article != "", sourcesNamed(p.told)
	var of []credits.Share
	for _, s := range cited.Sources(p.told) {
		one := credits.Share{What: "words", From: s.Name, Licence: s.Licence}
		if strings.HasPrefix(s.Name, cited.FromWiki) {
			one.From = "Wikipedia"
		}
		if !slices.Contains(of, one) {
			of = append(of, one)
		}
	}
	if patent != nil {
		of = append(of, credits.Share{What: "patent", From: patent.Number})
	}
	of = append(of, more...)
	of = append(of, shares(shot, shown)...)
	p.credit = cmp.Or(credits.Shared(of...), "No source is held of its words.")
	return p
}

// shares credit photographs, each maker once; those of more than one maker stand together, by licence.
func shares(shot string, shown []*gallery.Photograph) (out []credits.Share) {
	for _, s := range shown {
		one := credits.Share{What: shot, From: credits.Maker(s.Picture.Maker), Licence: s.Picture.Licence}
		if !slices.Contains(out, one) {
			out = append(out, one)
		}
	}
	if len(out) == 1 && len(shown) > 1 {
		out[0].What += "s"
	}
	if len(out) < 2 {
		return out
	}
	var licences []string
	makers := map[string][]string{}
	for _, s := range out {
		if !slices.Contains(licences, s.Licence) {
			licences = append(licences, s.Licence)
		}
		makers[s.Licence] = append(makers[s.Licence], s.From)
	}
	for i, l := range licences {
		licences[i] = strings.Join(append(makers[l], strings.Replace(l, "Public", "public", 1)), ", ")
	}
	return []credits.Share{{What: shot + "s", From: strings.Join(licences, "; ")}}
}

// countryName is what a country is called, as FAO has it for one that grows coffee, else as the map
// has it; empty for one that is in neither.
func (d *Desk) countryName(id string) (name string) {
	if l := d.Outlines.Land(id); l != nil && len(l.Names) > 0 {
		name = l.Names[0]
	}
	if c := d.Growers.One(id); c != nil {
		name = c.Name
	}
	return name
}

// toCountries are ways with those to the pages of some countries: only of those that grow coffee.
func (d *Desk) toCountries(ways atlas.Ways, ids []string) atlas.Ways {
	for _, id := range ids {
		if c := d.Growers.One(id); c != nil {
			ways = ways.To(c.Name, "Country: "+c.Name, func() { d.SeeCountry(id) })
		}
	}
	return ways
}

// toCustoms are ways with those to the customs of some countries but one.
func (d *Desk) toCustoms(ways atlas.Ways, countries []string, without string) atlas.Ways {
	for _, id := range countries {
		for _, c := range d.Customs.In(id) {
			if name := "Custom: " + c.Name; c.ID != without {
				ways = ways.To(name, name, func() { d.SeeCustom(c.ID) })
			}
		}
	}
	return ways
}

// toNaming are ways with those to the things and the subjects whose records name one of some pages.
func (d *Desk) toNaming(ways atlas.Ways, refs ...told.Ref) atlas.Ways {
	names := func(see []told.Ref) bool {
		return slices.ContainsFunc(see, func(r told.Ref) bool { return slices.Contains(refs, r) })
	}
	for i := range d.Wares.All() {
		if v := &d.Wares.All()[i]; names(v.See) {
			ways = ways.To(v.Named(), thingSort(v)+": "+v.Named(), func() { d.SeeThing(v.ID) })
		}
	}
	for i := range d.Subjects.All() {
		if v := &d.Subjects.All()[i]; names(v.See) {
			ways = ways.To(v.Title, "The plant: "+v.Title, func() { d.SeeSubject(v.ID) })
		}
	}
	return ways
}

// momentsListed are moments in a list, which may be some of more. A legend has no date there (FR-066).
func (d *Desk) momentsListed(title string, of []*moments.Moment, all int) HistoryList {
	l := HistoryList{Title: title, All: all}
	for _, m := range of {
		row := HistoryRow{Happened: d.happened(m)}
		if m.Legend {
			row.Date, row.Sort = "", ""
		}
		l.Rows = append(l.Rows, row)
	}
	return l
}
