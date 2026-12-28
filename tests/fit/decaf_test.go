package fit

import (
	"testing"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
)

// FR-062: the page of the processes and that of each subject of decaffeination hold their words.
func TestDecafFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeCaffeine(application.TakingItOut)
		r.whole("decaffeination", r.p.Decaf(r.Head(), r.TheDecaf()))
		for _, s := range r.Subjects.Of(subjects.Decaffeination) {
			r.SeeSubject(s.ID)
			r.whole(s.ID, r.p.DecafTold(r.Head(), r.OneWayOutPage(), ""))
		}
	})
}
