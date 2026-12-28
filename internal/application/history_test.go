package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/moments"
)

// FR-066: the moments stand in order under a line for each part of the world; Africa has one of its own.
// No legend is on a line or in the list.
func TestTheLinesOfTime(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(History)
	of := d.TheHistory()
	same(t, "the first line", of.Lines[0].Name, "Africa")
	same(t, "what the last but one is called", of.Lines[5].Name, "North and Central America, Caribbean")
	on, listed := 0, 0
	for i, l := range of.Lines {
		on += len(l.Years)
		here := 0
		for _, r := range of.Rows {
			if r.Line == i {
				here++
			}
		}
		same(t, "listed of "+l.Name, here, len(l.Years))
		listed += here
	}
	same(t, "on the lines", on, len(d.Moments.Dated()))
	same(t, "listed", listed, len(d.Moments.Dated()))
	same(t, "legends", of.Legends, len(d.Moments.All())-len(d.Moments.Dated()))
	same(t, "in order", slices.IsSortedFunc(of.Rows, func(a, b atlas.Happened) int { return a.Year - b.Year }), true)
	for _, r := range of.Rows {
		m := d.Moments.All()[r.At]
		if m.Legend || r.Date != m.Date || r.Sort != m.Sort || r.Place != m.Place {
			t.Errorf("%s stands as %v", m.ID, r)
		}
	}
}

// FR-066: the list may be of one part of the world or of one sort; a choice says how many it has.
func TestWhatIsListed(t *testing.T) {
	t.Parallel()
	const africa, land = 0, "Land"
	d := opened()
	d.Show(History)
	d.ListPlace(africa)
	same(t, "the place", d.TheHistory().Place, "Africa")
	same(t, "of Africa", len(d.TheHistory().Rows), len(d.TheHistory().Lines[africa].Years))
	d.SeeHistory(ChooseAPlace)
	same(t, "the choice that is on", d.TheHistoryChoices().Of[africa+1].On, true)
	d.SeeHistory(ChooseASort)
	choices := d.TheHistoryChoices()
	same(t, "its title", choices.Title, "Moments by sort")
	at := slices.IndexFunc(choices.Of, func(o atlas.Option) bool { return o.Name == land })
	d.ChooseHistory(at)
	same(t, "of land", len(d.TheHistory().Rows), choices.Of[at].Count)
	same(t, "the sort", d.TheHistory().Sort, moments.Land)
	d.ListPlace(africa)
	same(t, "a line after a sort", d.TheHistory().Place+d.TheHistory().Sort, "Africa")
	d.ListPlace(africa)
	same(t, "a line once more", d.TheHistory().Place, "")
	d.SeeHistory(ChooseASort)
	d.ChooseHistory(0)
	same(t, "all of them", len(d.TheHistory().Rows), len(d.Moments.Dated()))
}

// FR-066: the list keeps its place at a moment, also where that is not listed any more.
func TestTheListStaysAtAMoment(t *testing.T) {
	t.Parallel()
	const europe = 3
	d := opened()
	d.SeeMoment("slavery-abolished-in-brazil")
	d.SeeHistory(ThroughTime)
	of := d.TheHistory()
	same(t, "the one looked at", of.Rows[of.Chosen].Label, "Slavery abolished in Brazil")
	d.ListPlace(europe)
	of = d.TheHistory()
	same(t, "the next in Europe", of.Rows[of.Chosen].Year >= 1888 && of.Rows[of.Chosen-1].Year <= 1888, true)
	last := len(d.Moments.All()) - 1
	d.StayAt(last)
	d.ListPlace(europe)
	d.ListPlace(europe + 3)
	of = d.TheHistory()
	same(t, "past the last of a line", of.Chosen, len(of.Rows)-1)
}

