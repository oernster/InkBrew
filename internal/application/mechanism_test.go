package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkbrew/internal/application"
)

// FR-044: every mechanism has its stages, each with its drawing, its name and its key; the arrows step on and back and
// stay at the ends.
func TestTheStages(t *testing.T) {
	t.Parallel()
	const all, drawings = 23, 45
	d := opened()
	n := 0
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		d.Move(-1)
		for i := range m.Stages {
			of := d.TheMechanism()
			same(t, m.ID+"'s stage", of.Stage, i)
			same(t, "its drawing", of.Drawn, &d.Mechanisms.Drawn(m.ID)[i])
			same(t, "its key", len(of.Key) > 0, true)
			same(t, "what it is called", of.Name, m.Name)
			d.Move(1)
			n++
		}
		same(t, "after the last", d.TheMechanism().Stage, len(m.Stages)-1)
	}
	same(t, "the mechanisms", len(d.Mechanisms.All()), all)
	same(t, "the drawings", n, drawings)
	d.SeeMechanism("siphon")
	of := d.TheMechanism()
	same(t, "over the stages", of.Heading, "The four stages")
	d.SeeStage(2)
	same(t, "a stage tapped", d.TheMechanism().Stage, 2)
	d.SeeMechanism("jebena")
	same(t, "over the only one", d.TheMechanism().Heading, "On the hot coals")
}

// FR-045: each page says that its drawing is not to scale and of no one maker's machine; those that work
// under pressure that it is no guide to opening one.
func TestWhatADrawingSaysOfItself(t *testing.T) {
	t.Parallel()
	d := opened()
	var pressed []string
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		notes := d.TheMechanism().Notes
		same(t, m.ID, notes[0], "This drawing explains. It is not to scale and of no one maker's machine.")
		if slices.Contains(notes, "It is not a guide to opening one.") {
			pressed = append(pressed, m.ID)
		}
	}
	slices.Sort(pressed)
	same(t, "those that hold pressure", strings.Join(pressed, " "), "capsule lever moka pod semiauto siphon")
}

// FR-002, FR-003, FR-012: a drawing is Schematic and the app's own; its words are credited to who wrote them. A
// stage no source tells of has none; a mechanism told of by a study has no article.
func TestTheCreditOfADrawing(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string][2]string{
		"moka":      {"Drawing: InkBrew. Words: Wikipedia, CC BY-SA 4.0.", "Coffee preparation"},
		"clever":    {"Drawing: InkBrew. Words: Santanatoglia and others, 2023, CC BY 4.0.", ""},
		"colddrip":  {"Drawing: InkBrew. Words: Wang and others, 2025, CC BY 4.0.", ""},
		"capsule":   {"Drawing: InkBrew. Words: Wikipedia, CC BY-SA 4.0. Its words are of Keurig's K-Cup.", "Keurig"},
		"aeropress": {"Drawing: InkBrew.", "AeroPress"},
	} {
		d.SeeMechanism(id)
		d.SeeStage(len(d.TheMechanism().Stages) - 1)
		same(t, id+"'s credit", d.Head().Credit, want[0])
		same(t, id+"'s article", d.Article(), want[1])
		same(t, "its button", d.TheMechanism().Article, want[1] != "")
		same(t, "its words", len(d.TheMechanism().Said) > 0, id != "aeropress")
		same(t, "its kind", d.Head().Kind, "Schematic")
	}
}

// FR-021, FR-043: a drawing leads to each thing that works so, to its recipes and to whoever is told of with it.
func TestWhereADrawingLeads(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"moka":      "Brewer: Moka pot; Its two recipes; Person: Alfonso Bialetti",
		"cafetiere": "Brewer: Cafetière; Its seven recipes; Person: Attilio Calimani",
		"chemex":    "Brewer: Chemex; Its recipe; Person: Peter Schlumbohm",
		"burrs":     "Grinder: Box mill; Grinder: Electric burr grinder; Burrs, flat and conical",
		"instant":   "Instant coffee; Its four recipes; Person: David Strang",
		"jebena":    "Brewer: Jebena",
	} {
		d.SeeMechanism(id)
		same(t, id, strings.Join(d.TheMechanism().Ways, "; "), want)
	}
	for i, want := range []func(p Page) bool{
		func(p Page) bool { return p.Brewing.View == OneBrewer && p.Brewing.Brewer == "moka" },
		func(p Page) bool { return p.Brewing.View == AllRecipes && p.Brewing.Only == "moka" },
		func(p Page) bool { return p.History.Person == "bialetti" },
	} {
		d.SeeMechanism("moka")
		d.FollowMechanism(i)
		same(t, "where it leads", want(d.Page()), true)
	}
	d.SeeMechanism("moka")
	d.First()
	same(t, "the way back", d.Page().Brewing.View, AllWays)
}

// FR-006, FR-009, FR-014, FR-016: a stage is kept with its number; a drawing is found under its subject and written about as one
// thing, whatever its stage.
func TestADrawingIsKeptAndFound(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := d.Find("moka pot, cut").Rows
	same(t, "it is found", len(rows) == 1 && rows[0].Name == "Moka pot, cut open" && rows[0].Under == "Brewing", true)
	d.Look(rows[0].At)
	d.Move(1)
	same(t, "it is written about", d.NotesLabel(), atlas.NotesTitle)
	d.Keep()
	d.SeeMechanism("bladegrinder")
	d.Keep()
	marks, _ := d.Bookmarks()
	same(t, "one of one stage", marks[0].Name, "Blade grinder, cut open")
	same(t, "one of more", marks[1].Name, "Moka pot, cut open, stage 2")
	d.Return(1)
	same(t, "the stage kept", d.Page().Brewing.CutAt, CutAt{Mechanism: "moka", Stage: 1})
	d.Contents()
	d.SeeThing("moka")
	same(t, "the stage stays", d.Page().Brewing.Stage, 1)
}
