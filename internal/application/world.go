package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"

	"inkbrew/internal/domain/growers"
)

// WorldView is a page of this subject. What is kept has its number, so a new one goes at the end.
type WorldView int

const (
	HarvestMap WorldView = iota
	AllCountries
	OneCountry
	CountryFigures // what it harvested and sent abroad, by year
	CountryFit     // what of those figures does not fit together (FR-026)
	worldViews
)

// CountrySort is what the list of the countries is sorted by (FR-024).
type CountrySort int

const (
	ByHarvest CountrySort = iota
	ByArea
	ByYield
	ByName
	countrySorts
)

// WorldAt is where the reader is among the countries. Year is the one shown, 0 for the last there
// is; Map the part of the world shown and Near that of the country's own map, the zero one for how
// each opens. Country is the ID of the one last looked at, Place that of the place in it whose words
// are shown; empty for none.
type WorldAt struct {
	View      WorldView
	Year      int
	Sort      CountrySort
	Country   string
	Map, Near geography.View
	Place     string
}

// with is at gone to the page from is on: what that page does not show stays as the reader left
// it (FR-009).
func (at WorldAt) with(from WorldAt) WorldAt {
	at.View = from.View
	switch from.View {
	case HarvestMap:
		at.Year, at.Map = from.Year, from.Map
	case AllCountries:
		at.Year, at.Sort = from.Year, from.Sort
	default:
		at.Country, at.Near, at.Place = from.Country, from.Near, from.Place
	}
	return at
}

// worldTopic is the desk as this subject uses it.
type worldTopic struct{ ofOne }

func (t worldTopic) at() *WorldAt { return &t.page.World }

func (t worldTopic) Basis() string { return sourced }

func (t worldTopic) Mend(p *Page) {
	at := &p.World
	if t.Growers.One(at.Country) == nil {
		at.Country, at.Near = "", geography.View{}
	}
	if of := t.Growers.Places.One(at.Place); of == nil || of.Country != at.Country {
		at.Place = ""
	}
	if at.View < 0 || at.View >= worldViews || at.View > AllCountries && at.Country == "" {
		at.View = HarvestMap
	}
	if at.Year < t.Growers.First() || at.Year >= t.Growers.Last() {
		at.Year = 0
	}
	if at.Sort < 0 || at.Sort >= countrySorts {
		at.Sort = ByHarvest
	}
}

func (t worldTopic) Enter() { t.at().View = HarvestMap }

// Lead goes from a country to the list and from there to the map.
func (t worldTopic) Lead() {
	if at := t.at(); at.View > AllCountries {
		at.View = AllCountries
	} else {
		at.View = HarvestMap
	}
}

// onCountry is the country whose page shows; nil on the map and on the list.
func (d *Desk) onCountry() *growers.Country {
	if at := d.page.World; at.View > AllCountries {
		return d.Growers.One(at.Country)
	}
	return nil
}

// countriesName is the title of the list.
const countriesName = "Countries"

func (t worldTopic) Heading() string {
	if c := t.onCountry(); c != nil {
		return c.Name
	}
	if t.at().View == AllCountries {
		return countriesName
	}
	return World.String()
}

func (t worldTopic) Called() string {
	name := t.Heading()
	switch at := t.at(); at.View {
	case CountryFigures:
		return name + ": its figures"
	case CountryFit:
		return name + ": harvest and exports"
	case OneCountry:
		return name
	default:
		if at.Year != 0 {
			return fmt.Sprintf("%s, %d", name, at.Year)
		}
		return name
	}
}

// Where the figures and the maps are from (FR-003).
const (
	ofFAO   = "FAO, FAOSTAT, CC BY 4.0."
	ofEarth = "Outlines: Natural Earth, public domain."
)

