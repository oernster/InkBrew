package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/testkit"
)

type desk struct {
	*Desk
	own  *testkit.Own
	kept *commonkit.Kept[atlas.State[Page]]
	log  *commonkit.Log
	// books are the notebooks of what the pages show.
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk { return reopened(testkit.NewOwn(), marks...) }

// reopened is it on a tablet that kept something of its own.
func reopened(own *testkit.Own, marks ...Page) desk {
	d := desk{own: own, kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.own.Kept(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// first is the laboratory of the first start.
var first = LaboratoryAt{Ratio: laboratory.FirstRatio, Extraction: laboratory.FirstExtraction, Amount: laboratory.FirstAmount, Dilution: laboratory.FirstDilution}

// FR-001: eleven subjects, each opened by its own tile, in the order of the drawings, with the
// lines the drawings have.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		same(t, "its title", d.Head().Title, s.String())
		said = append(said, s.String()+": "+of.Under[i])
	}
	same(t, "the tiles", strings.Join(said, "; "), "World: 78 growing places; Plant: 134 species; Bean: 11 degrees of roast; Grinding: 7 grinders; Brewing: 37 brewers; Hot coffee: 45 drinks; Cold coffee: 18 drinks; Caffeine: 270 measurements; Science: 69 subjects; History: 185 moments; Laboratory: 4 experiments")
}

// FR-009: every start shows the front page; the first has the settings every experiment starts
// with.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: History})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	same(t, "the experiments", d.Page().Laboratory, first)
	d.Show(World)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003, FR-012: each page has the word for what stands behind it and says where its
// figures are from; caffeine alone has an article of its own and none has a page beside it.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, kind := range map[Subject]string{
		World: "Sources", Plant: "Sources", Bean: "Schematic", Grinding: "Sources", Brewing: "Sources", Hot: "Sources", Cold: "Sources", Caffeine: "Sources", Science: "Sources", History: "Sources", Laboratory: "Worked out",
	} {
		d.Show(s)
		same(t, s.String(), d.Head().Kind, kind)
		same(t, "its credit is said", d.Head().Credit != "", true)
		same(t, s.String()+"'s article", d.Article(), map[Subject]string{Caffeine: "Caffeine"}[s])
		before := d.Page()
		d.Move(1)
		same(t, "after the arrow", d.Page(), before)
		same(t, "a page leads to it", d.Inner(), false)
	}
	for kind, see := range map[string][]func(){
		"Schematic":  {func() { d.SeePlant(TheCherry) }, func() { d.SeeMechanism("moka") }, func() { d.SeeMechanism("burrs") }, func() { d.SeeSubject("extraction") }, func() { d.SeeSubject("washed") }},
		"Measured":   {d.SeeGrinds, func() { d.SeeBean(MeasuredRoasts) }, func() { d.SeeCaffeine(AllStudies) }, func() { d.SeeSubject("belief-dark") }},
		"Sources":    {func() { d.SeeDegree("drying") }, func() { d.SeeCaffeine(TakingItOut) }, func() { d.SeeThing("moka") }},
		"Worked out": {func() { d.SeeExperiment(TheRatio) }},
	} {
		for i, to := range see {
			to()
			same(t, kind+" is the word of an inner page: "+string(rune('a'+i)), d.Head().Kind, kind)
		}
	}
}

// FR-004, FR-079: each subject has a part of About these figures, which says what the app is not for;
// the front page has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all := len(d.Figures().Body)
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "it says something", len(of) >= least, true)
		all -= len(of)
		same(t, "its heading", of[0].Text, s.String())
		last := of[len(of)-1].Text
		same(t, "what it is not for", strings.HasPrefix(last, "This is for finding out about coffee.") && strings.Contains(last, "Nothing here is advice about health"), true)
	}
	same(t, "what the front page has over them", all, 0)
}

// FR-006, FR-072: a kept experiment has its settings; one that is past a limit has those of the
// first start.
func TestAKeptExperiment(t *testing.T) {
	t.Parallel()
	const coffee = 300 // tenths of a gram
	good := first
	good.View, good.Ratio.Coffee = TheRatio, coffee
	d := opened(Page{Subject: Laboratory, Laboratory: good})
	d.Return(0)
	same(t, "the coffee", d.Page().Laboratory.Ratio.Coffee, coffee)
	same(t, "it is kept as any other", d.own.Experiments.State.Ratio.Coffee, coffee)
	for what, spoil := range map[string]func(*LaboratoryAt){
		"no coffee":            func(at *LaboratoryAt) { at.Ratio.Coffee = 0 },
		"no drink":             func(at *LaboratoryAt) { at.Extraction.Drink = 0 },
		"a cup of no volume":   func(at *LaboratoryAt) { at.Amount.Second.Volume, at.Value = 0, "a" },
		"made up to nothing":   func(at *LaboratoryAt) { at.Dilution.MadeUp = 0 },
		"a page there is none": func(at *LaboratoryAt) { at.View = 99 },
	} {
		own := testkit.NewOwn()
		own.Experiments.State = first
		spoil(&own.Experiments.State)
		same(t, what, reopened(own).Page().Laboratory, first)
	}
}

// FR-009, NFR-DATA-001: every setting is there after a restart, which opens on the front page; a place
// in the laboratory is not.
func TestTheExperimentsStayOverARestart(t *testing.T) {
	t.Parallel()
	const coffee, more = 300, 310
	d := opened()
	d.SeeExperiment(TheRatio)
	d.Set(func(at *LaboratoryAt) { at.Ratio.Coffee = coffee })
	again := reopened(d.own)
	same(t, "the coffee", again.Page().Laboratory.Ratio.Coffee, coffee)
	same(t, "the page", again.Page().Subject, Front)
	same(t, "the place", again.Page().Laboratory.View, AllExperiments)

	kept := d.own.Experiments.State
	d.own.Experiments.Err = errors.New("the disk is full")
	d.Set(func(*LaboratoryAt) {})
	same(t, "nothing changed and nothing is said", d.log.Says("the disk is full"), false)
	d.Set(func(at *LaboratoryAt) { at.Ratio.Coffee = more })
	same(t, "it stands", d.Page().Laboratory.Ratio.Coffee, more)
	same(t, "it is not kept", d.own.Experiments.State, kept)
	same(t, "the log", d.log.Says("the disk is full"), true)
	same(t, "the log of a start", reopened(d.own).log.Says("the experiments: the disk is full"), true)
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, s.String())
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(History)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}

// FR-015: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}
