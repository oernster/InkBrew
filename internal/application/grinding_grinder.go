package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/things"
)

// ourDrawings credits what the app draws itself.
const ourDrawings = "Drawings: InkBrew."

// GrinderPage is one grinder or a part of one. Burrs says that it grinds between burrs, whose drawing
// then stands on the page with what Says tells of them; Cut is the drawing of one that grinds in
// another way. Work is the button to the drawing's own page, See the pages it leads to.
type GrinderPage struct {
	ID, Name, Photograph string
	Rows                 []atlas.Row
	Words                []Passage
	Burrs                bool
	Says                 string
	Cut                  *cutaway.Stage
	Key                  []*mechanisms.Role
	With                 *mechanisms.List
	NotToScale           string
	Work                 string
	See                  []string
	Article              bool
}

// What the pages of the grinders say of their drawings.
const (
	noOnesGrinder = "Not to scale and of no one maker's grinder."
	burrsWork     = "How burrs work"
	cutOpen       = "Cut open"
)

// TheGrinder is that page.
func (d *Desk) TheGrinder() GrinderPage {
	v := d.grinder()
	of := GrinderPage{ID: v.ID, Name: v.Title, Photograph: d.photographOf(v), Rows: d.grinderRows(v), NotToScale: noOnesGrinder, With: d.Mechanisms, Article: d.Article() != ""}
	for _, w := range v.Words {
		for _, s := range w.Sentences {
			of.Words = append(of.Words, Passage{Words: s})
		}
	}
	for _, a := range v.Also {
		of.Words = append(of.Words, Passage{a.Label, strings.Join(a.Words.Sentences, " ")})
	}
	switch m := d.Mechanisms.One(v.Mechanism); {
	case m == nil:
	case m.ID == burrs:
		of.Burrs, of.Work = true, burrsWork
		if v.ID != burrs {
			of.Says = d.burrsSay()
		}
	default:
		of.Cut, of.Key, of.Work = &d.Mechanisms.Drawn(m.ID)[0], d.Mechanisms.KeyTo(m, 0), cutOpen
	}
	for _, r := range d.leads(v) {
		of.See = append(of.See, d.RefName(r))
	}
	return of
}

// grinderRows are what is known of a grinder in a few words. What no source gives is said to be
// not known (FR-005).
func (d *Desk) grinderRows(v *things.Thing) []atlas.Row {
	group := "A part of a grinder"
	if g := d.Groups.With(groups.Grinding, v.ID); g != nil {
		group = g.Name
	}
	when := strings.Join(slices.DeleteFunc([]string{v.Place, v.Date}, func(s string) bool { return s == "" }), ", ")
	rows := []atlas.Row{{Label: "Group", Value: group}, {Label: "Place and date", Value: cmp.Or(when, NotKnown)}}
	for _, f := range v.Facts {
		rows = append(rows, atlas.Row{Label: f.Name, Value: f.Value, Note: f.Note})
	}
	return rows
}

// leads are the pages a thing names that there are.
func (d *Desk) leads(v *things.Thing) []told.Ref {
	return slices.DeleteFunc(slices.Clone(v.See), func(r told.Ref) bool { return d.RefName(r) == "" })
}

// FollowGrinder shows the page in a place among those the grinder showing leads to.
func (d *Desk) FollowGrinder(at int) { d.SeeRef(d.leads(d.grinder())[at]) }

// CutTheGrinderOpen shows how the grinder showing works.
func (d *Desk) CutTheGrinderOpen() { d.SeeMechanism(d.grinder().Mechanism) }

// grinderCredit names whoever wrote, drew and photographed what the page of a grinder shows.
func (d *Desk) grinderCredit() string {
	v := d.grinder()
	words := ofThing(v)
	photograph := d.photographOf(v)
	if v.Mechanism == burrs {
		words = append(words, d.Wares.One(burrs).Words[0])
	}
	var out []string
	if len(words) > 0 {
		out = append(out, "Words: "+credits.Line(words)+".")
	}
	if photograph == "" || v.Mechanism != "" {
		out = append(out, "Drawing: InkBrew.")
	}
	if photograph != "" {
		out = append(out, credits.Picture("Photograph", &d.Gallery.One(photograph).Picture))
	}
	return strings.Join(out, " ")
}
