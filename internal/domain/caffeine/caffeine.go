// Package caffeine is what was measured of it, study by study, with its molecule and the ways of taking
// it out.
package caffeine

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"inkbrew/internal/domain/told"
)

// Study is a paper or a food table. What is what it measured in a few words; Per what its values are
// told for, as "in 1 L of the drink"; Bean says that it measured beans. Year is 0 where it has none.
type Study struct {
	ID, Name, Authors   string
	Year                int
	Title, Journal, DOI string
	Address, Licence    string
	What, Per, Unit     string
	Bean                bool
}

// Value is one that a study gives: Printed as it stands there, Value to draw it by. Spread is what stands
// after its ± and SpreadIs what that is, empty where the paper never says. Count is how many times it was
// measured and CountIs what was counted. Basis is what the value is of. Kind is empty where it was measured, else how its
// authors worked it out. What the source does not give is empty.
type Value struct {
	ID, Study, Where          string
	Value                     float64
	Printed, Spread, SpreadIs string
	Range, Unit, Basis        string
	Method, Sample, Species   string
	Roast, Grind, Dose, Water string
	Made, Time, Heat          string
	Count, CountIs, Analysis  string
	Decaf                     bool
	Kind, Note                string
}

// How the units that are of a volume go into milligrams in 100 mL.
var inHundred = map[string]float64{"mg/L": 0.1, "mg/100 mL": 1, "mg/mL": 100}

// InHundred is the value in milligrams in 100 mL; false where it is of no volume.
func (v *Value) InHundred() (float64, bool) {
	by, of := inHundred[v.Unit]
	return v.Value * by, of
}

// drawnFrom is the basis of what a brew drew out of its dry coffee.
const drawnFrom = "dry coffee used, drawn into the brew"

// PerDry says that a value is of the dry coffee that a brew was made with.
func (v *Value) PerDry() bool { return v.Basis == drawnFrom }

// Amount says that a value is how much there was, as in a serving, not how strong it was (FR-059).
func (v *Value) Amount() bool { return v.PerDry() || v.Unit == "mg/serving" || v.Unit == "mg/cup" }

// Gap is a drink with no sound value, with why (FR-061).
type Gap struct {
	ID, Name string
	Words    []string
	See      []told.Ref
}

// Fraction is a part of an espresso as it ran: its mass in grams, how much had run through at its
// middle and what one gram of it held, caffeine in milligrams and solids in grams.
type Fraction struct {
	Part                           int
	Mass, Middle, Caffeine, Solids float64
}

// Run is an espresso that was caught part by part: its flow in grams a second, the setting of the grinder
// and the heat of the water in degrees Celsius. Repeat tells those alike apart.
type Run struct {
	Flow, Grind, Heat float64
	Repeat            int
	Parts             []Fraction
}

// Atom is one of a molecule's by its number, with where it stands; Bond joins two of them.
type Atom struct {
	N    int
	Sign string
	X, Y float64
}

type Bond struct{ From, To, Order int }

// Molecule is one as its source lays it out.
type Molecule struct {
	ID, Name, Formula string
	Atoms             []Atom
	Bonds             []Bond
	From              cited.Source
}

// Atom is that of a number; nil for none.
func (m *Molecule) Atom(n int) *Atom {
	if i := slices.IndexFunc(m.Atoms, func(a Atom) bool { return a.N == n }); i >= 0 {
		return &m.Atoms[i]
	}
	return nil
}

// Solvent is what takes caffeine out. Subject is the ID of what tells how.
type Solvent struct{ ID, Name, Formula, Subject string }

// List is all of it.
type List struct {
	Studies   *keyed.List[Study]
	Values    *keyed.List[Value]
	Gaps      *keyed.List[Gap]
	Runs      []Run
	Molecules *keyed.List[Molecule]
	Solvents  *keyed.List[Solvent]
}

// New is a list of what was measured.
func New(studies []Study, values []Value, gaps []Gap, runs []Run, molecules []Molecule, solvents []Solvent) *List {
	return &List{
		Studies: keyed.New(studies, func(s *Study) string { return s.ID }), Values: keyed.New(values, func(v *Value) string { return v.ID }),
		Gaps: keyed.New(gaps, func(g *Gap) string { return g.ID }), Runs: runs,
		Molecules: keyed.New(molecules, func(m *Molecule) string { return m.ID }), Solvents: keyed.New(solvents, func(s *Solvent) string { return s.ID }),
	}
}

// Of are the values of a study.
func (l *List) Of(study string) []*Value {
	return l.Values.Where(func(v *Value) bool { return v.Study == study })
}

// Bases are what the values of a study are of, each once: one chart holds one of them alone (FR-057).
func (l *List) Bases(study string) (out []string) {
	for _, v := range l.Of(study) {
		if !slices.Contains(out, v.Basis) {
			out = append(out, v.Basis)
		}
	}
	return out
}
