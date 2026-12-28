package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/measured"
	"inkbrew/internal/domain/things"
)

// The study the grinds were measured in; the file it gives its sizes in.
var (
	grindStudy = cited.Source{Name: "Lee and Chang, npj Science of Food, 2026", Address: "https://pmc.ncbi.nlm.nih.gov/articles/PMC13812066/", Licence: "CC BY 4.0"}
	grindFile  = cited.Source{Name: "FilterCoffee, commit 1062daa", Address: "https://github.com/Byoung-Yong/FilterCoffee", Licence: "MIT licence"}
)

// GrindsPage is what was measured of the grounds: three grinds by the size of their grains, then five of one
// coffee drawn through a cone (FR-041).
type GrindsPage struct {
	Title, Across, Aside string
	Grinds               []measured.Grind
	Through              string
	Heads, Units         [5]string
	Cone                 [][5]string
	Notes                string
}

// TheGrinds is that page.
func (d *Desk) TheGrinds() GrindsPage {
	of := GrindsPage{
		Title:   "How much of each size: three grinds",
		Across:  "size of the grains in micrometres",
		Aside:   "Up the side: the share of the volume, as the study's file gives it. The shares do not add to 100, so read the shape of each line and not its height.",
		Grinds:  d.Measured.Grinds.All(),
		Through: "Five grinds of one coffee, through a paper cone",
		Heads:   [...]string{"Grind", "Time to drain", "Drink", "Solids", "Extraction"},
		Units:   [...]string{"", " s", " g", " %", " %"},
		Notes:   "The finer the grind, the slower it drained and the more was dissolved. The ± is as the study prints it. The sizes of one grinder's settings are not those of another.",
	}
	for _, c := range d.Measured.Cone.All() {
		of.Cone = append(of.Cone, [...]string{c.Name, c.Drained, c.Drink, c.Solids, c.Extraction})
	}
	return of
}

// SeeTheCone shows the brewer the five grinds were drawn through.
func (d *Desk) SeeTheCone() { d.SeeThing("v60") }

// Behind is what stands behind the pages of the grinders (FR-004).
func (t grindingTopic) Behind() (heading string, words []string) {
	var pictures, bare, drawn []string
	of := t.told()
	for _, v := range t.grinders() {
		for _, p := range t.Gallery.Held(v.Photographs) {
			pictures = append(pictures, fmt.Sprintf("%s: %s, %s", v.Title, p.Picture.Maker, p.Picture.Licence))
		}
		if len(v.Photographs) == 0 {
			drawn = append(drawn, v.Title)
		}
		if len(ofThing(v)) == 0 {
			bare = append(bare, v.Title)
		}
	}
	for _, m := range t.mechanismsOf(Grinding) {
		of = append(of, stageWords(m)...)
	}
	return Grinding.String(), append(credits.Sources(of),
		"Photographs from Wikimedia Commons: "+strings.Join(pictures, "; ")+".",
		"No photograph under a free licence is held of these, so InkBrew draws them: "+strings.Join(drawn, "; ")+". No words are held of these: "+strings.Join(bare, "; ")+". No source read gives a place or a date for any of the "+fmt.Sprint(len(t.Wares.Of(things.Grinder)))+" grinders, so each says that it is not known.",
		"The measured grinds are of one study: "+inFull(grindStudy)+" The shares by size are from its data: "+inFull(grindFile),
		"Those shares are of the volume of the grains and not of their surface. The file rounds each size to a whole micrometre, so two of its groups both read 6 and each line has an upright step there. The shares of a grind do not add to 100: compare the shapes of the lines. The widths that the paper names a grind by do not come out of the file again, so they are left out.",
		"The drawings of the burrs and of the grinders cut open are InkBrew's own. They explain, are not to scale and are of no one maker's grinder.",
	)
}

// inFull is a source that is no article, with where it is and its licence.
func inFull(s cited.Source) string { return s.Name + ", " + s.Licence + ", " + s.Address + "." }
