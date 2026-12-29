package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/moments"
)

// said is all that stands on a page about one thing.
func said(of HistoryOne) string {
	var words []string
	for _, p := range of.Parts {
		words = append(append(words, p.Title), p.Words...)
	}
	return strings.Join(words, "\n")
}

// FR-069: where the sources of the parts stand together, each is named once under the last part.
func TestSourcesTogether(t *testing.T) {
	t.Parallel()
	same(t, "of nothing", len(Together(nil)), 0)
	d := opened()
	d.SeePerson("moriondo")
	parts := d.TheOneOfHistory().Parts
	all := Together(parts)
	same(t, "under the first", all[0].From, "")
	same(t, "under the last", all[len(all)-1].From, "Wikipedia: Angelo Moriondo; Luigi Bezzera; Espresso machine")
	same(t, "the parts themselves", parts[0].From, "Wikipedia: Angelo Moriondo")
}

// titles are those of the moments of a list.
func titles(rows []HistoryRow) (out []string) {
	for _, r := range rows {
		out = append(out, r.Label)
	}
	return out
}

// FR-069: the people stand in the order they lived, each with a portrait only where the photograph is one.
// Kaldi is a legend; the picture held of John Arbuckle is his house and no face.
func TestThePeople(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeHistory(AllPeople)
	same(t, "the title", d.Head().Title, "People")
	of := d.ThePeople()
	same(t, "all of them", len(of.Of), len(d.People.All()))
	for i, p := range d.People.All() {
		card := of.Of[i]
		same(t, "in order", card.ID, p.ID)
		same(t, p.ID+", a face", card.Shown != "", p.Face && p.Photograph != "")
		if card.Life == "" {
			t.Errorf("%s has no dates and does not say so", p.ID)
		}
	}
	at := func(id string) PersonCard {
		return of.Of[slices.IndexFunc(of.Of, func(c PersonCard) bool { return c.ID == id })]
	}
	same(t, "Kaldi", at("kaldi").Legend, true)
	var faces []string
	for _, c := range of.Of {
		if c.Shown != "" {
			faces = append(faces, c.ID)
		}
	}
	slices.Sort(faces)
	same(t, "the faces that are shown", strings.Join(faces, " "), "de-clieu moriondo multatuli rumford")
	same(t, "Arbuckle", at("arbuckle").Shown, "")
	d.SeePerson("arbuckle")
	same(t, "his house", len(d.TheOneOfHistory().Pictures), 1)
	same(t, "is no portrait", strings.Contains(d.Head().Credit, "Portrait"), false)
	d.SeePersonAt(0)
	same(t, "the first", d.TheOneOfHistory().ID, d.People.All()[0].ID)
	d.Move(1)
	same(t, "the next", d.TheOneOfHistory().ID, d.People.All()[1].ID)
}

// FR-069: the page of each of the four of the espresso machine has the moments of them all and leads to the
// others; nobody is called its inventor by the app.
func TestTheFourOfEspresso(t *testing.T) {
	t.Parallel()
	names := []string{"Angelo Moriondo", "Luigi Bezzera", "Desiderio Pavoni", "Achille Gaggia"}
	d := opened()
	var first []string
	for i, id := range []string{"moriondo", "bezzera", "pavoni", "gaggia"} {
		d.SeePerson(id)
		of := d.TheOneOfHistory()
		same(t, "the list", of.List.Title, "Espresso machines, by date")
		if i == 0 {
			first = titles(of.List.Rows)
		}
		same(t, "the same moments", strings.Join(titles(of.List.Rows), ";"), strings.Join(first, ";"))
		for j, name := range names {
			same(t, id+" to "+name, slices.Contains(of.Also, name), i != j)
		}
	}
	d.SeePerson("moriondo")
	of := d.TheOneOfHistory()
	same(t, "who had a part", of.List.Rows[2].Who, "Desiderio Pavoni, Luigi Bezzera")
	machine := of.Parts[len(of.Parts)-1]
	same(t, "his machine", machine.Title, "His machine")
	same(t, "its patent", strings.HasPrefix(machine.Words[0], "Although the original patent"), true)
	same(t, "his portrait", of.Pictures[0].Portrait && of.Pictures[0].Caption == "", true)
	same(t, "its credit", strings.HasSuffix(d.Head().Credit, "Portrait: from the family, made public by Richie Bendall, CC0."), true)
	d.SeePerson("kaldi")
	same(t, "Kaldi has no date", d.TheOneOfHistory().List.Title+d.TheOneOfHistory().Date, "The story")
}

