package application

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/subjects"
)

// PlantWords are whole sentences of a source, under a Label where they would not say on their own what
// they speak of. From names the source where another one says something else (FR-033). Those that Must
// stand are never left out for want of room.
type PlantWords struct {
	Label, From string
	Sentences   []string
	Must        bool
	// Shows are the places of the sentences the page has, the weightiest first; none for all that have room.
	Shows []int
}

// Weightiest are the n sentences that weigh most, in their order.
func (w PlantWords) Weightiest(n int) (out []string) {
	for _, i := range slices.Sorted(slices.Values(w.Shows[:n])) {
		out = append(out, w.Sentences[i])
	}
	return out
}

// PlantTold is a page of one subject of its own words: a variety, a part, a pest, how the plant grows
// or how caffeine is taken out of a bean. Shown is the ID of its photograph, empty for none; Caption is
// what is on it where no fact says so.
type PlantTold struct {
	Shown, Caption string
	// Layer is the number of the layer of a cherry it is, 0 for none, which is drawn where no
	// photograph is held.
	Layer int
	Facts []atlas.Row
	Told  []PlantWords
	// Kin are what comes from it, Story its moments and See its other ways on.
	Kin, Story, See []PlantLink
	Species         PlantLink // of a variety; empty for none
	HasArticle      bool
	InList          bool // it is one of a list, which is a step back
	Before, After   bool
}

// inThePhotograph is the fact that says what a photograph shows.
const inThePhotograph = "In the photograph"

// sentencesOf are all of some words, in their order.
func sentencesOf(some []cited.Words) (out []string) {
	for _, w := range some {
		out = append(out, w.Sentences...)
	}
	return out
}

// toldWords are the words of a record as a page shows them: its sentences, those with labels of their
// own, then what its sources do not agree on, each with its source.
func toldWords(words []cited.Words, also, differ []told.Aside) (out []PlantWords) {
	if all := sentencesOf(words); len(all) > 0 {
		out = append(out, PlantWords{Sentences: all})
	}
	for _, a := range also {
		out = append(out, PlantWords{Label: a.Label, Sentences: a.Words.Sentences})
	}
	for i, a := range differ {
		w := PlantWords{Label: a.Label, From: credits.Source(a.Words.From, "paper"), Sentences: a.Words.Sentences, Must: true}
		if i > 0 && differ[i-1].Label == a.Label {
			w.Label = "" // it stands over both
		}
		out = append(out, w)
	}
	return out
}

// toldOfThe is the page of a subject.
func (d *Desk) toldOfThe(s *subjects.Subject) PlantTold {
	of := PlantTold{
		Shown: d.face(s.ID, s.Photographs), Facts: factsOf(s), Told: toldWords(s.Words, s.Also, s.Differ),
		HasArticle: credits.Article(s.Title, ofSubject(s)) != "",
	}
	if len(s.Shows) > 0 {
		of.Told[0].Shows = s.Shows
	}
	if of.Shown != "" && !slices.ContainsFunc(of.Facts, func(r atlas.Row) bool { return r.Label == inThePhotograph }) {
		of.Caption = d.Gallery.One(of.Shown).Shows
	}
	for _, id := range s.Moments {
		if ref := told.Ref("moment/" + id); !slices.Contains(s.See, ref) && d.RefName(ref) != "" {
			of.Story = append(of.Story, d.linkTo(ref))
		}
	}
	for _, ref := range s.See {
		if d.RefName(ref) != "" {
			of.See = append(of.See, d.linkTo(ref))
		}
	}
	return of
}

// linkTo is a way to the page a record names; a moment has its date before it.
func (d *Desk) linkTo(ref told.Ref) PlantLink {
	name := d.RefName(ref)
	if sort, id := ref.Of(); sort == "moment" {
		name = dated(d.Moments.One(id)) + ": " + name
	}
	return PlantLink{name, ref}
}

// twoYears are two of them with a sign between, of which the second may be short.
var twoYears = regexp.MustCompile(`^(\d\d)(\d\d)-(\d\d)?(\d\d)$`)

