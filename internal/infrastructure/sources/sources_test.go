package sources

import (
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/infrastructure/sources"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/customs"
	"inkbrew/internal/domain/growers"
	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/people"
	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
	"inkbrew/internal/infrastructure/packed"
)

const wikiAt = "https://en.wikipedia.org/w/index.php?oldid=7"

var (
	wiki  = cited.Source{Name: cited.FromWiki + "Pot", Address: wikiAt, Licence: "CC BY-SA 4.0", Revision: 7}
	paper = cited.Source{Name: "A paper, 2020", Address: "https://doi.org/10.1/a", Licence: "CC BY 4.0"}
	shot  = cited.Picture{File: "A|b.jpg", Address: "https://commons.wikimedia.org/wiki/File:A", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
)

// built is a small app with one of each. Every place a sentence may stand has one, by its
// number; every tells how many.
func built() (all packed.All, every int) {
	next := func() cited.Words {
		every++
		return cited.Words{Sentences: []string{strconv.Itoa(every) + "."}, From: wiki}
	}
	some := func() []cited.Words { return []cited.Words{next()} }
	aside := func() []told.Aside { return []told.Aside{{Label: "a", Words: next()}} }
	first := next()
	first.From = paper
	free := shot
	free.Licence, free.LicenceAddress = "Public domain", ""
	source := func(name string) cited.Source {
		return cited.Source{Name: name, Address: "https://example.com/" + name, Licence: "CC0"}
	}
	return packed.All{
		Growers: growers.New(nil, []growers.Place{{ID: "hill", Words: next()}}, nil, []growers.Country{{}}),
		Species: species.New([]species.Species{{ID: "arabica", Words: some(), Differ: aside()}}),
		Subjects: subjects.New([]subjects.Subject{{ID: "cherry", Words: some(), Also: aside(), Differ: aside(), Facts: []told.Fact{{From: source("Afact")}}, Table: &subjects.Table{From: source("Atable")},
			Formula: &subjects.Formula{From: source("Aformula")}}, {ID: "bare"}}),
		Wares: things.New([]things.Thing{{ID: "moka", Words: []cited.Words{first}, Also: aside(), Facts: []told.Fact{{From: source("Athing")}}}},
			[]things.Recipe{{ID: "r", Words: next().Sentences, From: wiki}}, []things.Printed{{ID: "p", Words: next().Sentences, From: wiki}}),
		Mechanisms: mechanisms.New([]mechanisms.Mechanism{{ID: "moka", Stages: []mechanisms.Stage{{Words: some()}, {}}}}, nil, nil, nil, nil),
		Caffeine: caffeine.New([]caffeine.Study{{ID: "s", Name: "Loud, 2020", Title: "On coffee", Address: "https://doi.org/10.1/s", Licence: "CC BY 4.0"}}, nil, nil, nil,
			[]molecules.Molecule{{ID: "c", From: source("Amolecule")}}, nil),
		Moments: moments.New([]moments.Moment{{ID: "first", Words: some(), Also: aside(), Patent: &moments.Patent{Number: "US2", Address: "https://example.com/2"}}}),
		People:  people.New([]people.Person{{ID: "loud", Words: some(), Also: aside(), LifeFrom: source("Alife")}}),
		Customs: customs.New([]customs.Custom{{ID: "home", Words: some(), Also: aside()}}),
		Gallery: gallery.New([]gallery.Photograph{{ID: "pot", Shows: "A pot", Picture: shot}, {ID: "house", Shows: "A house", Picture: free, Part: []int{1, 2, 3, 4}}}),
	}, every
}

// FR-011: every sentence built in is one that is checked, wherever it stands.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	all, every := built()
	articles, pages := Passages(all)
	if n := sources.Sentences(articles); n != every-1 || len(pages) != 1 {
		t.Errorf("%d sentences of articles and %d of pages, of %d", n, len(pages), every)
	}
	for who, p := range articles {
		if p.Article != "Pot" || p.Revision != 7 {
			t.Errorf("%s is held to %v", who, p)
		}
	}
}

// FR-003: every photograph is made; the credits name each with its maker and licence, then every
// article, paper, patent and table once.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	all, _ := built()
	if some := Shots(all); len(some) != 2 || some[0].Key != "pot" || some[1].Part.Empty() || !some[0].Part.Empty() {
		t.Errorf("the photographs are %+v", some)
	}
	text := Credits(all)
	for _, want := range []string{
		`| A pot | [A\|b.jpg](https://commons.wikimedia.org/wiki/File:A) | Somebody | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |`,
		"| A house |", "| Somebody | Public domain, cropped |", "- [Pot](" + wikiAt + ")\n", "[A paper, 2020](", "[Afact](", "[Atable](", "[Aformula](", "[Athing](", "[Amolecule](", "[Alife](", "[Patent US2](", "[Loud, 2020: On coffee](",
		"[Lee and Chang, npj Science of Food, 2026](", "[FilterCoffee, commit 1062daa](",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Count(text, "[Pot](") != 1 {
		t.Error("a source is named twice")
	}
}
