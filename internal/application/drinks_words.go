package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/customs"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/things"
)

const (
	// eachItsOwn credits a page of many photographs.
	eachItsOwn = "Words: " + credits.Wikipedia + ". Each photograph is credited on its own page."
	// others stands on the page of every drink with proportions (FR-053).
	others = "The proportions are its source's; others make it otherwise."
	// wordless stands on the page of a drink that no source tells of.
	wordless = "The sources of this app have a photograph of this drink and no words about it."
	// drawnHere credits a drawing of the app's own.
	drawnHere = "Drawing: InkBrew."
)

// The sorts of what a record names.
const (
	refThing  = "thing"
	refCustom = "custom"
)

// lowered is a name within a sentence.
func lowered(name string) string { return strings.ToLower(name[:1]) + name[1:] }

// groupsOf are the groups of the drinks of a subject, in their order.
func (d *Desk) groupsOf(s Subject) []*groups.Group {
	_, on := drinksOf(s)
	return d.Groups.Of(on)
}

// drinksIn are the IDs of the drinks of a subject, group by group.
func (d *Desk) drinksIn(s Subject) (ids []string) {
	for _, g := range d.groupsOf(s) {
		ids = append(ids, g.Members...)
	}
	return ids
}

// listTitle is what the list of one group is called.
func listTitle(s Subject, g *groups.Group) string {
	if s == Hot {
		return "Hot, " + lowered(g.Name)
	}
	return g.Name
}

// linked are the things that a drink's record names.
func (d *Desk) linked(v *things.Thing) (out []*things.Thing) {
	for _, r := range v.See {
		if sort, id := r.Of(); sort == refThing {
			out = append(out, d.Wares.One(id))
		}
	}
	return out
}

// figured are the printed figures of a drink with the words they stand in.
func (d *Desk) figured(v *things.Thing) (out []*things.Printed) {
	for _, id := range v.Figures {
		out = append(out, d.Wares.Printed.One(id))
	}
	return out
}

// behind is what a drink's page has more than words: its recipes, else its proportions; empty for
// neither.
func behind(v *things.Thing) string {
	switch {
	case len(v.Recipes) > 0:
		return atlas.HowMany(len(v.Recipes), "recipe")
	case len(v.Figures) > 0:
		return "proportions"
	}
	return ""
}

// saidOf are the words of a drink with their sources, a shortened sentence first; what is printed with
// its figures stands after them.
func (d *Desk) saidOf(v *things.Thing) (out []cited.Words) {
	if v.Shortened != nil {
		out = append(out, v.Shortened.Words)
	}
	out = append(out, v.Words...)
	for _, a := range v.Also {
		out = append(out, a.Words)
	}
	for _, f := range d.figured(v) {
		out = append(out, cited.Words{Sentences: f.Words, From: f.From})
	}
	for _, c := range d.customOf(v) {
		out = append(out, c.Words...)
	}
	return out
}

// customOf is the custom that tells how a drink is put together, where its page draws that.
func (d *Desk) customOf(v *things.Thing) (out []*customs.Custom) {
	for _, r := range v.See {
		if sort, id := r.Of(); sort == refCustom && len(v.Steps) > 0 {
			out = append(out, d.Customs.One(id))
		}
	}
	return out
}

func (t drinksTopic) one() *things.Thing { return t.Wares.One(t.at().Drink) }

func (t drinksTopic) Heading() string {
	switch t.at().View {
	case DrinksOfAKind:
		return listTitle(t.of, t.Groups.One(t.at().Kind))
	case OneDrink:
		return t.one().Title
	}
	return t.of.String()
}

func (t drinksTopic) Called() string { return t.Heading() }

func (t drinksTopic) Credits() string {
	if t.at().View != OneDrink {
		return eachItsOwn
	}
	return t.TheDrink().Credit
}

func (t drinksTopic) Reading() string {
	if t.at().View != OneDrink {
		return ""
	}
	v := t.one()
	return credits.Article(v.Title, t.saidOf(v))
}

// Step goes round the drinks of the subject, group by group.
func (t drinksTopic) Step(n int) {
	if at := t.at(); at.View == OneDrink {
		all := t.drinksIn(t.of)
		at.Drink = all[(slices.Index(all, at.Drink)+n+len(all))%len(all)]
	}
}

func (t drinksTopic) Matter() (atlas.Thing, bool) {
	if t.at().View != OneDrink {
		return atlas.Thing{}, false
	}
	v := t.one()
	return atlas.Thing{Key: refThing + "/" + v.ID, Name: v.Title, Sort: t.of.String()}, true
}

// Entries are the groups and the drinks, each found by all of its names (FR-014).
func (t drinksTopic) Entries() (all []atlas.Findable[Page]) {
	page := func(at DrinksAt) Page {
		p := Page{Subject: t.of}
		*p.drinksAt(t.of) = at
		return p
	}
	for _, g := range t.groupsOf(t.of) {
		title := listTitle(t.of, g)
		all = append(all, atlas.Findable[Page]{Name: title, Under: atlas.HowMany(len(g.Members), "drink"), Page: page(DrinksAt{View: DrinksOfAKind, Kind: g.ID})})
		for _, id := range g.Members {
			v := t.Wares.One(id)
			all = append(all, atlas.Findable[Page]{Name: v.Title, Under: joined(title, v.Place), Also: append([]string{v.Short, v.Own}, v.Called...), Page: page(DrinksAt{View: OneDrink, Drink: id})})
		}
	}
	return all
}

// Behind says where all of it is from (FR-004).
func (t drinksTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, id := range t.drinksIn(t.of) {
		of = append(of, t.saidOf(t.Wares.One(id))...)
	}
	return t.of.String(), append([]string{
		"The drinks stand in groups by what is in them, each group in the order of the alphabet. The order says nothing of which is better or drunk more.",
		"A cup is drawn only where a source gives proportions. It has straight sides, so that height stands for volume; a layer whose depth the source gives and no amount is drawn as thin as it says. " + others,
	}, credits.Sources(of)...)
}

// photographed credits a photograph on the page where it shows.
func photographed(p *gallery.Photograph) credits.Share {
	return credits.Share{What: "photograph", From: credits.Maker(p.Picture.Maker), Licence: p.Picture.Licence}
}

// refWay is a way to the page a record names, "Custom: " before the name of one.
func (d *Desk) refWay(w atlas.Ways, r told.Ref) atlas.Ways {
	name, prefix := d.RefName(r), ""
	if sort, _ := r.Of(); sort == refCustom {
		prefix = "Custom: "
	}
	return w.To(prefix+name, cmp.Or(prefix, "More: ")+name, func() { d.SeeRef(r) })
}
