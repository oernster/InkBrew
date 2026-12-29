package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/things"
)

// FR-040: two groups, by hand and by motor, with the burrs after them; every grinder is in one.
func TestTheGrinders(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheGrinding()
	var said []string
	n := 0
	for i, g := range of.Groups {
		var names []string
		for j, tile := range g.Tiles {
			names = append(names, tile.Name)
			d.SeeGrinder(i, j)
			same(t, "what a tile opens", d.Head().Title, tile.Name)
			n++
		}
		said = append(said, g.Name+": "+strings.Join(names, ", "))
	}
	same(t, "the groups", strings.Join(said, "; "), "By hand: Mortar and pestle, Box mill, Wheel mill, Turkish hand mill, Modern hand grinder; By motor: Blade grinder, Electric burr grinder")
	same(t, "every grinder", n, len(d.Wares.Of(things.Grinder)))
	same(t, "a short name", of.Groups[0].Tiles[0].Short, "Mortar")
	same(t, "one that is drawn", of.Groups[0].Tiles[4].Photograph, "")
	d.SeeBurrs()
	same(t, "the burrs", d.Head().Title, of.Burrs.Name)
	same(t, "what is said of them", strings.Contains(of.Says, "the separation between the two burrs"), true)
	d.SeeBurrsAtWork()
	same(t, "how they work", d.Page().Grinding, GrindingAt{View: GrinderCutOpen, Grinder: "burrs", CutAt: CutAt{Mechanism: "burrs"}})
}

// FR-003, FR-005, FR-011, FR-012: a grinder's page has its words unchanged, says what is not known and who made
// what it shows; it has an article only where its words are from one.
func TestAGrinder(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]struct{ rows, credit, article, work, see string }{
		"burrgrinder":  {"By motor; not known; two burrs", "Words: Wikipedia, CC BY-SA 4.0. Drawing: InkBrew. Photograph: Shixart1985, CC BY 2.0.", "Burr mill", "How burrs work", "Burrs, flat and conical; Measured grinds; Pump espresso machine"},
		"bladegrinder": {"By motor; not known; a blade", "Words: Wikipedia, CC BY-SA 4.0. Drawing: InkBrew. Photograph: KVDP, Public domain.", "Coffee preparation", "Cut open", "Measured grinds"},
		"mortar":       {"By hand; not known", "Words: Wikipedia, CC BY-SA 4.0. Photograph: Kostasplus KONSTANTINOS TROVAS, CC BY-SA 3.0.", "Coffee preparation", "", ""},
		"wheelmill":    {"By hand; not known", "Photograph: Alf van Beem, CC0.", "", "", ""},
		"turkishmill":  {"By hand; not known", "Photograph: Museum Rotterdam, mill made by Trosser, CC BY-SA 3.0.", "", "", ""},
		"handgrinder":  {"By hand; not known", "Drawing: InkBrew.", "", "", ""},
		"burrs":        {"A part of a grinder; not known", "Words: Wikipedia, CC BY-SA 4.0. Drawing: InkBrew. Photograph: Hustvedt, CC BY-SA 3.0.", "Burr mill", "How burrs work", "Measured grinds; Electric burr grinder"},
	} {
		d.SeeThing(id)
		of := d.TheGrinder()
		var rows []string
		for _, r := range of.Rows {
			rows = append(rows, r.Value)
		}
		same(t, id+"'s rows", strings.Join(rows, "; "), want.rows)
		same(t, id+"'s credit", d.Head().Credit, want.credit)
		same(t, id+"'s article", d.Article(), want.article)
		same(t, "its button", of.Article, want.article != "")
		same(t, id+"'s drawing", of.Work, want.work)
		same(t, id+" leads to", strings.Join(of.See, "; "), want.see)
		same(t, "its kind", d.Head().Kind, "Sources")
		same(t, "it is drawn or photographed", of.Photograph == "", id == "handgrinder")
		same(t, "it says what the burrs do", of.Says != "", id == "burrgrinder")
		same(t, "it is cut open", of.Cut != nil && len(of.Key) > 0, id == "bladegrinder")
	}
	d.SeeThing("burrgrinder")
	same(t, "all of its sentences", len(d.TheGrinder().Words), 3)
	d.FollowGrinder(1)
	same(t, "where the second leads", d.Page().Grinding.View, MeasuredGrinds)
	d.SeeThing("bladegrinder")
	same(t, "words under a label", d.TheGrinder().Words[1], Passage{"Beside the burr mill", "Blade mills are also used, but produce an undesirable wide range of particle sizes."})
	d.CutTheGrinderOpen()
	same(t, "its drawing", d.Page().Grinding.CutAt, CutAt{Mechanism: "bladegrinder"})
}

