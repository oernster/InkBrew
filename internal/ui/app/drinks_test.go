package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

func (p drawn) Drinks(h worded.Head, of application.DrinksPage) atlas.Drawn {
	return p.Said(p.Painter.Drinks(h, of), "%s", h.Title)
}

func (p drawn) DrinksOfAKind(h worded.Head, of application.DrinksList, page int) atlas.Drawn {
	return p.Said(p.Painter.DrinksOfAKind(h, of, page), "%s, page %d", h.Title, page)
}

func (p drawn) Drink(h worded.Head, of application.DrinkPage, article bool, says string) atlas.Drawn {
	return p.Said(p.Painter.Drink(h, of, article, says), "a drink: %s, %s", h.Title, says)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestDrinksOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Hot)
	r.Sees("Hot coffee")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("Hot coffee")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Cold))
	r.Sees("Cold coffee")
}

// FR-050, FR-016, FR-052: a group's button opens its list, whose pages turn; a drink opens from there with
// its arrows and what it leads to.
func TestAmongTheDrinks(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Hot)
	r.Sees("Hot coffee")
	r.Does(paint.SeeDrinksOf, 0)
	r.Sees("Hot, coffee alone, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("Hot, coffee alone, page 1")
	r.Does(paint.SeeDrink, 15)
	r.Sees("a drink: Turkish coffee")
	r.Does(atlas.Move, -1)
	r.Sees("a drink: Ristretto")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("Hot, coffee alone, page -1")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("Hot coffee")
	r.Does(paint.SeeDrink, 8)
	r.Sees("a drink: Espresso")
	r.Does(paint.SeeDrinkWay, 0)
	r.Sees("list The recipes: Espresso")
}

// FR-051: cold brew leads to its way of brewing.
func TestFromTheColdDrinks(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cold)
	r.Sees("Cold coffee")
	r.Does(paint.SeeColdWay, 0)
	r.Sees("brewer Cold brew steeping")
}