// FR-069: what is disputed of a moment stands on the page of each person it names; the pages of the press
// pot say whom its patent names.
func TestADisputedCredit(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Moments.Where(func(m *moments.Moment) bool { return m.Contested != "" }) {
		for _, id := range m.People {
			d.SeePerson(id)
			if told := strings.ToLower(said(d.TheOneOfHistory())); id != "kaldi" && !strings.Contains(told, strings.ToLower(m.Contested)) {
				t.Errorf("the page of %s does not say what is disputed of %s", id, m.ID)
			}
		}
	}
	for _, p := range d.People.All() {
		d.SeePerson(p.ID)
		if of := d.TheOneOfHistory(); p.Contested != "" && !p.Legend && !strings.Contains(said(of), p.Contested[1:]) {
			t.Errorf("the page of %s does not say %q", p.ID, p.Contested)
		}
	}
	pots := d.Moments.Where(func(m *moments.Moment) bool {
		return m.Patent != nil && strings.Contains(m.Title, "press pot")
	})
	same(t, "patents of the press pot", len(pots) > 0, true)
	for _, m := range pots {
		d.SeeMoment(m.ID)
		of := d.TheOneOfHistory()
		facts := of.Parts[len(of.Parts)-1].Facts
		named := slices.ContainsFunc(facts, func(r atlas.Row) bool { return r.Label == "Inventor" && r.Value == m.Patent.Inventor })
		same(t, m.ID+" names its inventor", named, true)
	}
}

// FR-069: words are held of everybody; no sentence stands twice on a page.
func TestTheWordsOfSomebody(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.People.All() {
		d.SeePerson(p.ID)
		same(t, p.ID+" has an article", d.TheOneOfHistory().Article, true)
		seen := map[string]bool{}
		for _, part := range d.TheOneOfHistory().Parts {
			for _, w := range part.Words {
				if seen[w] {
					t.Errorf("%s says %q twice", p.ID, w)
				}
				seen[w] = true
			}
		}
	}
}

// FR-070: the customs stand by country, each with its English name and its own; all of them are there and
// each is reached from the page of its country.
func TestTheCustoms(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeHistory(AllCustoms)
	same(t, "the title", d.Head().Title, "Customs")
	of := d.TheCustoms()
	same(t, "all of them", len(of.Of), 17)
	same(t, "by country", slices.IsSortedFunc(of.Of, func(a, b CustomCard) int { return strings.Compare(a.Where, b.Where) }), true)
	for i, card := range of.Of {
		d.SeeCustomAt(i)
		page := d.TheOneOfHistory()
		same(t, "opened", page.ID, card.ID)
		c := d.Customs.One(card.ID)
		same(t, "its own name", page.Title == c.Native || c.Native == c.Name && page.Title == "", true)
		same(t, card.ID+" by its own name in the list", card.Native == c.Native || c.Native == c.Name && card.Native == "", true)
		same(t, card.ID+" has words", len(page.Parts[0].Words) > 0, true)
		d.SeeHistory(AllCustoms)
		same(t, "looked at", d.TheCustoms().Chosen, i)
	}
	d.SeeCustom(of.Of[0].ID)
	d.Move(1)
	same(t, "the next by country", d.TheOneOfHistory().ID, of.Of[1].ID)
	d.SeeCustom("ethiopia")
	page := d.TheOneOfHistory()
	same(t, "its ways", strings.Join(page.Also, "; "), "Brewer: Jebena; Custom: Oromo coffee food; Ethiopia; The legend of Kaldi and his goats")
	same(t, "its moments", page.List.Title, "Moments in Ethiopia and Eritrea")
}

// FR-009, FR-014: a page of history is found by its names and is mended where what it shows is gone.
func TestHistoryIsFoundAndMended(t *testing.T) {
	t.Parallel()
	d := opened(
		Page{Subject: History, History: HistoryAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "gone"}}},
		Page{Subject: History, History: HistoryAt{View: OnePerson, Person: "gone"}},
		Page{Subject: History, History: HistoryAt{View: OneCustom, Custom: "gone"}},
	)
	for i := range 3 {
		d.Return(i)
		same(t, "mended", d.Page().History.View, ThroughTime)
	}
	found := d.Find("buna")
	same(t, "a custom by its own name", slices.ContainsFunc(found.Rows, func(f atlas.Listed) bool { return f.Name == "Ethiopian coffee ceremony" }), true)
	for view, title := range map[HistoryView]string{TheLegends: "Legends", ChooseASort: "History"} {
		d.SeeHistory(view)
		same(t, "the title", d.Head().Title, title)
		d.Move(1)
		same(t, "a list has no next", d.Page().History.View, view)
	}
	d.First()
	same(t, "back", d.Page().History.View, ThroughTime)
}

// FR-003, FR-004: the page behind a photograph says who made it and under what licence.
func TestBehindAPageOfHistory(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCustom("arabia")
	of := d.TheOneOfHistory()
	same(t, "photographs", len(of.Pictures) > 1, true)
	same(t, "credited together", strings.Count(d.Head().Credit, "Photographs: "), 1)
	about := d.Figures().Body
	same(t, "what it is about", about[0].Text, of.Name)
	d.Keep()
	kept, _ := d.Bookmarks()
	same(t, "what it is kept as", kept[0].Name, of.Name)
	for i, p := range of.Pictures {
		shown := about[len(about)-len(of.Pictures)-2+i].Text // the credit and what the app is not for come after them
		same(t, "it stands with its source", strings.Contains(shown, d.Gallery.One(p.ID).Shows), true)
		if maker := strings.ToLower(d.Gallery.One(p.ID).Picture.Licence); !strings.Contains(strings.ToLower(d.Head().Credit), maker) {
			t.Errorf("%q does not name %q", d.Head().Credit, maker)
		}
	}
}
