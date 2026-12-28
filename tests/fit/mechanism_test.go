package fit

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"inkbrew/testkit"
)

// mechanismParts is how many parts the stages of a layout are laid out in at once.
const mechanismParts = 4

// FR-011, FR-044, FR-045: every stage of every mechanism holds its words, whose letters the font has, whatever came of
// asking for its article; each number has a name and the page says that nothing is to scale.
func TestMechanismFits(t *testing.T) {
	parted(t, mechanismParts, func(r rig, part int) {
		for i, m := range testkit.Sources().Mechanisms.All() {
			if i%mechanismParts != part {
				continue
			}
			r.SeeMechanism(m.ID)
			for n, st := range testkit.Sources().Mechanisms.Drawn(m.ID) {
				what, of := fmt.Sprintf("%s, stage %d", m.ID, n+1), r.TheMechanism()
				if of.Stage != n || of.Drawn.Name != st.Name {
					r.T.Fatalf("%s: stage %d shows", what, of.Stage+1)
				}
				if len(of.Drawn.Labels) == 0 || len(of.Notes) == 0 {
					r.T.Errorf("%s has no names or does not say what it is", what)
				}
				for _, l := range of.Drawn.Labels {
					if r.Letters(what, l.Words); l.Words == "" {
						r.T.Errorf("%s: a number with no name", what)
					}
				}
				r.Letters(what, strings.Join(slices.Concat(of.Said, of.Notes), " "))
				for _, says := range atlaskit.Coming {
					drawn := r.p.Mechanism(r.Head(), of, says)
					r.Boxes(what, drawn)
					r.Fits(what, drawn)
				}
				r.Move(1)
			}
		}
	})
}
