package application

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/laboratory"
	"inkbrew/internal/domain/subjects"
)

// extractionID is the principle that has a drawing and a formula of the app's own.
const (
	extractionID      = "extraction"
	extractionFormula = "E = m × s / d"
)

// groupsOn is how many groups stand on each page of the list, so that every line of it is tall enough
// for a finger in both layouts; what is over stands on the last.
var groupsOn = []int{3, 2, 3}

// shownBy are the experiments that show a principle (FR-064).
var shownBy = map[string]LaboratoryView{extractionID: TheExtraction, "extraction-yield": TheExtraction, "dissolved-solids": TheExtraction}

// SciencePage is a page of the subject, which is the one of its View.
type SciencePage struct {
	View      ScienceView
	Lists     []PrincipleList // page by page
	Chosen    int             // the page that has the principle last looked at
	Principle PrinciplePage
	Belief    BeliefPage
}

// PrincipleList is a page of the list with its credit.
type PrincipleList struct {
	Groups []PrincipleGroup
	Credit string
}

// PrincipleGroup is some principles that belong together. Shown is the photograph beside them with
// its caption, both empty for a group that has none.
type PrincipleGroup struct {
	ID, Name       string
	Shown, Caption string
	Members        []PrincipleRow
}

// PrincipleRow is a line of the list; At is its place among all of them.
type PrincipleRow struct {
	Name, Line string
	At         int
}

// PrinciplePage is what a principle's own page tells. Drawn says that it has the drawing of
// extraction, whose parts Keys name.
type PrinciplePage struct {
	Drawn       bool
	Keys        []string
	Photographs []SciencePicture
	Formula     *FormulaShown // nil for none
	Worked      [][2]string   // what is given and what comes of it
	Words       []string
	Asides      []Passage
	Facts       []atlas.Row
	Table       *FiguresShown // nil for none
	See         []string
	Try         string // the button to its experiment, empty for none
	ScienceStands
}

// SciencePicture is a photograph by its ID with what it shows and who made it.
type SciencePicture struct{ ID, Shows string }

// ScienceStands says whether there is one before what is showing and one after it.
type ScienceStands struct{ Before, After bool }

// FormulaShown is a formula with what its letters stand for. Over and Under are a fraction after
// Left; Raised stands high after it. What a formula does not have is empty.
type FormulaShown struct {
	Left, Over, Under, Raised string
	Letters                   []atlas.Row
}

// TheScience is the page showing.
func (d *Desk) TheScience() SciencePage {
	at := d.page.Science
	of := SciencePage{View: at.View}
	switch at.View {
	case OnePrinciple:
		of.Principle = d.principlePage(d.Subjects.One(at.Principle))
	case OneBelief:
		of.Belief = d.beliefPage(d.Subjects.One(at.Belief))
	default:
		of.Lists, of.Chosen = d.principleLists(at.Principle)
	}
	return of
}

// principlesListed are the IDs of all that the list names, in its order.
func (d *Desk) principlesListed() (out []string) {
	for _, g := range d.Groups.Of(groups.Science) {
		out = append(out, g.Members...)
	}
	return out
}

// SeePrincipleAt shows what stands in place i of the list.
func (d *Desk) SeePrincipleAt(i int) { d.SeeSubject(d.principlesListed()[i]) }

// principleLists are the pages of the list and the one that has the principle chosen.
func (d *Desk) principleLists(chosen string) (out []PrincipleList, page int) {
	at := 0
	credit := map[int][]string{}
	for i, g := range d.Groups.Of(groups.Science) {
		on := principlesPage(i)
		if on == len(out) {
			out = append(out, PrincipleList{Credit: drawnForInkBrew})
		}
		group := PrincipleGroup{ID: g.ID, Name: g.Name}
		if held := d.Gallery.Held(g.Faces); len(held) > 0 {
			group.Shown, group.Caption = held[0].ID, g.Line
			credit[on] = append(credit[on], principlePhotographs(text.Capital(g.Line), held[:1]))
			out[on].Credit = strings.Join(credit[on], " ")
		}
		for _, id := range g.Members {
			s := d.Subjects.One(id)
			group.Members = append(group.Members, PrincipleRow{Name: s.Title, Line: s.Line, At: at})
			if id == chosen {
				page = on
			}
			at++
		}
		out[on].Groups = append(out[on].Groups, group)
	}
	return out, page
}

// principlesPage is the page of the list that a group stands on.
func principlesPage(group int) (page int) {
	for page < len(groupsOn)-1 && group >= groupsOn[page] {
		group -= groupsOn[page]
		page++
	}
	return page
}

func (d *Desk) principlePage(s *subjects.Subject) PrinciplePage {
	of := PrinciplePage{
		Drawn: s.ID == extractionID, Asides: principleAsides(s), Facts: principleFacts(s), Table: principleTable(s), Formula: principleFormula(s),
		ScienceStands: ScienceStands{Before: d.principleBeside(s, -1) != "", After: d.principleBeside(s, 1) != ""},
	}
	if of.Drawn {
		of.Keys = []string{"Water", "Ground coffee", "Filter", "The drink; white marks: what is dissolved"}
		of.Formula = formulaShaped(extractionFormula, []subjects.Letter{
			{Name: "E", Value: "extraction, in per cent"}, {Name: "m", Value: "mass of the drink"}, {Name: "s", Value: "solids in the drink, in per cent"}, {Name: "d", Value: "mass of the dry coffee"},
		})
		for _, i := range []int{1, 0} { // the two of the drawing
			e := labExamples[i]
			of.Worked = append(of.Worked, [2]string{
				fmt.Sprintf("%s of coffee, %s of drink, %s", labExact(e[0])+labGrams, labExact(e[1])+labGrams, labExact(e[2])+labPercent), labResult(laboratory.Extraction(e[0], e[1], e[2])) + labPercent,
			})
		}
	}
	for _, p := range d.Gallery.Held(s.Photographs) {
		of.Photographs = append(of.Photographs, SciencePicture{p.ID, p.Shows + ". " + madeBy(p.Picture) + "."})
	}
	for _, w := range s.Words {
		of.Words = append(of.Words, strings.Join(w.Sentences, " "))
	}
	for _, r := range s.See {
		of.See = append(of.See, d.RefName(r))
	}
	if v, ok := shownBy[s.ID]; ok {
		of.Try = "Try " + strings.ToLower(labs[v].name)
	}
	return of
}

