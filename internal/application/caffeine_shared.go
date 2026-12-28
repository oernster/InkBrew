package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"inkbrew/internal/domain/caffeine"
)

// sharedBy is what all the values of a chart share (FR-057); where they are of two ways of brewing, then
// what each way has of its own. Of the coffee it says too what the study does not give.
func sharedBy(all []*caffeine.Value) (rows []atlas.Row) {
	var missing []string
	for _, g := range allGiven {
		switch same, ok := g.shared(all); {
		case ok && same != "":
			rows = append(rows, atlas.Plain(g.name, same))
		case ok && slices.Contains([]string{itsCoffee.name, itsRoast.name, itsGrind.name}, g.name):
			missing = append(missing, strings.ToLower(g.name))
		case !ok && g.together != "":
			rows = brewedWith(rows, byWay(all, g))
		}
	}
	if n := len(missing); n > 0 {
		row := atlas.Plain(text.Capital(missing[0]), NotGiven)
		if n > 1 {
			row.Label = text.Capital(strings.Join(missing[:n-1], ", ") + " and " + missing[n-1])
		}
		rows = append(rows, row)
	}
	return rows
}

// brewedWith adds what each way of brewing has of its own to some rows. The water of one goes with its coffee:
// "Cold, coffee in water: 300 g in 5000 mL".
func brewedWith(rows, ways []atlas.Row) []atlas.Row {
	for _, w := range ways {
		dose := slices.IndexFunc(rows, func(r atlas.Row) bool { return r.Label == w.Label && r.Note == itsDose.together })
		if w.Note != itsWater.together || dose < 0 {
			rows = append(rows, w)
			continue
		}
		both := rows[dose].Value + " in " + w.Value
		rows[dose].Note, rows[dose].Value, rows[dose].Short = "coffee in water", both, both
	}
	return rows
}

// byWay is a part that each of two ways of brewing has one of: "Cold, steeped at: 21 to 25 °C"; nothing
// where there are more ways and none for a way that has more than one. What the names of the bars say is not said again.
func byWay(all []*caffeine.Value, g given) (rows []atlas.Row) {
	const two = 2
	ways := map[string][]*caffeine.Value{}
	var order []string
	for _, v := range all {
		w := howBrewed(v).short
		if len(ways[w]) == 0 {
			order = append(order, w)
		}
		ways[w] = append(ways[w], v)
	}
	inName := slices.ContainsFunc(namingOf(all).own, func(o given) bool { return o.name != "" && o.name == g.name })
	if len(order) != two || inName {
		return nil
	}
	for _, w := range order {
		one, same := g.shared(ways[w])
		note := g.together
		if g.name == itsTime.name || g.name == itsHeat.name {
			note = howBrewed(ways[w][0]).how + " " + note
		}
		if same && one != "" {
			rows = append(rows, atlas.Row{Label: text.Capital(w), Note: note, Value: one, Short: one})
		}
	}
	return rows
}

// decaffeinated says which of the capsules hold little.
func decaffeinated(all []*caffeine.Value) string {
	low := 0
	for _, v := range all {
		if v.Decaf {
			low++
		}
	}
	return text.Capital(spelled[low]) + " capsules hold less than 5 mg: the decaffeinated ones."
}

// What stands on the page of a study beside its chart.
const (
	strongIsNotMuch = "A strong drink can still hold little caffeine: these figures tell nothing of the size of a cup."
	muchIsNotStrong = "An amount tells nothing of how strong the drink was."
	beanIsNoCup     = "They tell nothing of how much of it a cup holds."
	foodIsNoCup     = "What 100 g of it holds tells nothing of how much a cup holds."
	theirColours    = "The light blue bars were brewed cold, the striped ones for longer; the orange ones were brewed hot."
	perDryIsNoCup   = "This is what the brew drew out of the coffee: it tells nothing of how strong the drink was."
	aTapOnABar      = "A tap on a bar opens its value."
	theirMarks      = "The letters are the paper's own marks."
	volumesDiffer   = "Volumes differ from capsule to capsule."
)

// inPerCent is how the note of a value has a spread that is given beside no ±.
const inPerCent = "relative SD"

// spreadWords say what the line across the end of a bar is.
func spreadWords(v *caffeine.Value, many bool) string {
	line := "The line across the end of each bar is the spread"
	if many {
		line = "The spread"
	}
	switch {
	case strings.Contains(v.Note, inPerCent):
		return "The paper gives the spread in per cent: it stands with each value."
	case v.Spread == "":
		return "The source gives no spread for these values."
	case v.SpreadIs == "":
		return line + ". The paper never says what its ± is."
	case many:
		return line + " is the " + v.SpreadIs + "."
	}
	return line + ": the " + v.SpreadIs + "."
}

// ofSort says what values of this sort cannot tell (FR-059).
func ofSort(s *caffeine.Study, v *caffeine.Value) string {
	switch {
	case s.Bean:
		return beanIsNoCup
	case v.PerDry():
		return perDryIsNoCup
	case s.Journal == "":
		return foodIsNoCup
	case v.Amount():
		return muchIsNotStrong
	}
	return strongIsNotMuch
}

// ofTheirOwn says whose coffee it is: that of a study or that of a table.
func ofTheirOwn(s *caffeine.Study, words string) string {
	if s.Journal == "" {
		return strings.Replace(words, "study", "table", 1)
	}
	return words
}

// asSentence is a note as a sentence.
func asSentence(note string) string { return text.Capital(strings.TrimSuffix(note, ".")) + "." }

// studyWords are the passages of a study's page.
func studyWords(s *caffeine.Study, all []*caffeine.Value, many bool) (out []string) {
	v := all[0]
	capsules := s.ID == theCapsules
	out = []string{spreadWords(v, many)}
	if capsules {
		out[0] += " " + decaffeinated(all)
		out = append(out, theirMarks)
	}
	if v.Kind != "" {
		out = append(out, "Each value was "+v.Kind+".")
	}
	if v.Note != "" && !slices.ContainsFunc(all, func(o *caffeine.Value) bool { return o.Note != v.Note }) {
		out = append(out, asSentence(v.Note))
	}
	if many && slices.Contains(fillsOf(all), ColdBar) {
		out = append(out, theirColours)
	}
	yours, last := ofTheirOwn(s, notYours), ofSort(s, v)
	if capsules {
		yours += " " + volumesDiffer
	}
	if !many {
		last += " " + aTapOnABar
	}
	return append(out, yours, last)
}
