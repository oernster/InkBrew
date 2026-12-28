package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/subjects"
)

// cherryLayer is a layer of a cherry from the outside in: its name, what else it is called or where it
// lies and the ID of the subject that tells of it.
type cherryLayer struct{ name, other, of string }

// layers are those that the drawing numbers (FR-034). The skin and the pulp are told of together.
var layers = []cherryLayer{
	{"Skin", "exocarp", "skin"}, {"Pulp", "mesocarp", "skin"}, {"Mucilage", "the sticky layer", "mucilage"},
	{"Parchment", "endocarp", "parchment"}, {"Silver skin", "round each bean", "silverskin"}, {"Bean", "endosperm", "bean"},
}

// CherryLayer is one of them as its button says it.
type CherryLayer struct{ Name, Other string }

// CherryPage is a cherry cut through: its layers by number, a photograph of an opened one, what is told
// of the layers and the ways to the other parts of the plant.
type CherryPage struct {
	Layers         []CherryLayer
	Shown, Caption string // empty for no photograph
	// Beside stands beside the photograph and Under below it.
	Beside, Under string
	Others        []PlantLink
	HasArticle    bool
	Before, After bool
}

// theCut is what the page of the drawing is called.
const theCut = "A cherry cut through"

// The parts of the plant the page takes its words and its photograph from.
const (
	theSkin      = "skin"
	theParchment = "parchment"
	theBean      = "bean"
)

// fromPart is the first sentence of a part of the plant, by its source: of an article where wiki says so,
// else of the first there is. It has no sentence where there is none.
func (d *Desk) fromPart(id string, wiki bool) (out cited.Words) {
	s := d.Subjects.One(id)
	if s == nil {
		return out
	}
	for _, w := range s.Words {
		if len(w.Sentences) > 0 && (!wiki || strings.HasPrefix(w.From.Name, cited.FromWiki)) {
			return cited.Words{Sentences: w.Sentences[:1], From: w.From}
		}
	}
	return out
}

// cherryWords are the words of the page: those under the photograph, then those beside it.
func (d *Desk) cherryWords() (under, beside cited.Words) {
	return d.fromPart(theSkin, false), d.fromPart(theParchment, true)
}

// cherryShown is the ID of the photograph on the page; empty for none.
func (d *Desk) cherryShown() string {
	if s := d.Subjects.One(theBean); s != nil {
		return d.face(s.ID, s.Photographs)
	}
	return ""
}

// TheCherryPage is that page.
func (d *Desk) TheCherryPage() CherryPage {
	under, beside := d.cherryWords()
	of := CherryPage{
		Shown: d.cherryShown(), Under: strings.Join(under.Sentences, " "), Beside: strings.Join(beside.Sentences, " "),
		HasArticle: d.Article() != "", Before: d.nextOfThePlant(-1) != "", After: d.nextOfThePlant(1) != "",
	}
	if of.Shown != "" {
		of.Caption = d.Gallery.One(of.Shown).Shows
	}
	for _, l := range layers {
		of.Layers = append(of.Layers, CherryLayer{l.name, l.other})
	}
	for _, s := range d.Subjects.Of(subjects.Part) {
		if !slices.ContainsFunc(layers, func(l cherryLayer) bool { return l.of == s.ID }) {
			of.Others = append(of.Others, PlantLink{s.Title, plantRef(s)})
		}
	}
	return of
}

// SeeLayer shows what is told of a layer of the cherry, by its place from the outside.
func (d *Desk) SeeLayer(i int) {
	d.SeeSubject(layers[i].of)
	d.page.Plant.Layer = i
}

// untold is said of a part that no source held has a sentence for.
const untold = "No source held here says more of it."

// ofAPart adds which layers of the cherry a part is, if any. The one that was tapped is marked on the
// drawing, else the first of them.
func (d *Desk) ofAPart(s *subjects.Subject, of *PlantTold) {
	for i, l := range layers {
		if l.of != s.ID {
			continue
		}
		of.Facts = append(of.Facts, atlas.Plain(fmt.Sprintf("Layer %d of %d", i+1, len(layers)), l.name+", "+l.other))
		if of.Layer == 0 || i == d.page.Plant.Layer {
			of.Layer = i + 1
		}
	}
	if len(of.Told) == 0 {
		of.Told = []PlantWords{{Sentences: []string{untold}}}
	}
}

// drawsTheCherry says that the page showing has the app's own drawing of a cherry on it.
func (d *Desk) drawsTheCherry() bool {
	switch d.page.Plant.View {
	case TheCherry:
		return true
	case OneOfThePlant:
		of := d.OneOfThePlantPage()
		return of.Layer > 0 && of.Shown == ""
	}
	return false
}
