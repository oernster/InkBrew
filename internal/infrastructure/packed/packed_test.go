package packed

import (
	"encoding/hex"
	"errors"
	"slices"
	"strconv"
	"testing"
	"testing/fstest"

	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// load is what is built in.
func load(t *testing.T) All {
	t.Helper()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-030, FR-042, FR-044, FR-046, FR-056, FR-061, FR-069, FR-070: what is built in reads and holds
// together, as many of each as the research has; every photograph is there in both sizes.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all, stages := load(t), 0
	for _, m := range all.Mechanisms.All() {
		stages += len(all.Mechanisms.Drawn(m.ID))
	}
	for what, c := range map[string]struct{ got, want int }{
		"countries": {len(all.Growers.All()), 85}, "regions": {len(all.Growers.Places.All()), 156}, "protected names": {len(all.Growers.Names.All()), 32},
		"species": {len(all.Species.All()), 134}, "subjects": {len(all.Subjects.All()), 177}, "varieties": {len(all.Subjects.Of(subjects.Variety)), 28},
		"degrees of roast": {len(all.Measured.Degrees.All()), 11}, "measured roasts": {len(all.Measured.Roasts.All()), 4}, "grinds": {len(all.Measured.Grinds.All()), 3},
		"things": {len(all.Wares.All()), 118}, "brewers": {len(all.Wares.Of(things.Brewer)), 37}, "recipes": {len(all.Wares.Recipes.All()), 59},
		"mechanisms": {len(all.Mechanisms.All()), 23}, "stages": {stages, 45}, "studies": {len(all.Caffeine.Studies.All()), 18}, "values": {len(all.Caffeine.Values.All()), 270},
		"gaps": {len(all.Caffeine.Gaps.All()), 3}, "runs": {len(all.Caffeine.Runs), 48}, "moments": {len(all.Moments.All()), 190}, "people": {len(all.People.All()), 35},
		"customs": {len(all.Customs.All()), 17}, "photographs": {len(all.Gallery.All()), 234},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	for _, p := range all.Gallery.All() {
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
}

// folder is a whole set of empty lists with one file in the place of its own.
func folder(name, body string) fstest.MapFS {
	in := fstest.MapFS{}
	for _, f := range Lists {
		in[f] = &fstest.MapFile{Data: []byte("[]")}
	}
	in[name] = &fstest.MapFile{Data: []byte(body)}
	return in
}

// record is a folder with one record, called a, whose other fields are given.
func record(name, fields string) fstest.MapFS {
	if fields != "" {
		fields = ", " + fields
	}
	return folder(name, `[{"ID": "a"`+fields+`}]`)
}

// drawn is a mechanism of one stage, with a role and a style of a line; key is what it names.
func drawn(key, stages string) fstest.MapFS {
	in := folder(MechanismsFile, `[{"ID": "moka", "Key": ["`+key+`"], "Stages": [{"Name": "a"}]}]`)
	in[RolesFile] = &fstest.MapFile{Data: []byte(`[{"ID": "metal", "Pattern": "plain"}]`)}
	in[LinesFile] = &fstest.MapFile{Data: []byte(`[{"ID": "water"}]`)}
	in[Geometry+"/moka.json"] = &fstest.MapFile{Data: []byte(stages)}
	return in
}

// Files that are missing, no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	for what, in := range map[string]fstest.MapFS{
		"a moment":  record(MomentsFile, `"Region": "Europe", "Sort": "making", "Date": "1900"`),
		"a drawing": drawn("metal", `[{"Name": "a", "Surfaces": [{"Role": "metal", "Pattern": "plain"}], "Lines": [{"Style": "water", "Points": [[0, 0], [1, 1]]}]}]`),
		"a page":    record(SubjectsFile, `"Sort": "part", "See": ["page/grinds", "subject/a"]`),
	} {
		if _, err := Read(in); err != nil {
			t.Errorf("good data, %s: %v", what, err)
		}
	}
	surface := func(of string) fstest.MapFS { return drawn("metal", `[{"Name": "a", "Surfaces": [`+of+`]}]`) }
	line := func(of string) fstest.MapFS { return drawn("metal", `[{"Name": "a", "Lines": [`+of+`]}]`) }
	for what, in := range map[string]fstest.MapFS{
		"no files": {}, "no data": folder(ThingsFile, "{"), "a misspelt field": record(ThingsFile, `"Nmae": "a"`),
		"a year without its flag": record(CountriesFile, `"Harvest": {"Years": [2000], "Values": [1]}`), "a region of no country": record(RegionsFile, ""), "a region of another": record(RegionsFile, `"Country": "b"`),
		"a name of no register": record(ProtectedFile, ""), "an area of a species": record(SpeciesFile, `"Areas": [{"Country": "b"}]`), "no sort": record(SubjectsFile, ""), "a sort": record(SubjectsFile, `"Sort": "b"`),
		"a child": record(SubjectsFile, `"Sort": "part", "Children": ["b"]`), "a photograph": record(SubjectsFile, `"Sort": "part", "Photographs": ["b"]`), "a page there is not": record(SubjectsFile, `"Sort": "part", "See": ["page/b"]`),
		"a page of no sort": record(SubjectsFile, `"Sort": "part", "See": ["a"]`), "a sentence it has not": record(SubjectsFile, `"Sort": "part", "Shows": [0]`), "a source read on no day": record(ReadingsFile, ""),
		"a short row":                 record(SubjectsFile, `"Sort": "part", "Table": {"Heads": ["b"], "Rows": [[]]}`),
		"a degree with no photograph": record(DegreesFile, ""), "a size without its share": record(GrindsFile, `"Sizes": [1]`), "a group of nothing": record(GroupsFile, ""), "a member": record(GroupsFile, `"On": "hot", "Members": ["b"]`),
		"a principle": record(GroupsFile, `"On": "science", "Members": ["b"]`), "a thing of no sort": record(ThingsFile, ""), "a mechanism": record(ThingsFile, `"Sort": "brewer", "Mechanism": "b"`),
		"a cup from nowhere": record(ThingsFile, `"Sort": "hot", "Cup": {}`), "what is not poured": record(ThingsFile, `"Sort": "hot", "Cup": {"Basis": "b", "Parts": [{"Fill": "sand"}]}`),
		"a recipe of nothing": record(RecipesFile, `"Of": "b", "MadeFor": "book"`), "a recipe for nobody": record(RecipesFile, ""), "figures of nothing": record(FiguresFile, ""), "a role with no pattern": record(RolesFile, ""),
		"a pattern of no tile": record(RolesFile, `"Pattern": "water"`), "no drawing": record(MechanismsFile, ""), "too few stages": drawn("metal", "[]"), "another stage": drawn("metal", `[{"Name": "b"}]`),
		"a role in the key": drawn("wood", `[{"Name": "a"}]`), "a role": surface(`{"Role": "wood", "Pattern": "plain"}`), "a pattern": surface(`{"Role": "metal", "Pattern": "stars"}`),
		"a style": line(`{"Style": "rope", "Points": [[0, 0], [1, 1]]}`), "a line of one point": line(`{"Style": "water", "Points": [[0, 0]]}`),
		"a value of no study": record(ValuesFile, `"Printed": "1", "Unit": "mg", "Basis": "b"`), "a value of nothing": record(ValuesFile, ""), "a way out": record(SolventsFile, ""),
		"a loose bond": record(MoleculesFile, `"Bonds": [{"From": 1, "To": 2}]`), "a gap that leads nowhere": record(GapsFile, `"See": ["thing/b"]`), "an event of no sort": record(MomentsFile, `"Region": "Europe", "Date": "1900"`),
		"a legend told as an event": record(MomentsFile, `"Region": "Europe", "Date": "1900", "Sort": "making", "Legend": true`), "a face unseen": record(PeopleFile, `"Face": true`),
		"a moment of a person": record(PeopleFile, `"Moments": ["b"]`), "a custom of no country": record(CustomsFile, ""),
	} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
	for what, in := range map[string]fstest.MapFS{"a country with no outline": record(CountriesFile, `"Outline": true`), "nothing": {}} {
		if _, err := withOutlines(Read(in)); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
}

// FR-044: every stage has what a page of it needs: colours that are colours, names and a key. No
// sentence of a source tells of the third stage of the AeroPress.
func TestTheDrawings(t *testing.T) {
	t.Parallel()
	all := load(t).Mechanisms
	var untold []string
	for _, m := range all.All() {
		for i, s := range all.Drawn(m.ID) {
			if s.Name == "" || len(s.Surfaces) == 0 || len(s.Labels) == 0 || len(all.KeyTo(&m, i)) == 0 || s.Frame == [4]float64{} {
				t.Errorf("%s: stage %q has %d surfaces and %d labels", m.ID, s.Name, len(s.Surfaces), len(s.Labels))
			}
			if len(m.Stages[i].Words) == 0 {
				untold = append(untold, m.ID+" "+strconv.Itoa(i+1))
			}
			for _, p := range s.Surfaces {
				if raw, err := hex.DecodeString(p.Colour); err != nil || len(raw) != 3 || len(p.Shapes) == 0 {
					t.Errorf("%s: %s is %q", m.ID, p.Name, p.Colour)
				}
			}
		}
	}
	if !slices.Equal(untold, []string{"aeropress 3"}) {
		t.Errorf("no words for %q", untold)
	}
	if len(all.Tiles) != len(mechanisms.Tiled) {
		t.Errorf("%d patterns of the app's own", len(all.Tiles))
	}
}
