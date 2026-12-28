package shot

import (
	"inkbrew/internal/application"
	"inkbrew/internal/ui/paint"
)

// drinksShots are the pages of the hot drinks and the cold ones.
func drinksShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Hot)
	add("hot", p.Drinks(d.Head(), d.TheDrinks()))
	d.SeeGroup("hot-milk")
	add("hot-list", p.DrinksOfAKind(d.Head(), d.TheDrinksOfAKind(), 0))
	d.SeeThing("cappuccino")
	add("drink", p.Drink(d.Head(), d.TheDrink(), true, ""))
	d.Show(application.Cold)
	add("cold", p.Drinks(d.Head(), d.TheDrinks()))
	d.SeeGroup("cold-cooled")
	add("cold-list", p.DrinksOfAKind(d.Head(), d.TheDrinksOfAKind(), 0))
	d.SeeThing("suada")
	add("drink-cold", p.Drink(d.Head(), d.TheDrink(), true, ""))
}
