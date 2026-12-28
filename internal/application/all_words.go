package application

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// Passage is some words under a label, which is empty where they say alone what they are of.
type Passage struct{ Label, Words string }

// allWords are the words of a record, those under a label of their own last.
func allWords(words []cited.Words, some ...[]told.Aside) []cited.Words {
	out := slices.Clone(words)
	for _, a := range slices.Concat(some...) {
		out = append(out, a.Words)
	}
	return out
}

// ofSubject and ofThing are all the words of one of those.
func ofSubject(s *subjects.Subject) []cited.Words { return allWords(s.Words, s.Also, s.Differ) }
func ofThing(v *things.Thing) []cited.Words       { return allWords(v.Words, v.Also) }
