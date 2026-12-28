package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/customs"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/things"
)

// customMoments is how many moments stand on a custom's page.
const customMoments = 5

// customsByCountry are the customs by whose they are, then by name (FR-070).
func (d *Desk) customsByCountry() []*customs.Custom {
	all := d.Customs.Where(func(*customs.Custom) bool { return true })
	slices.SortStableFunc(all, func(a, b *customs.Custom) int {
		return cmp.Or(cmp.Compare(a.Where, b.Where), cmp.Compare(a.Name, b.Name))
	})
	return all
}

// CustomCard is a custom in the list. Native is its own name, empty where that is the English one.
type CustomCard struct{ ID, Where, Name, Native, Shown string }

// CustomsPage is the customs by country (FR-070). Chosen is the place of the one last looked at.
type CustomsPage struct {
	Of     []CustomCard
	Chosen int
}

// TheCustoms is that page.
func (d *Desk) TheCustoms() (page CustomsPage) {
	for i, c := range d.customsByCountry() {
		if c.ID == d.page.History.Custom {
			page.Chosen = i
		}
		card := CustomCard{ID: c.ID, Where: c.Where, Name: c.Name, Native: ownName(c)}
		if shown := d.Gallery.Held(c.Photographs); len(shown) > 0 {
			card.Shown = shown[0].ID
		}
		page.Of = append(page.Of, card)
	}
	return page
}

// SeeCustomAt opens the page of the one in place i of that list.
func (d *Desk) SeeCustomAt(i int) { d.SeeCustom(d.customsByCountry()[i].ID) }

// ownName is what a custom is called where it is from; empty where its name in English is the same.
func ownName(c *customs.Custom) string {
	if c.Native == c.Name {
		return ""
	}
	return c.Native
}

// customPage is a custom's page (FR-070). What it is made with or drinks has its words there too, where
// there is room.
func (d *Desk) customPage(c *customs.Custom) HistoryOne {
	in := d.Moments.Events.Where(func(m *moments.Moment) bool {
		return slices.ContainsFunc(m.Countries, func(id string) bool { return slices.Contains(c.Countries, id) })
	})
	page := HistoryOne{
		ID: c.ID, Name: c.Name, Title: ownName(c), Under: c.Where, Also: d.customWays(c).Names(), told: allWords(c.Words, c.Also),
		Parts: append([]HistoryPart{partOf("", c.Words)}, asideParts(c.Also)...),
	}
	if len(in) > 0 {
		page.List = d.momentsListed("Moments in "+c.Where, in[:min(customMoments, len(in))], len(in))
	}
	for _, r := range c.See {
		if sort, id := r.Of(); sort == "thing" && d.Wares.One(id) != nil {
			v := d.Wares.One(id)
			page = page.withWords(HistoryPart{Title: v.Title, More: true}, v.Words)
		}
	}
	return page.finished("Custom", "photograph", d.Gallery.Held(c.Photographs), nil)
}

// thingSort is the word for what a thing is before its name on a button.
func thingSort(v *things.Thing) string {
	if v.Drink {
		return "Drink"
	}
	return text.Capital(string(v.Sort))
}

// customWays are what a custom's record names, the other customs of its countries, those countries and
// the legends told of them.
func (d *Desk) customWays(c *customs.Custom) (ways atlas.Ways) {
	for _, r := range c.See {
		name := d.RefName(r)
		if sort, id := r.Of(); sort == "thing" {
			name = thingSort(d.Wares.One(id)) + ": " + name
		}
		ways = ways.To(name, name, func() { d.SeeRef(r) })
	}
	ways = d.toCountries(d.toCustoms(ways, c.Countries, c.ID), c.Countries)
	for _, m := range d.legends() {
		if slices.ContainsFunc(m.Countries, func(id string) bool { return slices.Contains(c.Countries, id) }) {
			ways = ways.To(m.Title, m.Title, func() { d.SeeMoment(m.ID) })
		}
	}
	return ways
}