// FR-040: the arrows go round the grinders in the order they are shown in, the burrs last; they change
// nothing on the other pages.
func TestTheArrowsOfAGrinder(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeThing("mortar")
	d.Move(-1)
	same(t, "before the first", d.Page().Grinding.Grinder, "burrs")
	d.Move(1)
	d.Move(1)
	same(t, "after it", d.Page().Grinding.Grinder, "boxmill")
	d.First()
	same(t, "the way back", d.Page().Grinding.View, AllGrinders)
	d.SeeGrinds()
	before := d.Page()
	d.Move(1)
	same(t, "the measured grinds", d.Page(), before)
	same(t, "their article", d.Article(), "")
}

// FR-041: the points and the five rows are those of the source; the page names the study and says that
// one grinder's settings are not another's.
func TestTheMeasuredGrinds(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeGrinds()
	of := d.TheGrinds()
	same(t, "its title", d.Head().Title, "Measured grinds")
	same(t, "the study", d.Head().Credit, "Lee and Chang, npj Science of Food, 2026, CC BY 4.0; its data file, MIT licence.")
	same(t, "the settings", strings.Contains(of.Notes, "The sizes of one grinder's settings are not those of another."), true)
	const grinds, points, rows = 3, 54, 5
	same(t, "the grinds", len(of.Grinds), grinds)
	for _, g := range of.Grinds {
		same(t, "their points", len(g.Sizes) == points && len(g.Shares) == points, true)
		same(t, "in order", slices.IsSorted(g.Sizes), true)
	}
	same(t, "the rows", len(of.Cone), rows)
	same(t, "the first", of.Cone[0], [...]string{"Coarse", "175 ± 5", "263 ± 3", "1.17 ± 0.08", "15.4 ± 1.2"})
	same(t, "the last", of.Cone[rows-1], [...]string{"Fine", "258 ± 24", "250 ± 7", "1.64 ± 0.08", "20.6 ± 1.5"})
	d.SeeTheCone()
	same(t, "the cone", d.Page().Brewing.Brewer, "v60")
}

// FR-004: About these figures names every source, every photographer and what is left out.
func TestAboutTheGrinders(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Grinding)
	same(t, "the credit of the page", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Photographs: credited on each grinder's page. Drawings: InkBrew.")
	var said strings.Builder
	for _, b := range d.Figures().Body {
		said.WriteString(b.Text + "\n")
	}
	for _, part := range []string{
		"Burr mill (1373770184)", "Coffee preparation (1392937607)", "Mortar and pestle: Kostasplus KONSTANTINOS TROVAS, CC BY-SA 3.0", "InkBrew draws them: Modern hand grinder.",
		"No words are held of these: Wheel mill; Turkish hand mill; Modern hand grinder.", "any of the 7 grinders", "PMC13812066", "MIT licence", "two of its groups both read 6", "not of their surface",
	} {
		same(t, "it says "+part, strings.Contains(said.String(), part), true)
	}
}

// FR-006, FR-014, FR-016: Find has every grinder, by its other names too, the measured grinds and what is cut open;
// a grinder is written about and kept under its own name, a page about none is not written about.
func TestFindingAGrinder(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, name := range map[string]string{"mort": "Mortar and pestle", "electric b": "Electric burr grinder", "measured g": "Measured grinds"} {
		rows := d.Find(typed).Rows
		same(t, "it is found by "+typed, len(rows) == 1 && rows[0].Name == name && rows[0].Under == "Grinding", true)
		d.Look(rows[0].At)
		same(t, "its page", d.Head().Title, name)
		same(t, "it is written about", d.NotesLabel() != "", name != "Measured grinds")
		d.Keep()
		marks, _ := d.Bookmarks()
		same(t, "its bookmark", marks[0].Name, name)
	}
	same(t, "the burrs are found twice", len(d.Find("burrs").Rows), 2)
}

// FR-011: no sentence shown is other than its source's.
func TestTheWordsOfTheGrindersAreTheirSources(t *testing.T) {
	t.Parallel()
	d := opened()
	held := map[string]bool{"": true}
	add := func(w cited.Words) {
		for _, s := range w.Sentences {
			held[s] = true
		}
	}
	all := d.Wares.Of(things.Grinder, things.Part)
	for _, v := range all {
		for _, w := range v.Words {
			add(w)
		}
		for _, a := range v.Also {
			add(a.Words)
		}
	}
	for _, v := range all {
		d.SeeThing(v.ID)
		of := d.TheGrinder()
		for _, p := range append(of.Words, Passage{Words: of.Says}) {
			same(t, p.Words, held[p.Words], true)
		}
	}
}
