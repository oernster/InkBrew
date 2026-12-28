package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/subjects"
)

// CaffeineView is a page of this subject. What is kept has its number, so a new one goes at the end.
type CaffeineView int

const (
	TheCaffeine   CaffeineView = iota
	OneOfCaffeine              // a subject of its own words
	AllStudies
	OneStudy
	OneValue
	ThroughEspresso // part by part
	WhatIsMissing   // drinks with no sound value
	TakingItOut     // which decaf.go has, with the next
	OneWayOut
	caffeineViews
)

// CaffeineAt is where the reader is about caffeine. Told is the ID of the subject of its own words
// last looked at, Way that of one of decaffeination, Study that of a study and Value that of a
// value. InTheBean lists the studies of beans; Basis is the place of what the chart of a study is of
// among the study's own (FR-057); MostFirst puts the highest bar first. Run is the place of the
// espresso shown, counted from the one the page opens on.
type CaffeineAt struct {
	View                    CaffeineView
	Told, Way, Study, Value string
	InTheBean               bool
	Basis                   int
	MostFirst               bool
	Run                     int
}

// onDecaffeination says that decaf.go has the page.
func (at CaffeineAt) onDecaffeination() bool { return at.View == TakingItOut || at.View == OneWayOut }

// with is at gone to the page from is on: what that page does not show stays (FR-009).
func (at CaffeineAt) with(from CaffeineAt) CaffeineAt {
	at.View = from.View
	switch from.View {
	case OneOfCaffeine:
		at.Told = from.Told
	case AllStudies:
		at.InTheBean = from.InTheBean
	case OneStudy:
		at.Study, at.Basis, at.MostFirst, at.Value = from.Study, from.Basis, from.MostFirst, from.Value
	case OneValue:
		at.Value = from.Value
	case ThroughEspresso:
		at.Run = from.Run
	case OneWayOut:
		at.Way = from.Way
	}
	return at
}

// caffeineTopic is the desk as this subject uses it.
type caffeineTopic struct{ ofOne }

func (t caffeineTopic) at() *CaffeineAt { return &t.page.Caffeine }

func (t caffeineTopic) Basis() string {
	if v := t.at().View; v == TheCaffeine || v == OneOfCaffeine {
		return sourced
	}
	return measuredHere
}

func (t caffeineTopic) Mend(p *Page) {
	at, all := &p.Caffeine, t.Desk.Caffeine
	at.Told = t.subjectOf(at.Told, []subjects.Sort{subjects.Caffeine})
	at.Way = t.subjectOf(at.Way, []subjects.Sort{subjects.Decaffeination})
	if all.Studies.One(at.Study) == nil {
		at.Study = ""
	}
	if at.Basis < 0 || at.Basis >= len(all.Bases(at.Study)) {
		at.Basis = 0
	}
	if all.Values.One(at.Value) == nil {
		at.Value = ""
	}
	if at.Run < 0 || at.Run >= len(all.Runs) {
		at.Run = 0
	}
	if at.View < 0 || at.View >= caffeineViews ||
		at.View == OneOfCaffeine && at.Told == "" || at.View == OneStudy && at.Study == "" || at.View == OneValue && at.Value == "" || at.View == OneWayOut && at.Way == "" {
		at.View = TheCaffeine
	}
}

func (t caffeineTopic) Enter() { t.at().View = TheCaffeine }
func (t caffeineTopic) Lead()  { t.at().View = TheCaffeine }

// told, study and value are what the pages of one thing are of.
func (t caffeineTopic) told() *subjects.Subject { return t.Subjects.One(t.at().Told) }
func (t caffeineTopic) study() *caffeine.Study  { return t.Desk.Caffeine.Studies.One(t.at().Study) }
func (t caffeineTopic) value() *caffeine.Value  { return t.Desk.Caffeine.Values.One(t.at().Value) }

// Step goes to the subject of caffeine, the study or the value before or after. The subjects go round;
// at an end of the others there is nowhere to go.
func (t caffeineTopic) Step(n int) {
	at := t.at()
	switch at.View {
	case OneOfCaffeine:
		at.Told = t.Subjects.Of(subjects.Caffeine)[t.among(n)].ID
	case OneStudy:
		if all, i := t.studiesBeside(t.study()); i+n >= 0 && i+n < len(all) {
			t.SeeStudy(all[i+n].ID)
		}
	case OneValue:
		if all, i := t.valuesBeside(t.value()); i+n >= 0 && i+n < len(all) {
			at.Value = all[i+n].ID
		}
	}
}

// among is the place of the subject n further on, round the end.
func (t caffeineTopic) among(n int) int {
	all := t.Subjects.Of(subjects.Caffeine)
	return (slices.Index(all, t.told()) + n + len(all)) % len(all)
}

// SeeStudies lists the studies of the drink or those of the bean.
func (d *Desk) SeeStudies(inTheBean bool) {
	d.SeeCaffeine(AllStudies)
	d.page.Caffeine.InTheBean = inTheBean
}

// SeeTheStudies lists the studies again, those of the study or the value showing.
func (d *Desk) SeeTheStudies() {
	at := d.page.Caffeine
	bean := at.InTheBean
	switch at.View {
	case OneStudy:
		bean = d.Caffeine.Studies.One(at.Study).Bean
	case ThroughEspresso, WhatIsMissing:
		bean = false
	}
	d.SeeStudies(bean)
}

// Entries are the subjects of caffeine, the studies and the pages of no one thing (FR-014).
func (t caffeineTopic) Entries() (all []atlas.Findable[Page]) {
	page := func(at CaffeineAt) Page { return Page{Subject: Caffeine, Caffeine: at} }
	list := t.Desk.Caffeine
	add := func(name, under string, at CaffeineAt, also ...string) {
		all = append(all, atlas.Findable[Page]{Name: name, Under: under, Also: also, Page: page(at)})
	}
	for _, v := range t.Subjects.Of(subjects.Caffeine) {
		add(v.Title, t.of.String(), CaffeineAt{View: OneOfCaffeine, Told: v.ID})
	}
	add(inTheCup, studiesIn(t.studiesOf(false)), CaffeineAt{View: AllStudies})
	add(inTheBean, studiesIn(t.studiesOf(true)), CaffeineAt{View: AllStudies, InTheBean: true})
	add(throughOne, atlas.HowMany(len(list.Runs), "run"), CaffeineAt{View: ThroughEspresso})
	add(whatIsMissing, atlas.HowMany(len(list.Gaps.All()), "drink"), CaffeineAt{View: WhatIsMissing})
	for _, s := range list.Studies.All() {
		add(s.Name, s.What, CaffeineAt{View: OneStudy, Study: s.ID}, s.Authors, s.Title, studyTitle(&s, len(list.Of(s.ID))))
	}
	return append(all, t.decafEntries()...)
}
