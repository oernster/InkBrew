package theme

import "testing"

// FR-066, NFR-COLOUR-001: a mark whose moment is listed has another colour than the rest.
func TestTheMarksOfALineOfTime(t *testing.T) {
	t.Parallel()
	if wrong := distinct(White, Black, Rule, Dated, Listed); wrong != "" {
		t.Error(wrong)
	}
}
