package application

import (
	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/laboratory"
)

// LaboratoryView is a page of this subject. What is kept has its number, so a new one goes at the end.
type LaboratoryView int

const (
	AllExperiments LaboratoryView = iota
	TheRatio
	TheExtraction
	TheAmount
	TheDilution
	laboratoryViews
)

// experiments are the page of each by the name that a record gives it, in the order they are listed
// (FR-071).
var experiments = []struct {
	id   string
	view LaboratoryView
}{{"ratio", TheRatio}, {"yield", TheExtraction}, {"amount", TheAmount}, {"dilution", TheDilution}}

// LaboratoryAt is where the reader is among the experiments, with the settings of each. Value is the
// ID of the measured value that the first cup of TheAmount was set to, SecondValue that of the
// second; each is empty for one of the reader's own. ToSecond says which cup the next one is for.
type LaboratoryAt struct {
	View       LaboratoryView
	Ratio      laboratory.RatioSet
	Extraction laboratory.ExtractionSet
	Amount     laboratory.AmountSet
	Dilution   laboratory.DilutionSet
	Value      string

	SecondValue string `json:",omitempty"`
	ToSecond    bool   `json:",omitempty"`
}

// mended is at with the first settings in the place of a set that is past a limit.
func (at LaboratoryAt) mended() LaboratoryAt {
	if !at.Ratio.Holds() {
		at.Ratio = laboratory.FirstRatio
	}
	if !at.Extraction.Holds() {
		at.Extraction = laboratory.FirstExtraction
	}
	if !at.Amount.Holds() {
		at.Amount, at.Value, at.SecondValue, at.ToSecond = laboratory.FirstAmount, "", "", false
	}
	if !at.Dilution.Holds() {
		at.Dilution = laboratory.FirstDilution
	}
	if at.View < 0 || at.View >= laboratoryViews {
		at.View = AllExperiments
	}
	return at
}

// with is at gone to the page from is on, with the settings of its experiment alone (FR-009).
func (at LaboratoryAt) with(from LaboratoryAt) LaboratoryAt {
	at.View = from.View
	switch from.View {
	case TheRatio:
		at.Ratio = from.Ratio
	case TheExtraction:
		at.Extraction = from.Extraction
	case TheAmount:
		at.Amount, at.Value, at.SecondValue, at.ToSecond = from.Amount, from.Value, from.SecondValue, from.ToSecond
	case TheDilution:
		at.Dilution = from.Dilution
	}
	return at
}

// takeUp puts the experiments back as they were left when the app was closed.
func (d *Desk) takeUp() {
	kept, err := d.own.Experiments.Read()
	if err != nil {
		d.log.Printf("the experiments: %v", err)
	}
	kept.View = AllExperiments
	d.page.Laboratory = kept.mended()
}

// Set changes the settings of the experiments and keeps them; every step, tap and Reset of an
// experiment goes through it. One that cannot be kept is logged and stands until the app is
// closed.
func (d *Desk) Set(change func(*LaboratoryAt)) {
	was := d.page.Laboratory
	change(&d.page.Laboratory)
	d.keepIf(was)
}

// keepIf keeps the experiments where they are not as they were.
func (d *Desk) keepIf(was LaboratoryAt) {
	now := d.page.Laboratory
	if now == was {
		return
	}
	if err := d.own.Experiments.Write(now); err != nil {
		d.log.Printf("keeping the experiments: %v", err)
	}
}

// Return shows a bookmark; the settings that one of an experiment has are kept as any others.
func (d *Desk) Return(i int) {
	was := d.page.Laboratory
	d.Desk.Return(i)
	d.keepIf(was)
}

// Look opens what a row of a search stands for; an experiment as it was left (FR-009).
func (d *Desk) Look(i int) {
	if p := d.Things()[i].Page; p.Subject == Laboratory {
		d.SeeExperiment(p.Laboratory.View)
		return
	}
	d.Desk.Look(i)
}

// laboratoryTopic is the desk as this subject uses it.
type laboratoryTopic struct{ ofOne }

func (t laboratoryTopic) at() LaboratoryView { return t.page.Laboratory.View }

func (t laboratoryTopic) Heading() string { return labs[t.at()].title }
func (t laboratoryTopic) Called() string  { return labs[t.at()].name }
func (t laboratoryTopic) Credits() string { return labs[t.at()].credit }
func (t laboratoryTopic) Basis() string   { return worked }

// Entries are the experiments.
func (t laboratoryTopic) Entries() (out []atlas.Findable[Page]) {
	for _, e := range experiments {
		at := LaboratoryAt{View: e.view}.mended()
		out = append(out, atlas.Findable[Page]{Name: labs[e.view].name, Under: "Laboratory: an experiment", Also: labs[e.view].also, Page: Page{Subject: Laboratory, Laboratory: at}})
	}
	return out
}

func (t laboratoryTopic) Behind() (heading string, words []string) {
	return t.of.String(), []string{
		"The ratio and the extraction follow the article Coffee extraction, Wikipedia, CC BY-SA 4.0. The amount of caffeine and the dilution follow from what a concentration is.",
		"Every result is worked out on the tablet from what is set. It is rounded once, to at most four digits.",
		"A value of a study that is put into a cup is that of the study's own coffee. " + noAdvice,
	}
}

func (t laboratoryTopic) Mend(p *Page) {
	at := &p.Laboratory
	for _, id := range []*string{&at.Value, &at.SecondValue} {
		if t.Desk.Caffeine.Values.One(*id) == nil {
			*id = ""
		}
	}
	*at = at.mended()
}

func (t laboratoryTopic) Enter() { t.page.Laboratory.View = AllExperiments }
func (t laboratoryTopic) Lead()  { t.page.Laboratory.View = AllExperiments }
