package application

import (
	"cmp"
	"slices"
	"strings"

	"inkbrew/internal/domain/caffeine"
)

// StudiesPage is the list of the studies that measured the drink or of those that measured the bean, those
// of most values first (FR-056). First is the place of the one last looked at.
type StudiesPage struct {
	Tabs  []string
	Bean  bool
	Rows  []StudyRow
	First int
	Words []string
}

// StudyRow is one of them: who and what it measured, what its values are told for, whether they are an
// amount or a concentration and how many there are.
type StudyRow struct {
	Name, What, Per, Sort string
	Values                int
}

// studiesOf are the studies of the drink or of the bean, sorted by how many values they have and then by
// name.
func (d *Desk) studiesOf(bean bool) []*caffeine.Study {
	of := d.Caffeine.Studies.Where(func(s *caffeine.Study) bool { return s.Bean == bean })
	slices.SortStableFunc(of, func(a, b *caffeine.Study) int {
		return cmp.Or(cmp.Compare(len(d.Caffeine.Of(b.ID)), len(d.Caffeine.Of(a.ID))), cmp.Compare(a.Name, b.Name))
	})
	return of
}

// studiesBeside are the studies of the list a study is in, with its place there.
func (d *Desk) studiesBeside(s *caffeine.Study) ([]*caffeine.Study, int) {
	of := d.studiesOf(s.Bean)
	return of, slices.Index(of, s)
}

// TheStudies is that page.
func (d *Desk) TheStudies() StudiesPage {
	at := d.page.Caffeine
	of := StudiesPage{Bean: at.InTheBean, Words: []string{"No two bases can be compared.", "Most values first.", "Every value is of its study's coffee, not of your cup."}}
	for _, bean := range []bool{false, true} {
		where := map[bool]string{false: "In the cup, ", true: "In the bean, "}[bean]
		of.Tabs = append(of.Tabs, where+strings.Fields(studiesIn(d.studiesOf(bean)))[0])
	}
	for i, s := range d.studiesOf(at.InTheBean) {
		all := d.Caffeine.Of(s.ID)
		of.Rows = append(of.Rows, StudyRow{Name: s.Name, What: s.What, Per: s.Per, Sort: sortOf(all[0]), Values: len(all)})
		if s.ID == at.Study {
			of.First = i
		}
	}
	return of
}

// SeeStudyAt opens the study in place i of the list showing.
func (d *Desk) SeeStudyAt(i int) { d.SeeStudy(d.studiesOf(d.page.Caffeine.InTheBean)[i].ID) }

// What a value is (FR-059).
const (
	anAmount        = "amount"
	aConcentration  = "concentration"
	fromDryCoffee   = "from 100 g of dry coffee"
	theFood         = "the food described"
	beanItself      = "the bean"
	theDrink        = "the drink"
	foodAsDescribed = "food as described"
)

// sortOf says whether a value is an amount or a concentration.
func sortOf(v *caffeine.Value) string {
	if v.Amount() {
		return anAmount
	}
	return aConcentration
}

// isOf is what a chart of values like this one shows, as "Caffeine in mg/L of the drink".
func isOf(s *caffeine.Study, v *caffeine.Value) string {
	const amount = "Caffeine in mg "
	basis := firstOf(v.Basis, ",")
	switch {
	case v.Amount() && v.PerDry():
		return amount + fromDryCoffee
	case v.Amount():
		return amount + "in one " + strings.TrimPrefix(basis, "one ")
	case s.Bean:
		return "Caffeine in " + v.Unit + " of " + beanItself
	case basis == foodAsDescribed:
		return "Caffeine in " + v.Unit + " of " + theFood
	}
	return "Caffeine in " + v.Unit + " of " + theDrink
}
