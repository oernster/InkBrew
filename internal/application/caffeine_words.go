package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/subjects"
)

// What the pages of caffeine that are of no one thing are called.
const (
	inTheCup      = "Measured in the cup"
	inTheBean     = "Measured in the bean"
	throughOne    = "Through an espresso"
	whatIsMissing = "What is missing"
	oneValue      = "One value"
)

const (
	// notYours stands on every page of a study's values, notYour on that of one (FR-059).
	notYours = "These values are of this study's coffee, not of your cup."
	notYour  = "This value is of this study's coffee, not of your cup."
	// article is the one about caffeine.
	article = "Caffeine"
	// theEspresso is the study that caught espressos part by part.
	theEspresso = "espressokinetics2023"
	// theCapsules is that of the capsules, which the paper marks with letters of its own.
	theCapsules = "capsules2018"
	// theSubstance has the formula of caffeine; the sentences of its first page are of the plant.
	theSubstance = "caffeine-substance"
	thePlant     = "coffea"
)

// lowerDigits are the digits of a formula as it is written.
var lowerDigits = strings.NewReplacer("0", "₀", "1", "₁", "2", "₂", "3", "₃", "4", "₄", "5", "₅", "6", "₆", "7", "₇", "8", "₈", "9", "₉")

// titled are the studies with a title of their own; any other has what it measured.
var titled = map[string]string{"fuller2017": "One coffee, hot and cold", theCapsules: "%d capsules from Italy"}

// studyTitle is what the page of a study is called.
func studyTitle(s *caffeine.Study, values int) string {
	of, own := titled[s.ID]
	if !own {
		return text.Capital(s.What)
	}
	if strings.Contains(of, "%d") {
		return fmt.Sprintf(of, values)
	}
	return of
}

// sourceOf names a study in full with its licence (FR-003, FR-056).
func sourceOf(s *caffeine.Study) string {
	paper := []string{s.Name}
	if s.Journal != "" {
		paper = append(paper, s.Journal, "doi "+s.DOI)
	}
	return strings.Join(append(paper, s.Licence), ", ")
}

func (t caffeineTopic) Heading() string {
	switch at := t.at(); at.View {
	case OneOfCaffeine:
		return t.told().Title
	case AllStudies:
		if at.InTheBean {
			return inTheBean
		}
		return inTheCup
	case OneStudy:
		return studyTitle(t.study(), len(t.Desk.Caffeine.Of(at.Study)))
	case OneValue:
		return oneValue
	case ThroughEspresso:
		return throughOne
	case WhatIsMissing:
		return whatIsMissing
	}
	return t.of.String()
}

func (t caffeineTopic) Called() string {
	switch t.at().View {
	case OneStudy:
		return t.study().Name
	case OneValue:
		v := t.value()
		return t.Desk.Caffeine.Studies.One(v.Study).Name + ": " + printed(v) + " " + v.Unit
	}
	return t.Heading()
}

func (t caffeineTopic) Credits() string {
	list := t.Desk.Caffeine
	switch t.at().View {
	case OneOfCaffeine:
		return t.TheToldOfCaffeine().Credit
	case AllStudies:
		return licences(t.studiesOf(t.at().InTheBean)) + " Each is named in full on its own page."
	case OneStudy:
		return sourceOf(t.study()) + "."
	case OneValue:
		return sourceOf(list.Studies.One(t.value().Study)) + "."
	case ThroughEspresso:
		return sourceOf(list.Studies.One(theEspresso)) + ", Table S1."
	case WhatIsMissing:
		return "Drawn for InkBrew, not to scale. Each study is named on its own page."
	}
	return "Atoms: " + t.molecule().From.Name + ". Words: " + credits.Line([]cited.Words{t.ofThePlant()}) + "."
}

// licences are those of some studies: of the papers together, then of the food tables.
func licences(of []*caffeine.Study) string {
	var papers, tables []string
	for _, s := range of {
		to := &papers
		if s.Journal == "" {
			to = &tables
		}
		if !slices.Contains(*to, s.Licence) {
			*to = append(*to, s.Licence)
		}
	}
	words := "Studies: " + strings.Join(papers, " and ")
	if len(tables) > 0 {
		words += "; food tables: " + strings.Join(tables, " and ")
	}
	return words + "."
}

func (t caffeineTopic) Reading() string {
	switch t.at().View {
	case TheCaffeine:
		return article
	case OneOfCaffeine:
		v := t.told()
		return credits.Article(v.Title, ofSubject(v))
	}
	return ""
}

func (t caffeineTopic) Matter() (atlas.Thing, bool) {
	at := t.at()
	name := map[CaffeineView]string{OneOfCaffeine: "subject/" + at.Told, OneStudy: "study/" + at.Study, OneValue: valueKey + at.Value}[at.View]
	return atlas.Thing{Key: name, Name: t.Called(), Sort: t.of.String()}, name != ""
}

// valueKey is before the ID of a value in the name of its notes.
const valueKey = "value/"

// Keyed finds the value that some notes are of (FR-010): Find does not have each of them.
func (t caffeineTopic) Keyed(key string) (Page, bool) {
	id, of := strings.CutPrefix(key, valueKey)
	return Page{Subject: Caffeine, Caffeine: CaffeineAt{View: OneValue, Value: id}}, of && t.Desk.Caffeine.Values.One(id) != nil
}

// Behind says where all of it is from (FR-004).
func (t caffeineTopic) Behind() (heading string, words []string) {
	of := []cited.Words{t.ofThePlant()}
	for _, v := range t.Subjects.Of(subjects.Caffeine) {
		of = append(of, ofSubject(v)...)
	}
	words = []string{
		"Each value stands as its study prints it, with its spread and with what it is of. One chart holds one study and one basis: a figure for a litre, one for a cup and one for a kilogram of beans cannot be compared.",
		"The atoms stand where the record of PubChem puts them. What a study does not say is not given; nothing was filled in.",
		"Milligrams in one capsule, one serving or one cup are an amount. Milligrams in a litre, a millilitre or a kilogram are a concentration: how strong the drink was and not how much was drunk.",
	}
	for _, s := range t.Desk.Caffeine.Studies.All() {
		words = append(words, joined(cmp.Or(s.Authors, s.Name), s.Title)+". "+sourceOf(&s)+", "+s.Address)
	}
	return t.of.String(), append(words, credits.Sources(of)...)
}

// printed is a value as its study prints it, its spread after it.
func printed(v *caffeine.Value) string {
	if v.Spread == "" {
		return v.Printed
	}
	return v.Printed + " ± " + v.Spread
}

// studiesIn is how many studies there are, in words.
func studiesIn(of []*caffeine.Study) string { return fmt.Sprintf("%d studies", len(of)) }

// spelled are the numbers up to nine as a sentence has them; no more is counted in one.
var spelled = []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}
