package packed

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/growers"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// bare are the things of which no photograph is held and nothing is drawn: their pages have no place
// for a picture.
var bare = []string{
	"caffecrema", "doppio", "handgrinder", "handpresso", "karsk", "kopipot", "marocchino", "redeye", "touba",
}

// FR-020: whatever has neither a photograph nor a drawing is known by name, so that none gets an empty
// box unseen; the exchange of 1882 shows no picture of another year.
func TestWhatIsNotHeld(t *testing.T) {
	t.Parallel()
	all := load(t)
	var none []string
	for _, v := range all.Wares.All() {
		if v.Mechanism == "" && v.Cup == nil && len(v.Photographs) == 0 {
			none = append(none, v.ID)
		}
	}
	if slices.Sort(none); !slices.Equal(none, bare) {
		t.Errorf("nothing shows %q", none)
	}
	if m := all.Moments.One("new-york-coffee-exchange"); m == nil || len(m.Photographs) > 0 {
		t.Errorf("the exchange is %+v", m)
	}
}

// FR-020: no photograph is cut to a scrap of itself; each who has a portrait or a house has one
// that is so called.
func TestThePhotographsAreLargeEnough(t *testing.T) {
	t.Parallel()
	const least = 300
	all := load(t)
	for _, p := range all.Gallery.All() {
		img, err := Picture(p.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		if size := img.Bounds().Size(); max(size.X, size.Y) < least {
			t.Errorf("%s is only %v", p.ID, size)
		}
	}
	for _, p := range all.People.All() {
		if (p.Photograph != "") != (p.Face != p.House) {
			t.Errorf("%s: %q shows a face %t, a house %t", p.ID, p.Photograph, p.Face, p.House)
		}
	}
}

// FR-011: a shortened sentence is that of its source but for what its marks stand for.
func TestAShortenedSentence(t *testing.T) {
	t.Parallel()
	seen := 0
	for _, v := range load(t).Wares.All() {
		if v.Shortened == nil {
			continue
		}
		seen++
		rest := v.Shortened.Whole
		for _, part := range strings.Split(v.Shortened.Words.Sentences[0], "[...]") {
			_, after, held := strings.Cut(rest, strings.TrimSpace(part))
			if rest = after; !held {
				t.Errorf("%s: its source has no %q", v.ID, part)
			}
		}
		if rest != "" {
			t.Errorf("%s: %q is left out with no mark", v.ID, rest)
		}
	}
	if seen != 1 {
		t.Errorf("%d are shortened", seen)
	}
}

// FR-022, FR-023, FR-026: the harvests are FAO's, year by year; a year with no figure is not known.
func TestTheHarvests(t *testing.T) {
	t.Parallel()
	const first, last, highest = 1961, 2024, 4
	all := load(t).Growers
	if all.First() != first || all.Last() != last || len(all.Growing(last)) != 78 {
		t.Errorf("%d to %d with %d in the last", all.First(), all.Last(), len(all.Growing(last)))
	}
	if f, ok := all.One("BR").Harvest.In(last); !ok || growers.Step(f.Value) != highest {
		t.Errorf("Brazil harvested %+v", f)
	}
	_, before := all.One("NI").Harvest.In(last - 1)
	if _, now := all.One("NI").Harvest.In(last); !before || now {
		t.Errorf("Nicaragua is known in %d: %v, in %d: %v", last-1, before, last, now)
	}
	republic := all.One("CF")
	if f, _ := republic.Harvest.In(last); f.Flag.Said() == "official" || !republic.FewExports(last) {
		t.Errorf("the Central African Republic: %+v", f)
	}
	if n := len(all.Where(func(c *growers.Country) bool { return c.FewExports(last) })); n == 0 || n > len(all.Growing(last))/2 {
		t.Errorf("%d countries hardly export", n)
	}
}

// FR-027: the world's harvest is FAO's own row; China is the mainland alone.
func TestNothingIsCountedTwice(t *testing.T) {
	t.Parallel()
	all := load(t).Growers
	if f, ok := all.World.Harvest.In(all.Last()); !ok || all.World.Name != "World" || f.Value <= 0 {
		t.Errorf("the world is %q with %+v", all.World.Name, f)
	}
	if n := len(all.Where(func(c *growers.Country) bool {
		return strings.HasPrefix(c.Name, "China")
	})); n != 1 {
		t.Errorf("%d rows are China's", n)
	}
}

// FR-033, FR-038: where sources differ both are told; the civet is told of with its cage.
func TestBothSidesAreTold(t *testing.T) {
	t.Parallel()
	all := load(t)
	if len(all.Species.One("arabica").Differ) == 0 || len(all.Subjects.One("peaberry").Differ) == 0 {
		t.Error("a difference is told from one side")
	}
	for _, v := range all.Subjects.All() {
		var said []string
		for _, w := range v.Words {
			said = append(said, w.Sentences...)
		}
		if text := strings.ToLower(strings.Join(said, " ")); strings.Contains(text, "luwak") && !strings.Contains(text, "cage") {
			t.Errorf("%s is told of with no word of the cages", v.ID)
		}
	}
}

// FR-036, FR-037, FR-041: the measured roasts and grinds are whole and in order.
func TestTheMeasurements(t *testing.T) {
	t.Parallel()
	const darkest = 480 // degrees Fahrenheit
	all := load(t).Measured
	for _, r := range all.Roasts.All() {
		for i, p := range r.Points {
			if p.Moment == "" || i > 0 && p.Seconds <= r.Points[i-1].Seconds {
				t.Errorf("%s: %+v", r.ID, p)
			}
		}
	}
	for _, g := range all.Grinds.All() {
		if !slices.IsSorted(g.Sizes) || len(g.Sizes) == 0 {
			t.Errorf("%s has %d sizes", g.ID, len(g.Sizes))
		}
	}
	degrees := all.Degrees.All()
	if a, z := degrees[0], degrees[len(degrees)-1]; a.ID != "unroasted" || z.Fahrenheit != darkest {
		t.Errorf("from %+v to %+v", a, z)
	}
}

// FR-040, FR-042, FR-050, FR-051, FR-063: each brewer, grinder, drink and principle is of one
// group; a principle of none is led to by another.
func TestEachIsOfOneGroup(t *testing.T) {
	t.Parallel()
	all := load(t)
	member := map[string]int{}
	for _, g := range all.Groups.All() {
		for _, m := range g.Members {
			member[g.On+" "+m]++
		}
	}
	hold := func(on, id string) {
		if n := member[on+" "+id]; n != 1 {
			t.Errorf("%s is in %d groups of %s", id, n, on)
		}
	}
	on := map[things.Sort]string{
		things.Brewer: groups.Brewing, things.Tool: groups.Brewing, things.Grinder: groups.Grinding, things.Plain: groups.Hot, things.Milk: groups.Hot, things.Spirit: groups.Hot, things.Steeped: groups.Cold, things.Cooled: groups.Cold,
	}
	for _, v := range all.Wares.All() {
		if of, there := on[v.Sort]; there {
			hold(of, v.ID)
		} else if v.Sort != things.Part {
			t.Errorf("%s is a %s", v.ID, v.Sort)
		}
	}
	seen := map[told.Ref]bool{}
	for _, v := range all.Subjects.All() {
		for _, r := range v.See {
			seen[r] = true
		}
	}
	for _, v := range all.Subjects.Of(subjects.Science) {
		if !seen[told.Ref("subject/"+v.ID)] {
			hold(groups.Science, v.ID)
		}
	}
}

// FR-048, FR-053: a recipe steeped cold says a temperature of at most 5 °C; a cup is filled only by
// proportions that a source gives.
func TestTheRecipesAndTheCups(t *testing.T) {
	t.Parallel()
	all, cold := load(t).Wares, 0
	for _, r := range all.Recipes.All() {
		of := all.One(r.Of)
		if of == nil || !r.Cold || of.Sort != things.Steeped && of.ID != "coldbrewer" && of.ID != "colddrip" {
			continue
		}
		if cold++; !slices.Contains([]string{"1 °C", "2 °C", "3 °C", "4 °C", "5 °C"}, r.Heat) {
			t.Errorf("%s is made at %q", r.ID, r.Heat)
		}
	}
	if cold == 0 {
		t.Error("no recipe is steeped cold")
	}
	for _, v := range all.All() {
		if v.Cup == nil {
			continue
		}
		for _, p := range v.Cup.Parts {
			if p.Name == "" || p.Share <= 0 && p.Note == "" {
				t.Errorf("%s holds %+v", v.ID, p)
			}
		}
	}
}

// FR-055: the molecule has 8 atoms of carbon, 4 of nitrogen and 2 of oxygen.
func TestTheMolecule(t *testing.T) {
	t.Parallel()
	signs := map[string]int{}
	for _, a := range load(t).Caffeine.Molecules.All()[0].Atoms {
		signs[a.Sign]++
	}
	if signs["C"] != 8 || signs["N"] != 4 || signs["O"] != 2 {
		t.Errorf("it has %v", signs)
	}
}

// FR-056 to FR-058: every value is of a study and says what it is of; what is counted is said where a
// count is; a study has a value.
func TestAValueIsNeverAlone(t *testing.T) {
	t.Parallel()
	all := load(t).Caffeine
	for _, v := range all.Values.All() {
		if v.Where == "" || (v.Count == "") != (v.CountIs == "") || v.SpreadIs != "" && v.Spread == "" {
			t.Errorf("%s: %+v", v.ID, v)
		}
	}
	for _, s := range all.Studies.All() {
		if len(all.Of(s.ID)) == 0 || s.Address == "" || s.Licence == "" || s.What == "" {
			t.Errorf("%s: %+v", s.ID, s)
		}
	}
}

// FR-066 to FR-070: the moments stand by date with each sort among them; a legend is called one; a
// house is never a face.
func TestThePast(t *testing.T) {
	t.Parallel()
	all := load(t)
	seen, last := map[string]bool{}, 0
	for _, m := range all.Moments.Dated() {
		if m.Year < last {
			t.Errorf("%s is of %d, after %d", m.ID, m.Year, last)
		}
		last = m.Year
	}
	for _, m := range all.Moments.All() {
		seen[m.Sort], seen[m.Region] = true, true
	}
	for _, s := range slices.Concat(moments.Sorts, moments.Regions) {
		if !seen[s] {
			t.Errorf("nothing is of %q", s)
		}
	}
	if p := all.People.One("kaldi"); p == nil || !p.Legend {
		t.Errorf("Kaldi is %+v", p)
	}
	if p := all.People.One("arbuckle"); p == nil || p.Face || !p.House {
		t.Errorf("Arbuckle is %+v", p)
	}
	for _, c := range all.Customs.All() {
		if c.Name == "" || len(c.Words) == 0 {
			t.Errorf("%s: %+v", c.ID, c)
		}
	}
}