// dated is the date of a moment as its source writes it, in words where that has a sign for "to".
func dated(m *moments.Moment) string {
	if y := twoYears.FindStringSubmatch(m.Date); y != nil {
		return y[1] + y[2] + " to " + cmp.Or(y[3], y[1]) + y[4]
	}
	return text.Capital(m.Date)
}

// OneOfThePlantPage is the page of the subject showing.
func (d *Desk) OneOfThePlantPage() PlantTold {
	s := d.Subjects.One(d.page.Plant.Told)
	of := d.toldOfThe(s)
	of.Before, of.After = d.nextOfThePlant(-1) != "", d.nextOfThePlant(1) != ""
	of.InList = s.Sort != subjects.Plant
	switch s.Sort {
	case subjects.Variety:
		d.ofAVariety(s, &of)
	case subjects.Part:
		d.ofAPart(s, &of)
	}
	return of
}

// ofAVariety adds its species or its parents, the varieties that come from it and the way to those it
// comes from (FR-032).
func (d *Desk) ofAVariety(s *subjects.Subject, of *PlantTold) {
	const speciesFact, parentsFact = "Species", "Parents"
	named := ""
	for _, f := range s.Facts {
		if f.Name == speciesFact {
			named = f.Value
		}
	}
	for _, v := range d.Species.All() {
		if v.Name == named || v.Trade != "" && v.Trade == s.Parents {
			of.Species = PlantLink{v.Name, "species/" + told.Ref(v.ID)}
		}
	}
	if named == "" {
		row := atlas.Plain(parentsFact, cmp.Or(strings.TrimPrefix(s.Parents, "from "), NotKnown))
		if of.Species.Name != "" {
			row = atlas.Plain(speciesFact, of.Species.Name)
		}
		of.Facts = append([]atlas.Row{row}, of.Facts...)
	}
	all := d.Subjects.Of(subjects.Variety)
	for _, v := range all {
		if slices.Contains(s.Children, v.ID) || len(s.Children) == 0 && slices.ContainsFunc(parentsOf(v), func(p string) bool { return goesBy(s, p) }) {
			of.Kin = append(of.Kin, PlantLink{v.Title, plantRef(v)})
		}
		if link := (PlantLink{v.Title, plantRef(v)}); slices.ContainsFunc(parentsOf(s), func(p string) bool { return goesBy(v, p) }) && !slices.Contains(of.See, link) {
			of.See = append(of.See, link)
		}
	}
}

// goesBy says that a variety is called so where another one's parents are named, which may be the first
// word of its name alone.
func goesBy(v *subjects.Subject, name string) bool {
	return v.Title == name || strings.HasPrefix(v.Title, name+" ")
}

// plantCredit names the sources of the words of a page with their licences and the maker of its
// photograph, if any; before is what else it is made of.
func plantCredit(before string, words []cited.Words, shown *gallery.Photograph) string {
	out := before
	words = slices.DeleteFunc(slices.Clone(words), func(w cited.Words) bool { return len(w.Sentences) == 0 })
	if len(words) > 0 {
		out += " Words: " + credits.Line(inShort(words)) + "."
	}
	if shown != nil {
		out += " " + credits.Picture("Photograph", &shown.Picture)
	}
	return cmp.Or(strings.TrimSpace(out), unsourced)
}

// How the name of a paper ends with its journal and year or starts with its authors: that much names it
// in a line of credits. About these figures has all of it.
var (
	journal = regexp.MustCompile(`, ([^,]+ \d{4})$`)
	authors = regexp.MustCompile(`^(.+? and others), `)
)

// inShort is some words with the names of their papers as a line of credits has them.
func inShort(some []cited.Words) []cited.Words {
	out := slices.Clone(some)
	for i := range out {
		name := &out[i].From.Name
		for _, part := range []*regexp.Regexp{journal, authors} {
			if found := part.FindStringSubmatch(*name); found != nil && !strings.HasPrefix(*name, cited.FromWiki) {
				*name, out[i].From.Address = found[1], "" // by which it would be a number
				break
			}
		}
	}
	return out
}

// countOf is how many things there are of a name in words of the app's own.
func countOf(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}
