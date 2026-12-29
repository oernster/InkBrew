package sources

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"inkbrew/internal/infrastructure/packed"
)

// cookbook opens the name of a page of the one other wiki.
const cookbook = "Wikibooks: "

// FR-003, FR-011, FR-020: every sentence built in is whole and has nothing of its page's own about it;
// every photograph has its maker, a licence that lets it be passed on and its page. A line of what goes into a recipe is
// no sentence.
func TestTheWordsAreClean(t *testing.T) {
	t.Parallel()
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range Words(all) {
		wrong := atlaskit.Faults(w.Words)
		if strings.HasPrefix(w.From.Name, cookbook) && w.From.Revision > 0 {
			wrong = slices.DeleteFunc(wrong, func(s string) bool { return s == "no source" })
		}
		if all.Wares.Recipes.One(w.Of) != nil {
			wrong = slices.DeleteFunc(wrong, func(s string) bool { return s == "no end" })
		}
		if len(wrong) > 0 {
			t.Errorf("%s has %q: %q", w.Of, wrong, w.Sentences)
		}
	}
	for _, s := range Shots(all) {
		if wrong := atlaskit.Unfit(s.Picture); len(wrong) > 0 {
			t.Errorf("%s: %q of %+v", s.Key, wrong, s.Picture)
		}
	}
}
