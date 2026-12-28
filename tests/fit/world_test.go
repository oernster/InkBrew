package fit

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
)

// The world is laid out in some parts done at once, each with its own years and countries.
const worldParts = 4

// check is both checks of a page.
func (r rig) check(what string, d atlas.Drawn) {
	r.Helper()
	r.Boxes(what, d)
	r.Fits(what, d)
}

func (r rig) world() atlas.Drawn {
	return r.p.World(r.Head(), r.TheWorld(r.p.MapRoom(application.HarvestMap)))
}

func (r rig) country(page int) atlas.Drawn {
	return r.p.Country(r.Head(), r.TheCountry(r.p.MapRoom(application.OneCountry)), page, r.Article() != "", says[page%len(says)])
}

// FR-022, FR-023: the map holds its words in every year and as close as it goes.
func TestTheHarvestsFit(t *testing.T) {
	parted(t, worldParts, func(r rig, part int) {
		r.Show(application.World)
		for back := part; back <= r.Growers.Last()-r.Growers.First(); back += worldParts {
			r.Show(application.World)
			r.StepYear(-back)
			r.check(fmt.Sprint("the world in ", r.Year()), r.world())
			r.StepYear(back)
		}
		if part > 0 {
			return
		}
		for room := r.p.MapRoom(application.HarvestMap); r.TheWorld(room).Wider; {
			r.ZoomMap(-1, room)
		}
		for room := r.p.MapRoom(application.HarvestMap); ; r.ZoomMap(1, room) {
			r.Fits("the world, closer", r.world())
			if !r.TheWorld(room).Closer {
				return
			}
		}
	})
}

// FR-024: the list holds its words in any order, on every page and in years at both ends.
func TestTheCountriesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.World)
		r.SeeCountries()
		for _, back := range []int{0, 1, r.Growers.Last() - r.Growers.First()} {
			r.StepYear(-back)
			for _, o := range r.TheCountries().Sorts {
				r.SortCountries(application.CountrySort(o.At))
				of := r.TheCountries()
				r.EachPage(fmt.Sprint("the list by ", o.Name, " in ", r.Year()), func(page int) atlas.Drawn { return r.p.Countries(r.Head(), of, page) })
			}
			r.StepYear(back)
		}
	})
}

// FR-025, FR-026: every country's pages hold their words, with those of any of its places and with
// every page of its moments.
func TestEveryCountryFits(t *testing.T) {
	parted(t, worldParts, func(r rig, part int) {
		for i, c := range r.Growers.All() {
			r.Letters(c.ID, c.Name+c.Full)
			if i%worldParts != part {
				continue
			}
			r.SeeCountry(c.ID)
			r.Boxes(c.Name, r.country(0))
			r.EachPage(c.Name, r.country)
			for _, p := range r.TheCountry(r.p.MapRoom(application.OneCountry)).Places {
				r.SeePlace(p.ID)
				r.Letters(p.ID, p.Name+r.TheCountry(r.p.MapRoom(application.OneCountry)).Told)
				r.Fits(c.Name+": "+p.Name, r.country(0))
			}
			r.SeeAllFigures()
			r.check("the figures of "+c.Name, r.p.Figures(r.Head(), r.TheFigures(), r.Article() != "", says[i%len(says)]))
			r.SeeFit(c.ID)
			r.check("what does not fit of "+c.Name, r.p.Fit(r.Head(), r.TheFit()))
		}
	})
}

// FR-025: whatever place is chosen, its sentences are all on the page.
func TestAChosenPlaceIsTold(t *testing.T) {
	over(t, func(r rig) {
		for _, p := range r.Growers.Places.All() {
			r.SeeCountry(p.Country)
			r.SeePlace(p.ID)
			of := r.TheCountry(r.p.MapRoom(application.OneCountry))
			if !of.Chosen || of.Told != strings.Join(p.Words.Sentences, " ") {
				r.Errorf("%s: %q", p.ID, of.Told)
			}
		}
	})
}
