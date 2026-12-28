package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
)

// FR-062: water, carbon dioxide and the two solvents each have a sentence of a source; what is left is as
// two tables print it; such coffee is never called free of caffeine.
func TestTakingItOut(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCaffeine(TakingItOut)
	of := d.TheDecaf()
	for i, want := range []struct{ name, formulas, begins, id string }{
		{"Water", "H₂O", "Green coffee extract is", "decaf-water"}, {"Carbon dioxide", "CO₂", "Caffeine dissolves into the CO", "decaf-carbon-dioxide"},
		{"Ethyl acetate and dichloromethane", "C₄H₈O₂ CH₂Cl₂", "", "decaf-solvents"},
	} {
		p := of.Processes[i]
		var formulas []string
		for _, s := range p.Solvents {
			formulas = append(formulas, s.Formula)
		}
		same(t, "the process", p.Name, want.name)
		same(t, "what it is done with", strings.Join(formulas, " "), want.formulas)
		same(t, "its words", strings.HasPrefix(p.Told, want.begins), true)
		same(t, "its page", string(p.To), "subject/"+want.id)
		whole := false
		for _, w := range d.Subjects.One(want.id).Words {
			for _, s := range w.Sentences {
				whole = whole || strings.HasPrefix(p.Told, s)
			}
		}
		same(t, "a whole sentence of its source", whole, true)
	}
	same(t, "the solvents are named", strings.Contains(of.Processes[2].Told, "ethyl acetate") && strings.Contains(of.Processes[2].Told, "dichloromethane"), true)
	same(t, "two tables", len(of.Left), 2)
	same(t, "what is left", [2]DecafLeft(of.Left), [2]DecafLeft{
		{Table: "Food table of the United States", Regular: DecafValue{Printed: "3142", Value: 3142}, Less: DecafValue{Printed: "122", Value: 122}},
		{Table: "Food table of Australia", Regular: DecafValue{Printed: "3488", Value: 3488}, Less: DecafValue{Printed: "160", Value: 160}},
	})
	same(t, "never none", strings.HasPrefix(of.Never, "Decaffeinated coffee is not free of caffeine."), true)
	same(t, "the study", strings.HasPrefix(of.Study, "A controlled study in 2006"), true)
	same(t, "the first of them", of.First, PlantLink{Name: "The first process", To: "subject/decaf-first"})
	h := d.Head()
	same(t, "its title", h.Title+", "+h.Kind+": "+h.Notes, "Decaffeination, Sources: ")
	same(t, "its credit", strings.HasSuffix(h.Credit, " Values: USDA; AFCD, CC BY 4.0."), true)
	same(t, "no article", d.Article(), "")
}

// FR-062, FR-009: each way has its page, the arrows go through them all and stop at the ends; the list is the
// page of the processes, whose own is that of the subject.
func TestOneWayOfTakingItOut(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Subjects.Of(subjects.Decaffeination)
	d.SeeSubject(all[0].ID)
	d.Move(-1)
	for i, s := range all {
		h, of := d.Head(), d.OneWayOutPage()
		same(t, "its title", h.Title, s.Title)
		same(t, "its notes", h.Notes != "" && h.Kind == "Sources", true)
		same(t, "its arrows", of.Before == (i > 0) && of.After == (i < len(all)-1), true)
		same(t, "words", len(of.Told) > 0, true)
		same(t, "every other one", slices.ContainsFunc(of.See, func(l PlantLink) bool { return l.Name == s.Title }) || len(of.See) < len(all)-1, false)
		same(t, "its article", d.Article() != "", of.HasArticle)
		d.Move(1)
	}
	same(t, "the last", d.Page().Caffeine.Way, all[len(all)-1].ID)
	same(t, "a bookmark", d.Keep() != "", true)
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, all[len(all)-1].Title)
	d.First()
	same(t, "the list", d.Page().Caffeine.View, TakingItOut)
	d.Move(1)
	same(t, "no arrows there", d.Page().Caffeine.View, TakingItOut)
	d.First()
	same(t, "the subject", d.Page().Caffeine.View, TheCaffeine)
}

// FR-014, FR-004: they are found by name; About these figures names what they are made of.
func TestDecaffeinationIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	found := false
	for _, r := range d.Find("decaffeination").Rows {
		d.Look(r.At)
		found = found || d.Page().Caffeine.View == TakingItOut
	}
	same(t, "found", found, true)
	d.SeeCaffeine(TakingItOut)
	var all []string
	for _, p := range d.Figures().Body {
		all = append(all, p.Text)
	}
	said := strings.Join(all, " ")
	for _, s := range d.Subjects.Of(subjects.Decaffeination) {
		for _, w := range s.Words {
			same(t, "the source "+w.From.Name, strings.Contains(said, strings.TrimPrefix(w.From.Name, cited.FromWiki)), true)
		}
	}
}

// FR-020: where a record is not there its place is empty: no words are made up.
func TestDecaffeinationWithoutWords(t *testing.T) {
	t.Parallel()
	first := cited.Words{Sentences: []string{"One.", "Two."}, From: cited.Source{Name: "A paper", Licence: "CC BY 4.0"}}
	d := growing(nil, []subjects.Subject{{ID: "decaf-water", Sort: subjects.Decaffeination, Title: "Water", Words: []cited.Words{first}}})
	d.SeeCaffeine(TakingItOut)
	of := d.TheDecaf()
	same(t, "one process", len(of.Processes), 1)
	same(t, "its first sentence", of.Processes[0].Told, "One.")
	same(t, "nothing else", of.Study+of.First.Name, "")
}