// FR-066, FR-067: a legend carries its word and says where it is told; beside it stand the other legends
// with no date.
func TestALegend(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMoment("the-legend-of-kaldi-and-his-goats")
	same(t, "the title", d.Head().Title, "A legend")
	of := d.TheOneOfHistory()
	same(t, "the word", of.Legend, true)
	same(t, "the date", of.Date, "Told since 1671")
	same(t, "the first part", of.Parts[0].Title, "The story")
	for _, p := range of.Parts {
		same(t, "a dispute told twice", p.Title == "Not settled", false)
	}
	same(t, "the list", of.List.Title, "The other legends")
	for _, r := range of.List.Rows {
		same(t, "the date of "+r.Label, r.Date+r.Sort, "")
	}
	legends := d.AllLegends()
	same(t, "the one looked at", legends.Of[legends.Chosen].Name, of.Name)
	for _, l := range legends.Of {
		same(t, l.Name+" is told", strings.HasPrefix(l.Told, "Told "), true)
	}
	seen := []string{of.ID}
	for range legends.Of {
		d.Move(1)
		same(t, "the date of a legend", strings.HasPrefix(d.TheOneOfHistory().Date, "Told "), true)
		seen = append(seen, d.TheOneOfHistory().ID)
		same(t, "the next is a legend", d.TheOneOfHistory().Legend, true)
	}
	same(t, "round again", seen[len(seen)-1], of.ID)
}

// FR-067: a moment has its date as the source writes it, its sort, its place, its words and their source.
// The day a patent was filed stands apart from the day it was granted; a day that is not given is said not to be.
func TestAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMoment("moriondos-steam-machine")
	of := d.TheOneOfHistory()
	same(t, "the title", d.Head().Title, "Patent granted")
	same(t, "the date", of.Date, "16 May 1884")
	same(t, "the sort and the place", of.Under, "Patent granted, Turin, Italy")
	same(t, "its source", strings.HasPrefix(of.Parts[0].From, "Wikipedia: "), true)
	same(t, "to the one it names", slices.Contains(of.Also, "Angelo Moriondo"), true)
	for _, m := range d.Moments.All() {
		d.SeeMoment(m.ID)
		page := d.TheOneOfHistory()
		if m.Patent == nil {
			continue
		}
		facts := map[string]string{}
		for _, f := range page.Parts[len(page.Parts)-1].Facts {
			facts[f.Label] = f.Value
		}
		for label, want := range map[string]string{"Filed": m.Patent.Filed, "Granted": m.Patent.Granted, "Inventor": m.Patent.Inventor} {
			if want == "" {
				want = NotGiven
			}
			same(t, m.ID+", "+label, facts[label], want)
		}
	}
}

// FR-067, FR-021: every way on from a page of history opens another page, no two the same one.
func TestTheWaysOnFromHistory(t *testing.T) {
	t.Parallel()
	d := opened()
	goes := func(id string, see func(string)) {
		see(id)
		here, seen := d.Page(), map[Page]string{}
		for i, name := range d.TheOneOfHistory().Also {
			see(id)
			if d.FollowHistory(i); d.Page() == here {
				t.Errorf("%s: %s leads nowhere", id, name)
			}
			if was := seen[d.Page()]; was != "" {
				t.Errorf("%s: %s leads where %s does", id, name, was)
			}
			seen[d.Page()] = name
		}
	}
	for _, m := range d.Moments.All() {
		goes(m.ID, d.SeeMoment)
	}
	for _, p := range d.People.All() {
		goes(p.ID, d.SeePerson)
	}
	for _, c := range d.Customs.All() {
		goes(c.ID, d.SeeCustom)
	}
}