func (t worldTopic) Credits() string {
	switch t.at().View {
	case AllCountries:
		return "Harvest, area, yield and exports of green coffee: " + ofFAO
	case OneCountry:
		says := "Harvest: " + ofFAO
		if of := t.wordsOf(t.at().Country); len(of) > 0 {
			says += " Places and words: " + credits.Line(of) + "."
		}
		if t.onCountry().Outline {
			says += " " + ofEarth
		}
		return says
	case CountryFigures, CountryFit:
		return "Figures of green coffee: " + ofFAO
	}
	return "Harvests: " + ofFAO + " " + ofEarth
}

// wordsOf are those of a country's places.
func (d *Desk) wordsOf(country string) (out []cited.Words) {
	for _, p := range d.Growers.Of(country) {
		out = append(out, p.Words)
	}
	return out
}

// Reading is the article about the coffee of the country showing.
func (t worldTopic) Reading() string {
	if c := t.onCountry(); c != nil {
		return credits.Article(c.Name, t.wordsOf(c.ID))
	}
	return ""
}

// Step goes to the country before or after, round from the last to the first.
func (t worldTopic) Step(n int) {
	if t.onCountry() == nil {
		return
	}
	at := t.at()
	at.Country, at.Near = t.Growers.Beside(at.Country, n), geography.View{}
}

func (t worldTopic) Matter() (atlas.Thing, bool) {
	c := t.onCountry()
	if c == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "country/" + c.ID, Name: c.Name, Sort: "Country"}, true
}

// Entries are the countries, by the names FAO has for them too, then the places in them.
func (t worldTopic) Entries() (out []atlas.Findable[Page]) {
	for _, c := range t.Growers.All() {
		of := atlas.Findable[Page]{Name: c.Name, Under: "Country that grew coffee", Page: Page{Subject: World, World: WorldAt{View: OneCountry, Country: c.ID}}}
		if c.Full != "" {
			of.Also = []string{c.Full}
		}
		out = append(out, of)
	}
	for _, p := range t.Growers.Places.All() {
		out = append(out, atlas.Findable[Page]{
			Name: p.Name, Under: "Place in " + t.Growers.One(p.Country).Name, Page: Page{Subject: World, World: WorldAt{View: OneCountry, Country: p.Country, Place: p.ID}},
		})
	}
	return out
}

// readOn is the day the figures, the words and the registers were read.
const readOn = "28 December 2026"

func (t worldTopic) Behind() (heading string, words []string) {
	var places []cited.Words
	for _, p := range t.Growers.Places.All() {
		places = append(places, p.Words)
	}
	var apart, names []string
	for _, c := range t.Growers.Where(func(c *growers.Country) bool { return !c.Outline }) {
		apart = append(apart, c.Name)
	}
	for _, n := range t.Growers.Names.All() {
		names = append(names, fmt.Sprintf("%s (%s, %s, %s)", n.Name, t.Growers.One(n.Country).Name, n.Register, n.Date))
	}
	words = []string{
		"Harvest, area, yield and exports of green coffee are those of FAO: FAOSTAT, Production, Crops and livestock products and Trade, Crops and livestock products, https://www.fao.org/faostat/, CC BY 4.0. FAO does not endorse InkBrew. They were read on " + readOn + ".",
		fmt.Sprintf("They run from %d to %d. FAO marks each as official, estimated, worked out by FAO or from another body; a page says which where one is not official. A year with no figure is not known and is never written as 0.", t.Growers.First(), t.Growers.Last()),
		"China, mainland and Taiwan are countries of their own in these figures, as FAO has them. The world's harvest is FAO's own total: nothing is added up here.",
		"Not drawn on a map, for want of an outline: " + strings.Join(apart, ", ") + ". " + ofEarth,
		"The places are those that an article on the coffee of a country names; there are more. A place that its source tells of only in the past is marked so.",
	}
	if len(names) > 0 {
		words = append(words, "Names that only the coffee of a place may bear, each with its country, its register and the date there: "+strings.Join(names, "; ")+".")
	}
	return World.String(), append(words, credits.Sources(places)...)
}