// SeeAlso shows the page in place i of those that the principle showing leads to.
func (d *Desk) SeeAlso(i int) { d.SeeRef(d.Subjects.One(d.page.Science.Principle).See[i]) }

// TryIt shows the experiment of the principle showing, as it was left (FR-064).
func (d *Desk) TryIt() {
	if v, ok := shownBy[d.page.Science.Principle]; ok {
		d.SeeExperiment(v)
	}
}

func principleAsides(s *subjects.Subject) (out []Passage) {
	for _, a := range slices.Concat(s.Also, s.Differ) {
		out = append(out, Passage{a.Label, strings.Join(a.Words.Sentences, " ")})
	}
	return out
}

func principleFacts(s *subjects.Subject) (out []atlas.Row) {
	for _, f := range s.Facts {
		out = append(out, atlas.Row{Label: f.Name, Note: f.Note, Value: f.Value, Short: f.Value})
	}
	return out
}

func principleTable(s *subjects.Subject) *FiguresShown {
	if s.Table == nil {
		return nil
	}
	return &FiguresShown{Heads: s.Table.Heads, Rows: s.Table.Rows, Marked: -1}
}

func principleFormula(s *subjects.Subject) *FormulaShown {
	if s.Formula == nil {
		return nil
	}
	return formulaShaped(s.Formula.Text, s.Formula.Letters)
}

// formulaShaped is a formula written in a line as it is drawn: "Q = a / (b c)" with b c under a and
// "a e^(b)" with b raised. The number of a letter stands low.
func formulaShaped(line string, letters []subjects.Letter) *FormulaShown {
	const equals, over, power = " = ", " / ", "^("
	line = formulaLettered(line)
	of := &FormulaShown{Left: line}
	name, rest, _ := strings.Cut(line, equals)
	if base, high, ok := strings.Cut(line, power); ok {
		of.Left, of.Raised = base, strings.TrimSuffix(high, ")")
	} else if up, down, ok := strings.Cut(rest, over); ok {
		of.Left, of.Over, of.Under = name+strings.TrimRight(equals, " "), up, strings.TrimSuffix(strings.TrimPrefix(down, "("), ")")
	}
	for _, l := range letters {
		of.Letters = append(of.Letters, atlas.Plain(formulaLettered(l.Name), formulaLettered(l.Value)))
	}
	return of
}

// formulaLettered has the numbers that belong to a letter low and a true minus sign.
func formulaLettered(line string) string {
	const low = '₀'
	var out strings.Builder
	last := ' '
	for _, r := range line {
		switch {
		case unicode.IsDigit(r) && unicode.IsLetter(last):
			out.WriteRune(low + r - '0')
		case r == '-' && !unicode.IsLetter(last):
			out.WriteRune('−')
		default:
			out.WriteRune(r)
		}
		last = r
	}
	return out.String()
}

func (d *Desk) principleCredit(s *subjects.Subject) string {
	var c creditNames
	for _, w := range allWordsOf(s) {
		c.add(sourceName(w.From), w.From.Licence)
	}
	of := "Words: " + c.line()
	if s.ID == extractionID {
		of += " " + strings.TrimSuffix(drawnForInkBrew, ".") + ", not to scale."
	}
	return of
}

// creditNames are the names of some sources by their licence, in the order they came.
type creditNames struct {
	licences []string
	names    map[string][]string
}

// add has a name once; one with more after it stands for it.
func (c *creditNames) add(name, licence string) {
	if c.names == nil {
		c.names = map[string][]string{}
	}
	if !slices.Contains(c.licences, licence) {
		c.licences = append(c.licences, licence)
	}
	if !slices.ContainsFunc(c.names[licence], func(n string) bool { return strings.HasPrefix(n, name) }) {
		c.names[licence] = append(c.names[licence], name)
	}
}

// line has those of one licence together, the licence after them.
func (c *creditNames) line() string {
	var out []string
	for _, l := range c.licences {
		between := ". "
		if len(c.names[l]) == 1 && !strings.Contains(c.names[l][0], ",") {
			between = ", " // no comma of its own, as in Wikipedia
		}
		out = append(out, strings.Join(c.names[l], "; ")+between+l+".")
	}
	return strings.Join(out, " ")
}

// principlePhotographs credits some photographs, those of one maker once.
func principlePhotographs(what string, all []*gallery.Photograph) string {
	var by []string
	for _, p := range all {
		if said := madeBy(p.Picture); !slices.Contains(by, said) {
			by = append(by, said)
		}
	}
	return what + ": " + strings.Join(by, "; ") + "."
}

// madeBy is who made a picture with its licence.
func madeBy(p cited.Picture) string { return credits.Maker(p.Maker) + ", " + p.Licence }

// wikipedia is what the encyclopaedia is called beside its words.
const wikipedia = "Wikipedia"

// sourceName is what a source is called beside its words: a paper by its authors and year.
func sourceName(from cited.Source) string {
	if strings.HasPrefix(from.Name, cited.FromWiki) {
		return wikipedia
	}
	return from.Name
}