// FR-067: the moments beside one are those after it in its country, before the last the ones it follows;
// a page with no room leaves out the farthest.
func TestTheMomentsBesideOne(t *testing.T) {
	t.Parallel()
	d := opened()
	in := slices.DeleteFunc(d.Moments.In("ET"), func(m *moments.Moment) bool { return m.Legend })
	d.SeeMoment(in[0].ID)
	later := d.TheOneOfHistory().List
	same(t, "the title", later.Title, "Ethiopia, later")
	same(t, "the next", later.Rows[0].Label, in[1].Title)
	same(t, "less of them", later.Less().Rows[0].Label, in[1].Title)
	d.SeeMoment(in[len(in)-1].ID)
	earlier := d.TheOneOfHistory().List
	same(t, "the title of the last", earlier.Title, "Ethiopia, earlier")
	same(t, "less of those", earlier.Less().Rows[len(earlier.Rows)-2].Label, in[len(in)-2].Title)
}

// FR-068: slavery, forced labour and land are sorts of their own; the page of one has the moments of its
// sort beside it and leads to the list of each.
func TestWhatIsToldPlainly(t *testing.T) {
	t.Parallel()
	for sort, title := range map[string]string{moments.Slavery: "Coffee and slavery", moments.ForcedLabour: "Coffee and forced labour", moments.Land: "Coffee and land"} {
		d := opened()
		of := d.Moments.Where(func(m *moments.Moment) bool { return m.Sort == sort })
		d.SeeMoment(of[0].ID)
		same(t, "the title", d.Head().Title, title)
		page := d.TheOneOfHistory()
		at := slices.Index(page.Also, "All moments of "+sort)
		if at < 0 {
			t.Fatalf("%s leads to %v", sort, page.Also)
		}
		d.FollowHistory(at)
		same(t, "listed", len(d.TheHistory().Rows), len(of))
		same(t, "of the sort", d.TheHistory().Sort, sort)
	}
	d := opened()
	d.SeeMoment("coffee-spreads-in-the-para-ba-valley-on-slave-labour")
	page := d.TheOneOfHistory()
	same(t, "beside it", strings.Join(titles(page.List.Rows), "; "), "The Atlantic slave trade to Brazil outlawed; Brazil frees children born to enslaved mothers; Slavery abolished in Brazil")
	same(t, "its country", page.Also[0], "Brazil")
	var shown []string
	for _, p := range page.Pictures {
		shown = append(shown, p.Caption)
	}
	same(t, "its photographs", strings.Join(shown, "; "), "Enslaved people on a coffee plantation, Brazil, about 1885; Enslaved people picking coffee, Paraíba Valley, 1883")
	same(t, "their credit", strings.HasSuffix(d.Head().Credit, "Photographs: Marc Ferrez, public domain."), true)
	same(t, "all that is told", len(page.Parts[0].Words), 4)
	same(t, "word for word", page.Parts[0].Words[1], "The plantations followed the pattern of the great American Plantations \u2013 vast monocultural estates using slave labor.")
	d.FollowHistory(slices.Index(page.Also, "Land"))
	same(t, "to another sort", d.TheHistory().Sort, moments.Land)
}

// FR-066, FR-005: the arrows of a moment go to the one before and after it by date; a list opens one by its
// place among all the moments.
func TestFromMomentToMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeHistory(ThroughTime)
	rows := d.TheHistory().Rows
	d.SeeMomentAt(rows[0].At)
	same(t, "the first", d.TheOneOfHistory().Name, rows[0].Label)
	d.Move(1)
	same(t, "the next", d.TheOneOfHistory().Name, rows[1].Label)
	d.Move(-1)
	d.Move(-1)
	same(t, "round to the last", d.TheOneOfHistory().Name, rows[len(rows)-1].Label)
}

// Every moment has something told of it or a patent; one of a country that is not known has no list (NFR-DATA).
func TestAMomentWithNoWords(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Moments.All() {
		same(t, m.ID+" is told", len(m.Words)+len(m.Also) > 0 || m.Patent != nil, true)
		if d.SeeMoment(m.ID); len(m.Countries) == 0 && !m.Legend {
			same(t, m.ID, len(d.TheOneOfHistory().List.Rows), 0)
		}
	}
}
