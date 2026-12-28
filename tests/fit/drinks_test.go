package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/things"
	"inkbrew/internal/ui/paint"
)

// FR-020, FR-021, FR-050, FR-051: the pages of the groups and their lists hold their words, frame no picture
// that is not there and lead to every drink.
func TestDrinksFits(t *testing.T) {
	over(t, func(r rig) {
		for s, sorts := range map[application.Subject][]things.Sort{application.Hot: {things.Plain, things.Milk, things.Spirit}, application.Cold: {things.Steeped, things.Cooled}} {
			r.Show(s)
			page := r.p.Drinks(r.Head(), r.TheDrinks())
			r.Boxes(s.String(), page)
			r.Fits(s.String(), page)
			met := map[int]bool{}
			for i := range r.TheDrinks().Parts {
				r.Show(s)
				r.SeeDrinksOf(i)
				list := r.TheDrinksOfAKind()
				for _, c := range list.Cards {
					r.Letters(c.Name, c.Name+c.Own+c.Place+strings.Join(c.Told, ""))
				}
				r.EachPage(r.Head().Title, func(page int) atlas.Drawn {
					of := r.p.DrinksOfAKind(r.Head(), list, page)
					r.Boxes(r.Head().Title, of)
					for _, spot := range of.Spots {
						if spot.Act == paint.SeeDrink {
							met[spot.At] = true
						}
					}
					return of
				})
			}
			if all := len(r.Wares.Of(sorts...)); len(met) != all {
				t.Errorf("%s: a tap leads to %d of %d drinks", s, len(met), all)
			}
		}
	})
}

// FR-020, FR-052, FR-053: the page of every drink holds all of it, whatever came of asking for its article.
func TestEveryDrinkFits(t *testing.T) {
	const parts = 4
	parted(t, parts, func(r rig, part int) {
		for i, v := range r.Wares.Of(things.Plain, things.Milk, things.Spirit, things.Steeped, things.Cooled) {
			if i%parts != part {
				continue
			}
			r.SeeThing(v.ID)
			of := r.TheDrink()
			r.Letters(v.Title, v.Title+strings.Join(of.Told, "")+strings.Join(of.Beside, "")+of.Credit)
			for _, says := range atlaskit.Coming {
				page := r.p.Drink(r.Head(), of, r.Article() != "", says)
				r.Boxes(v.Title, page)
				r.Fits(v.Title, page)
			}
		}
	})
}
