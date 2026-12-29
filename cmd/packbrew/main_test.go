package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"inkbrew/internal/infrastructure/packed"
)

const (
	aPage    = "https://example.com/pots"
	aPicture = "https://example.com/pot.jpg"
)

// bench is a packer of two drinks and a photograph, written as the files of the data are. Each plant
// is a pair of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: shared.Page{Title: "Pot", Plain: "Apotholdscoffee."}, At: map[string]string{aPage: "<p>It was made of clay.</p>", aPicture: shot}}
	written := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...)
	files := map[string]string{}
	for _, name := range packed.Lists {
		files[name] = "[]"
	}
	files[packed.ThingsFile] = written.Replace(`[{"ID": "pot", "Sort": "hot", "Photographs": ["pot"],
"Words": [{"Sentences": ["A pot holds coffee."], "From": {"Name": "Wikipedia: Pot", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}}]},
{"ID": "jar", "Sort": "hot", "Words": [{"Sentences": ["It was made of clay."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}]}]`)
	files[packed.PhotographsFile] = written.Replace(`[{"ID": "pot", "Shows": "A pot", "Picture": {"File": "Pot.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`)
	all, err := packed.Read(os.DirFS(sourcekit.Files(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-003, FR-011: a good list passes each part, makes its photographs alone and writes its credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "pot", Credit: "| A pot | "}.Passes(t, p.Holding, p.parts())
}

// FR-011: whatever its source does not have stops the part that checks it, with the name of what it is
// of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "pot", Plant: []string{"A pot holds coffee.", "A pot holds tea."}},
		"a revision":          {Part: "articles", Of: "pot", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {Part: "pages", Of: "jar", Plant: []string{"It was made of clay.", "It was made of wax."}},
		"a page":              {Part: "pages", Of: "nothing is at", Plant: []string{aPage, aPage + "2"}},
		"a picture's sum":     {Part: "photographs", Of: "pot", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "pot", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
}

// FR-018: the fonts have every letter of what is built in, so none is drawn as a box: each string of
// each list is held to them.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "a pot (\u58fa)")
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for name, list := range map[string]any{
		"countries": all.Growers.All(), "regions": all.Growers.Places.All(), "names": all.Growers.Names.All(), "species": all.Species.All(), "subjects": all.Subjects.All(), "degrees": all.Measured.Degrees.All(), "roasts": all.Measured.Roasts.All(),
		"grinds": all.Measured.Grinds.All(), "cone": all.Measured.Cone.All(), "things": all.Wares.All(), "recipes": all.Wares.Recipes.All(), "figures": all.Wares.Printed.All(), "groups": all.Groups.All(), "mechanisms": all.Mechanisms.All(),
		"roles": all.Mechanisms.Roles.All(), "studies": all.Caffeine.Studies.All(), "values": all.Caffeine.Values.All(), "gaps": all.Caffeine.Gaps.All(), "molecules": all.Caffeine.Molecules.All(), "solvents": all.Caffeine.Solvents.All(),
		"moments": all.Moments.All(), "people": all.People.All(), "customs": all.Customs.All(), "gallery": all.Gallery.All(),
	} {
		raw, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		var of any
		if err := json.Unmarshal(raw, &of); err != nil {
			t.Fatal(err)
		}
		words := spoken(of, nil)
		seen += len(words)
		held(name, words...)
	}
	for _, m := range all.Mechanisms.All() {
		for _, s := range all.Mechanisms.Drawn(m.ID) {
			held(m.ID, s.Name)
			for _, l := range s.Labels {
				held(m.ID, l.Words)
			}
		}
	}
	if seen == 0 {
		t.Error("no words are held to the fonts")
	}
}

// unseen are the fields that no page writes: the addresses and the names of files.
var unseen = map[string]bool{"Address": true, "File": true, "Copy": true, "LicenceAddress": true, "Whole": true}

// spoken is every string in some data that a page may write.
func spoken(of any, words []string) []string {
	switch v := of.(type) {
	case string:
		return append(words, v)
	case []any:
		for _, x := range v {
			words = spoken(x, words)
		}
	case map[string]any:
		for name, x := range v {
			if !unseen[name] {
				words = spoken(x, words)
			}
		}
	}
	return words
}
