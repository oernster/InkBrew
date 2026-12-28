package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/subjects"
)

// BeanView is a page of this subject. What is kept has its number, so a new one goes at the end.
type BeanView int

const (
	TheBean BeanView = iota
	OneStep          // from the cherry to the roast
	DegreesOfRoast
	MeasuredRoasts
	beanViews
)

// BeanAt is where the reader is about the bean. Step is the ID of the subject last looked at;
// Degree the place of a degree of roast in the list.
type BeanAt struct {
	View   BeanView
	Step   string
	Degree int
}

// ofTheBean are the sorts of subject that have a page here.
var ofTheBean = []subjects.Sort{subjects.Step, subjects.Heat}

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at BeanAt) with(from BeanAt) BeanAt {
	at.View = from.View
	switch from.View {
	case OneStep:
		at.Step = from.Step
	case DegreesOfRoast:
		at.Degree = from.Degree
	}
	return at
}

// beanTopic is the desk as this subject uses it.
type beanTopic struct{ ofOne }

func (t beanTopic) at() *BeanAt { return &t.page.Bean }

func (t beanTopic) Basis() string {
	switch t.at().View {
	case DegreesOfRoast:
		return sourced
	case MeasuredRoasts:
		return measuredHere
	case OneStep:
		if !t.isDrawn(t.step()) {
			return sourced
		}
	}
	return schematic
}

func (t beanTopic) Mend(p *Page) {
	at := &p.Bean
	at.Step = t.subjectOf(at.Step, ofTheBean)
	if at.Degree < 0 || at.Degree >= len(t.Measured.Degrees.All()) {
		at.Degree = 0
	}
	if at.View < 0 || at.View >= beanViews || at.View == OneStep && at.Step == "" {
		at.View = TheBean
	}
}

func (t beanTopic) Enter() { t.at().View = TheBean }
func (t beanTopic) Lead()  { t.at().View = TheBean }

// step is the one whose page shows; steps are all of them in the order of the page the subject opens
// on, then those that are not on it.
func (d *Desk) step() *subjects.Subject { return d.Subjects.One(d.page.Bean.Step) }

