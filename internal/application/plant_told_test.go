package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/readings"
	"inkbrew/internal/domain/subjects"
)

// noSource is what the credit of a page says that no source is held for.
const noSource = "The data held here name no source for this."

// FR-032: a variety whose parents the list names has a source for them on its page.
func TestParentsHaveASource(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range d.Subjects.Of(subjects.Variety) {
		if s.Parents == "" {
			continue
		}
		d.SeeSubject(s.ID)
		if d.Head().Credit == noSource {
			t.Errorf("%s: %s, of no source", s.ID, s.Parents)
		}
	}
}

// FR-004, FR-032, FR-034: what no source tells of says so and so does the day of a reading that is not held.
func TestWhatNoSourceTellsOf(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Subjects = subjects.New([]subjects.Subject{{ID: "one", Sort: subjects.Variety, Title: "One"}, {ID: "mucilage", Sort: subjects.Part, Title: "Mucilage"}})
	d.Readings = readings.New(nil)
	d.SeeSubject("one")
	same(t, "the credit of a variety", d.Head().Credit, noSource)
	d.SeeSubject("mucilage")
	same(t, "the credit of a part", d.Head().Credit, "Drawing: InkBrew.")
	same(t, "what a part says", d.OneOfThePlantPage().Told[0].Sentences[0], "No source held here says more of it.")
	d.Show(Plant)
	for _, p := range d.Figures().Body {
		same(t, "a day that is not held", strings.Contains(p.Text, " read on "), false)
	}
}

// FR-033: a record that weighs its sentences has its page show the weightiest in the order of the source.
func TestTheWeightiestSentences(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Subjects = subjects.New([]subjects.Subject{{ID: "one", Sort: subjects.Pest, Title: "One", Shows: []int{0, 3, 2}, Words: []cited.Words{{Sentences: []string{"a", "b"}}, {Sentences: []string{"c", "d"}}}}})
	d.SeeSubject("one")
	of := d.OneOfThePlantPage().Told[0]
	for n, want := range []string{"", "a", "ad", "acd"} {
		same(t, "as many as have room", strings.Join(of.Weightiest(n), ""), want)
	}
}
