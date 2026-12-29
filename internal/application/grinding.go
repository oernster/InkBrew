package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/measured"
	"inkbrew/internal/domain/things"
)

// GrindingView is a page of this subject. What is kept has its number, so a new one goes at the end.
type GrindingView int

const (
	AllGrinders GrindingView = iota
	OneGrinder
	MeasuredGrinds
	GrinderCutOpen // which mechanism.go has
	grindingViews
)

// GrindingAt is where the reader is among the grinders. Grinder is the ID of the one last looked
// at, which may be a part of one; CutAt is the one cut open.
type GrindingAt struct {
	View    GrindingView
	Grinder string
	CutAt
}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at GrindingAt) with(from GrindingAt) GrindingAt {
	at.View = from.View
	switch from.View {
	case OneGrinder:
		at.Grinder = from.Grinder
	case GrinderCutOpen:
		at.CutAt = from.CutAt
	}
	return at
}

// measuredGrinds is what the page of them is called and aGrinder the sort of a thing here.
const (
	measuredGrinds = "Measured grinds"
	aGrinder       = "Grinder"
)

// grindingTopic is the desk as this subject uses it.
type grindingTopic struct {
	atlas.Bare
	*Desk
}

func (t grindingTopic) at() *GrindingAt { return &t.page.Grinding }

func (t grindingTopic) Heading() string {
	switch t.at().View {
	case OneGrinder:
		return t.grinder().Title
	case MeasuredGrinds:
		return measuredGrinds
	}
	return Grinding.String()
}

func (t grindingTopic) Called() string { return t.Heading() }

func (t grindingTopic) Basis() string {
	if t.at().View == MeasuredGrinds {
		return measuredHere
	}
	return sourced
}

func (t grindingTopic) Credits() string {
	switch t.at().View {
	case OneGrinder:
		return t.grinderCredit()
	case MeasuredGrinds:
		return measured.GrindStudy.Name + ", " + measured.GrindStudy.Licence + "; its data file, " + measured.GrindFile.Licence + "."
	}
	return "Words: " + credits.Line(t.told()) + ". Photographs: credited on each grinder's page. " + ourDrawings
}

func (t grindingTopic) Mend(p *Page) {
	at := &p.Grinding
	at.Grinder = t.thingOf(at.Grinder, things.Grinder, things.Part)
	at.CutAt = t.mendedCut(at.CutAt, Grinding)
	if at.View < 0 || at.View >= grindingViews || at.View == OneGrinder && at.Grinder == "" || at.View == GrinderCutOpen && at.Mechanism == "" {
		at.View = AllGrinders
	}
}

func (t grindingTopic) Enter() { t.at().View = AllGrinders }
func (t grindingTopic) Lead()  { t.at().View = AllGrinders }

// Step goes round the grinders in the order of the page that shows them all.
func (t grindingTopic) Step(n int) {
	if t.at().View != OneGrinder {
		return
	}
	all := t.grinders()
	here := slices.Index(all, t.grinder())
	t.at().Grinder = all[(here+n+len(all))%len(all)].ID
}

func (t grindingTopic) Reading() string {
	if t.at().View != OneGrinder {
		return ""
	}
	v := t.grinder()
	return credits.Article(v.Title, ofThing(v))
}

func (t grindingTopic) Matter() (atlas.Thing, bool) {
	if t.at().View != OneGrinder {
		return atlas.Thing{}, false
	}
	v := t.grinder()
	return atlas.Thing{Key: "grinder/" + v.ID, Name: v.Title, Sort: aGrinder}, true
}

func (t grindingTopic) Entries() []atlas.Findable[Page] {
	under := Grinding.String()
	out := []atlas.Findable[Page]{{Name: measuredGrinds, Under: under, Page: Page{Subject: Grinding, Grinding: GrindingAt{View: MeasuredGrinds}}}}
	for _, v := range t.grinders() {
		out = append(out, atlas.Findable[Page]{
			Name: v.Title, Under: under, Also: slices.Concat(v.Called, []string{v.Named()}),
			Page: Page{Subject: Grinding, Grinding: GrindingAt{View: OneGrinder, Grinder: v.ID}},
		})
	}
	return append(out, t.mechanismEntries(Grinding)...)
}

// grinders are all of them as the page that shows them has them: by hand, by motor, then the parts.
func (d *Desk) grinders() (out []*things.Thing) {
	for _, g := range d.Groups.Of(groups.Grinding) {
		for _, id := range g.Members {
			out = append(out, d.Wares.One(id))
		}
	}
	return append(out, d.Wares.Of(things.Part)...)
}

// grinder is the one whose page shows.
func (d *Desk) grinder() *things.Thing { return d.Wares.One(d.page.Grinding.Grinder) }

// told are the words of every grinder.
func (d *Desk) told() (out []cited.Words) {
	for _, v := range d.grinders() {
		out = append(out, ofThing(v)...)
	}
	return out
}

// GrinderTile is a grinder on the page that shows them all. Short is its name where there is little
// room. Photograph is empty for one that has none, which is drawn instead.
type GrinderTile struct{ ID, Name, Short, Photograph string }

// shortTiles are those the tiles have room for where the whole name has none.
var shortTiles = map[string]string{"mortar": "Mortar", "turkishmill": "Turkish mill", "handgrinder": "Hand grinder"}

func (d *Desk) grinderTile(v *things.Thing) GrinderTile {
	return GrinderTile{ID: v.ID, Name: v.Title, Short: cmp.Or(shortTiles[v.ID], v.Title), Photograph: d.photographOf(v)}
}

// photographOf is the ID of the first photograph of a thing; empty for none.
func (d *Desk) photographOf(v *things.Thing) string {
	for _, p := range d.Gallery.Held(v.Photographs) {
		return p.ID
	}
	return ""
}

// GrinderGroup is the grinders worked in one way.
type GrinderGroup struct {
	Name  string
	Tiles []GrinderTile
}

// GrindingPage is the page the subject opens on: the grinders in their groups, then the burrs with
// what is said of them (FR-040).
type GrindingPage struct {
	Groups []GrinderGroup
	Burrs  GrinderTile
	Says   string
}

// burrs is the ID of what grinds in most grinders: the part and its drawing cut open.
const burrs = "burrs"

// TheGrinding is that page.
func (d *Desk) TheGrinding() GrindingPage {
	of := GrindingPage{Burrs: d.grinderTile(d.Wares.One(burrs)), Says: d.burrsSay()}
	for _, g := range d.Groups.Of(groups.Grinding) {
		group := GrinderGroup{Name: g.Name}
		for _, id := range g.Members {
			group.Tiles = append(group.Tiles, d.grinderTile(d.Wares.One(id)))
		}
		of.Groups = append(of.Groups, group)
	}
	return of
}

// burrsSay is how the burrs set the size of the grind, in the words of their source.
func (d *Desk) burrsSay() string { return d.Wares.One(burrs).Words[0].Sentences[0] }

// SeeGrinder shows the grinder in a place of a group, SeeBurrs the burrs.
func (d *Desk) SeeGrinder(group, at int) {
	d.SeeThing(d.Groups.Of(groups.Grinding)[group].Members[at])
}

func (d *Desk) SeeBurrs() { d.SeeThing(burrs) }

// SeeBurrsAtWork shows the burrs cut open.
func (d *Desk) SeeBurrsAtWork() { d.SeeMechanism(burrs) }
