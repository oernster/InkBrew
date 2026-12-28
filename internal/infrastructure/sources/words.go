// Package sources is what the app has built in, by the sources it names. Only cmd/packbrew uses it,
// never the app.
package sources

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/infrastructure/sources"

	"inkbrew/internal/infrastructure/packed"
)

// quoted gathers the sentences by what they are of.
type quoted []sources.Told

func (q *quoted) add(of string, some ...cited.Words) {
	for _, w := range some {
		if len(w.Sentences) > 0 {
			*q = append(*q, sources.Told{Of: of, Words: w})
		}
	}
}

func (q *quoted) aside(of string, some ...[]told.Aside) {
	for _, group := range some {
		for _, a := range group {
			q.add(of, a.Words)
		}
	}
}

// Words are all the sentences of others built in, wherever they stand.
func Words(all packed.All) []sources.Told {
	var q quoted
	for _, v := range all.Growers.Places.All() {
		q.add(v.ID, v.Words)
	}
	for _, v := range all.Species.All() {
		q.add(v.ID, v.Words...)
		q.aside(v.ID, v.Differ)
	}
	for _, v := range all.Subjects.All() {
		q.add(v.ID, v.Words...)
		q.aside(v.ID, v.Also, v.Differ)
	}
	for _, v := range all.Wares.All() {
		if s := v.Shortened; s != nil {
			q.add(v.ID, cited.Words{Sentences: []string{s.Whole}, From: s.Words.From})
		}
		q.add(v.ID, v.Words...)
		q.aside(v.ID, v.Also)
	}
	for _, v := range all.Wares.Recipes.All() {
		q.add(v.ID, cited.Words{Sentences: v.Words, From: v.From})
	}
	for _, v := range all.Wares.Printed.All() {
		q.add(v.ID, cited.Words{Sentences: v.Words, From: v.From})
	}
	for _, v := range all.Mechanisms.All() {
		for _, s := range v.Stages {
			q.add(v.ID, s.Words...)
		}
	}
	for _, v := range all.Moments.All() {
		q.add(v.ID, v.Words...)
		q.aside(v.ID, v.Also)
	}
	for _, v := range all.People.All() {
		q.add(v.ID, v.Words...)
		q.aside(v.ID, v.Also)
	}
	for _, v := range all.Customs.All() {
		q.add(v.ID, v.Words...)
		q.aside(v.ID, v.Also)
	}
	return q
}

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles, then
// those of other pages.
func Passages(all packed.All) (articles map[string]passage.Passage, pages map[string]cited.Words) {
	return sources.Passages(Words(all))
}
