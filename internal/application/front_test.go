package application_test

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/gallery"
	commonkit "remarkablepro-common/testkit"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/customs"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/growers"
	"inkbrew/internal/domain/measured"
	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/people"
	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
	"inkbrew/testkit"
)

// over is a desk with these customs, one photograph and nothing else.
func over(all ...customs.Custom) *Desk {
	return Open(Sources{
		Growers: growers.New(nil, nil, nil, nil), Species: species.New(nil), Subjects: subjects.New(nil), Measured: measured.New(nil, nil, nil, nil), Wares: things.New(nil, nil, nil), Groups: groups.New(nil),
		Mechanisms: mechanisms.New(nil, nil, nil, nil, nil), Caffeine: caffeine.New(nil, nil, nil, nil, nil, nil), Moments: moments.New(nil), People: people.New(nil), Customs: customs.New(all),
		Gallery: gallery.New([]gallery.Photograph{{ID: "pot", Shows: "A pot"}}),
	}, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// FR-019: every brewer, drink, plant and custom with a photograph and words that fit comes once
// before any comes twice, whatever the clock says; a date gives the same one on every start.
func TestTheCoffeeOfTheDay(t *testing.T) {
	t.Parallel()
	const least, most = 8 * 7, 200 // days: eight weeks, then more than there are
	for _, start := range []dates.Date{testkit.Today, {Year: 1969, Month: time.November, Day: 3}, {}} {
		d := opened()
		seen, sorts, turn := map[string]bool{}, map[string]bool{}, 0
		for n := range most {
			d.own.Day = start.AddDays(n)
			of := d.TheFront().Day
			if again := opened(); n == 0 {
				again.own.Day = start
				same(t, "another start of the same day", again.TheFront().Day, of)
			}
			if seen[string(of.ID)] && turn == 0 {
				turn = n
			}
			sort, _ := of.ID.Of()
			seen[string(of.ID)], sorts[sort] = true, true
			same(t, "what is said of "+string(of.ID), of.Name != "" && of.Told != "" && of.Caption != "" && d.Gallery.One(of.Shown) != nil, true)
			same(t, "its page is there", d.SeeRef(of.ID), true)
		}
		same(t, "none came twice before the last", turn, len(seen))
		same(t, "enough of them for eight weeks", len(seen) >= least, true)
		same(t, "every sort has its day", len(sorts), 4)
	}
}

// FR-019: what is told of it; where nothing has all it takes there is none.
func TestWhatIsToldOfTheDay(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 40)
	told := func(some ...string) customs.Custom {
		return customs.Custom{ID: "a", Name: "Coffee", Native: "kahve", Where: "Turkey", Photographs: []string{"none", "pot"}, Words: []cited.Words{{Sentences: some}}}
	}
	same(t, "the day", over(told(long, "More of it.")).TheFront().Day, DayTile{ID: "custom/a", Name: "Coffee", Under: "kahve, Turkey", Shown: "pot", Caption: "A pot", Told: long + " More of it."})
	same(t, "no sentence after one that is too long", over(told(long, strings.Repeat("b", 200), "c.")).TheFront().Day.Told, long)
	same(t, "no sentence that leans on one before it", over(told("It "+long, long, "It is old.")).TheFront().Day.Told, long+" It is old.")
	bare := told(long)
	bare.Photographs = nil
	untold := told(long)
	untold.Words = nil
	for what, one := range map[string]customs.Custom{"no photograph": bare, "no words": untold, "little told": told("Old it is."), "a long start": told(strings.Repeat("a", 201))} {
		same(t, what, over(one).TheFront().Day, DayTile{})
	}
}

// FR-001, FR-022: the drawings of the tiles are made of what is built in; the map has a country for
// each that harvested coffee in the last year known.
func TestWhatTheTilesShow(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	for s, many := range map[Subject]int{Plant: 2, Bean: 4, Grinding: 2, Brewing: 3, Hot: 2, Cold: 2} {
		same(t, s.String(), len(of.Faces[s]), many)
		same(t, "each is held", len(d.Gallery.Held(of.Faces[s])), many)
	}
	room := image.Pt(400, 250)
	drawn := of.Grown.On(room)
	same(t, "the countries that grew it", len(drawn.Counts), len(d.Growers.Growing(d.Growers.Last())))
	same(t, "Brazil", drawn.Counts["BR"], 1)
	same(t, "the middle of the map", drawn.Outlines != nil && drawn.Width == room.X && drawn.Height == room.Y, true)
	same(t, "a mark for each moment", len(of.Years), len(d.Moments.Dated()))
	same(t, "the molecule", len(of.Molecule.Atoms) > 0, true)
	same(t, "the foot", of.Foot, "Green: countries that grew coffee in 2024, FAO. Each photograph is credited on its own page.")
	bare := over().TheFront()
	same(t, "nothing where nothing is built in", bare.Molecule == nil && len(bare.Faces[Plant]) == 0 && !slices.Contains(bare.Under, ""), true)
}