func (d *Desk) steps() (out []*subjects.Subject) {
	for _, g := range d.Groups.Of(groups.Bean) {
		for _, id := range g.Members {
			out = append(out, d.Subjects.One(id))
		}
	}
	for _, sort := range ofTheBean {
		for _, s := range d.Subjects.Of(sort) {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// What the pages that are of no one step are called.
const (
	degreesName = "Eleven degrees of roast"
	roastsName  = "Four roasts, measured"
)

func (t beanTopic) Heading() string {
	switch t.at().View {
	case OneStep:
		return t.step().Title
	case DegreesOfRoast:
		return degreesName
	case MeasuredRoasts:
		return roastsName
	}
	return Bean.String()
}

func (t beanTopic) Called() string {
	if t.at().View == DegreesOfRoast {
		return degreesName + ": " + inFahrenheit(t.degree().Fahrenheit)
	}
	return t.Heading()
}

// RoastProfile is the ID of the step that tells what the profile of a roast is.
const RoastProfile = "roast-profile"

func (t beanTopic) Credits() string {
	switch t.at().View {
	case OneStep:
		return t.stepCredit(t.step(), t.stepShots(t.step()))
	case DegreesOfRoast:
		return t.creditOf(t.degreeShots()) + " Words: " + credits.Line(t.crackWords()) + "."
	case MeasuredRoasts:
		of := t.Caffeine.Studies.One(roastStudy)
		return of.Name + ", " + of.Journal + ", Table 3, " + of.Licence + ". Names of moments as printed there."
	}
	return "Drawn for InkBrew. Each step's page names the source of its words."
}

// creditOf names the makers of some photographs, each once; empty for none.
func (d *Desk) creditOf(shots []string) string {
	var makers []string
	held := d.Gallery.Held(shots)
	for _, p := range held {
		if by := credits.Maker(p.Picture.Maker) + ", " + p.Picture.Licence; !slices.Contains(makers, by) {
			makers = append(makers, by)
		}
	}
	switch {
	case len(held) == 0:
		return ""
	case len(held) == 1:
		return "Photograph: " + makers[0] + "."
	}
	return "Photographs: " + strings.Join(makers, "; ") + "."
}

// degreeShots are the photographs of all the degrees.
func (d *Desk) degreeShots() (out []string) {
	for _, of := range d.Measured.Degrees.All() {
		out = append(out, of.Photograph)
	}
	return out
}

// Reading is the article a step's words are from.
func (t beanTopic) Reading() string {
	switch t.at().View {
	case OneStep:
		return credits.Article(t.step().Title, t.step().Words)
	case DegreesOfRoast:
		return credits.Article("Coffee roasting", t.crackWords())
	}
	return ""
}

// Step goes to the step or the degree before or after: round from the last step to the first; the
// degrees end at the palest and at the darkest.
func (t beanTopic) Step(n int) {
	switch at := t.at(); at.View {
	case OneStep:
		all := t.steps()
		at.Step = all[(slices.Index(all, t.step())+n+len(all))%len(all)].ID
	case DegreesOfRoast:
		at.Degree = max(0, min(at.Degree+n, len(t.Measured.Degrees.All())-1))
	}
}

// Matter is what the notes of a page are kept under: all degrees of roast share theirs.
func (t beanTopic) Matter() (atlas.Thing, bool) {
	switch t.at().View {
	case OneStep:
		return atlas.Thing{Key: "subject/" + t.step().ID, Name: t.step().Title, Sort: stepSort(t.step())}, true
	case DegreesOfRoast:
		return atlas.Thing{Key: "page/degrees", Name: degreesName, Sort: roastingSort}, true
	case MeasuredRoasts:
		return atlas.Thing{Key: "page/roasts", Name: roastsName, Sort: roastingSort}, true
	}
	return atlas.Thing{}, false
}

const roastingSort = "Roasting"

func stepSort(s *subjects.Subject) string {
	if s.Sort == subjects.Heat {
		return roastingSort
	}
	return "Step to the bean"
}

func (t beanTopic) Entries() (out []atlas.Findable[Page]) {
	for _, s := range t.steps() {
		out = append(out, atlas.Findable[Page]{Name: s.Title, Under: cmp.Or(s.Line, stepSort(s)), Page: Page{Subject: Bean, Bean: BeanAt{View: OneStep, Step: s.ID}}})
	}
	for i := range t.Measured.Degrees.All() {
		of := t.Measured.Degrees.All()[i]
		out = append(out, atlas.Findable[Page]{Name: of.Name + ", " + inFahrenheit(of.Fahrenheit), Under: "Degree of roast", Page: Page{Subject: Bean, Bean: BeanAt{View: DegreesOfRoast, Degree: i}}})
	}
	return append(out, atlas.Findable[Page]{Name: roastsName, Under: roastingSort, Page: Page{Subject: Bean, Bean: BeanAt{View: MeasuredRoasts}}})
}

func (t beanTopic) Behind() (heading string, words []string) {
	of := t.Caffeine.Studies.One(roastStudy)
	var said []cited.Words
	for _, s := range t.steps() {
		said = append(said, s.Words...)
	}
	words = []string{
		"The drawings show in which order the layers of a cherry come off. They are not to scale and are of no one bean.",
		"The photographs of eleven degrees of roast are of one coffee from Brazil. " + workedCelsius,
		"The four measured roasts are those of " + of.Authors + ": " + of.Title + ", " + of.Journal + ", " + of.Address + ", " + of.Licence + ". " + onlyJoined + " " + ofTheRoaster,
		"All of it was read on " + readOn + ".",
	}
	return Bean.String(), append(words, credits.Sources(said)...)
}

// BeanCell is a step on the page the subject opens on: its name and how the coffee is dried or
// hulled, where that tells one way from another. A cell with no drawing is a button.
type BeanCell struct{ ID, Name, Under string }

// BeanPage is that page (FR-035): what is done to the cherry, the ways side by side, then what
// comes after and what else there is; then roasting and more of it.
type BeanPage struct{ Ways, After, More, Heat, HeatMore []BeanCell }

// shortNames are the names that a cell has no room for whole; howDried says what tells the ways apart.
var (
	shortNames = map[string]string{"honey": "Honey", "demucilaged": "Demucilaging", "roast-profile": "Roast profile", "maillard": "Maillard reaction"}
	howDried   = map[string]string{"natural": "dried whole", "washed": "dried in its parchment", "honey": "dried in its mucilage", "wet-hulled": "hulled while wet"}
)

func (d *Desk) beanCell(s *subjects.Subject) BeanCell {
	return BeanCell{ID: s.ID, Name: cmp.Or(shortNames[s.ID], s.Title), Under: howDried[s.ID]}
}

// TheBeanPage is that page.
func (d *Desk) TheBeanPage() (page BeanPage) {
	for id, to := range map[string]*[]BeanCell{"bean-ways": &page.Ways, "bean-after": &page.After, "bean-more": &page.More, "bean-heat": &page.Heat, "bean-heatmore": &page.HeatMore} {
		for _, member := range d.Groups.One(id).Members {
			*to = append(*to, d.beanCell(d.Subjects.One(member)))
		}
	}
	return page
}
