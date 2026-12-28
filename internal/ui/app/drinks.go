package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// drinksPainter draws the pages of the hot drinks and the cold ones.
type drinksPainter interface {
	Drinks(h worded.Head, of application.DrinksPage) atlas.Drawn
	DrinksOfAKind(h worded.Head, of application.DrinksList, page int) atlas.Drawn
	Drink(h worded.Head, of application.DrinkPage, article bool, says string) atlas.Drawn
}

func (a *pages) drinks(p Painter, says string) atlas.Drawn {
	h, at := a.desk.Head(), a.desk.Page().Hot
	if a.desk.Page().Subject == application.Cold {
		at = a.desk.Page().Cold
	}
	switch at.View {
	case application.DrinksOfAKind:
		return p.DrinksOfAKind(h, a.desk.TheDrinksOfAKind(), a.view.page)
	case application.OneDrink:
		return p.Drink(h, a.desk.TheDrink(), a.desk.Article() != "", says)
	}
	return p.Drinks(h, a.desk.TheDrinks())
}

// drinksTap answers a tap on one of them. Each opens the first page of what it leads to.
func (a *pages) drinksTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeeDrink:
		a.desk.SeeDrinkAt(s.At)
	case paint.SeeDrinksOf:
		a.desk.SeeDrinksOf(s.At)
	case paint.SeeColdWay:
		a.desk.SeeColdWay(s.At)
	case paint.SeeDrinkWay:
		a.desk.SeeDrinkWay(s.At)
	}
}
