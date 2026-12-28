package application

import (
	"cmp"
	"fmt"
	"math"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkbrew/internal/domain/laboratory"
)

// LabExplained is what stands behind an experiment: its formula with what its letters are, what it takes
// for granted and what it leaves out (FR-071). Quoted is a sentence of a source, empty for none.
type LabExplained struct {
	Formula, Letters, Granted, Leaves, Quoted string
}

// FiguresShown is figures under a heading. Marked is the row of what is set now, -1 for none.
type FiguresShown struct {
	Title  string
	Heads  []string
	Rows   [][]string
	Marked int
}

// LaboratoryPage is a page of the subject: the experiments to choose from or one of them with its
// settings, its result, what it draws and what stands behind it.
type LaboratoryPage struct {
	View     LaboratoryView
	Cards    []LabCard
	Settings []Setting
	Label    string // of the result
	Result   string
	Facts    []atlas.Row
	Table    FiguresShown
	Told     LabExplained
	Beside   []LabCard // the other experiments

	Ratio    RatioDrawing
	Drink    DrinkDrawing
	Cups     []CupDrawing // two of them
	Compared string       // how the two stand to each other
	Glasses  GlassesDrawing
}

// LabCard is an experiment on the page of them all.
type LabCard struct {
	View       LaboratoryView
	Name, Asks string
}

// RatioDrawing is one square of coffee beside Water squares as large, the last of them in part.
type RatioDrawing struct {
	Water      float64
	Says, Each string
	One        string // what stands in the square of coffee
	Held       bool
}

// DrinkDrawing is the coffee and what is dissolved of it, in grams, with the share of the drink that
// is no water. Over says that more would be dissolved than there was, with the words that say so.
type DrinkDrawing struct {
	Dry, Dissolved, Share float64
	SaysDry, SaysDrink    string
	SaysDissolved, Short  string
	More                  string // what there is too much of
	Over                  string
}

// CupDrawing is a cup with a mark for each five milligrams. Tall is its height beside that of the
// largest cup there is. From is what the button that puts a value in says.
type CupDrawing struct {
	Name, Volume, Holds, Says, From string
	Tall                            float64
	Marks                           int
}

// GlassesDrawing is a drink, the water that is added and both, each in its share of the last volume.
type GlassesDrawing struct {
	First               float64
	Marks               int
	Before, Added, Both string
	Key, Thin           string // Thin is for a glass with no room for its marks
	Chart               atlas.Chart
}

// labOf is what is said of each experiment.
type labOf struct {
	name, title, asks, credit string
	also                      []string
	told                      LabExplained
}

const (
	drawnForInkBrew = "Drawn for InkBrew."
	extractionFrom  = "Formula: Wikipedia, CC BY-SA 4.0, article Coffee extraction."
	noAdvice        = "It works out what is in a cup and says nothing of how much to drink."
)

var labs = [laboratoryViews]labOf{
	AllExperiments: {name: "Laboratory", title: "Laboratory", credit: drawnForInkBrew + " The drawings of different cards are not to one scale."},
	TheRatio: {
		name: "Ratio", title: "Ratio of coffee to water", asks: "How much water to so much coffee?", credit: extractionFrom, also: []string{"brew ratio"},
		told: LabExplained{
			Formula: "ratio = water / coffee", Letters: "Both in grams. It is written 1:15 and read one to fifteen.",
			Granted: "Water is what is poured in. For espresso the ratio is grams of drink to one gram of coffee.", Leaves: "Grind and time. They do not scale with coffee and water.",
		},
	},
	TheExtraction: {
		name: "Extraction", title: "Extraction", asks: "How much of the coffee is in the drink?", credit: extractionFrom, also: []string{"extraction yield", "strength", "total dissolved solids"},
		told: LabExplained{
			Formula: extractionFormula, Letters: "E extraction in %, m drink, s its solids in %, d dry coffee",
			Granted: "All solids in the drink came out of the coffee.", Leaves: "What stays in the wet grounds is not counted. No one value is right.",
		},
	},
	TheAmount: {
		name: "Amount of caffeine", title: "Amount of caffeine", asks: "How much caffeine is in a cup?", credit: "Formula: concentration is amount through volume, from its definition. " + drawnForInkBrew, also: []string{"concentration"},
		told: LabExplained{
			Formula: "amount = concentration × volume", Letters: "Then divided by 100: the concentration is that of 100 mL.",
			Granted: "The caffeine is spread evenly through the drink. Both cups are drawn to one scale.", Leaves: noAdvice + " A value of a study is of that study's coffee.",
		},
	},
	TheDilution: {
		name: "Dilution", title: "Dilution", asks: "What does more water change?", credit: "Formula: the amount stays as it was, from the definition of concentration. " + drawnForInkBrew, also: []string{"adding water"},
		told: LabExplained{
			Formula: "c₂ = c₁ × v₁ / v₂", Letters: "c₁ and v₁ concentration and volume before, c₂ and v₂ after", Leaves: noAdvice,
		},
	},
}

// cardsBut are the experiments but one.
func cardsBut(but LaboratoryView) (out []LabCard) {
	for _, e := range experiments {
		if e.view != but {
			out = append(out, LabCard{e.view, labs[e.view].name, labs[e.view].asks})
		}
	}
	return out
}

// TheLaboratory is the page showing.
func (d *Desk) TheLaboratory() LaboratoryPage {
	at := d.page.Laboratory
	of := LaboratoryPage{View: at.View, Settings: d.labSettings(), Told: labs[at.View].told, Table: FiguresShown{Marked: -1}}
	if at.View == AllExperiments {
		of.Cards = cardsBut(AllExperiments)
		return of
	}
	of.Beside = cardsBut(at.View)
	switch at.View {
	case TheRatio:
		d.ratioPage(&of, at.Ratio)
	case TheExtraction:
		d.extractionPage(&of, at.Extraction)
	case TheAmount:
		d.amountPage(&of, at)
	default:
		d.dilutionPage(&of, at.Dilution)
	}
	return of
}

// sameRatio are the masses of coffee that are set beside the water they need (FR-073).
var sameRatio = []float64{10, 15, 20, 32, 40, 60}

func (d *Desk) ratioPage(of *LaboratoryPage, s laboratory.RatioSet) {
	ratio, coffee := s.Ratio(), laboratory.CoffeeTenths.In(s.Coffee)
	of.Label, of.Result = "Ratio", "1:"+labResult(ratio)
	of.Ratio = RatioDrawing{
		Water: ratio, Says: fmt.Sprintf("1 part of coffee, %s of water, by mass", labResult(ratio)), One: labResult(coffee) + labGrams,
		Each: "each square: " + labResult(coffee) + labGrams, Held: s.Held(),
	}
	of.Table = FiguresShown{Title: "At the same ratio", Heads: []string{"Coffee", "Water"}, Marked: -1}
	for i, c := range sameRatio {
		if laboratory.CoffeeTenths.Of(c) == s.Coffee {
			of.Table.Marked = i
		}
		of.Table.Rows = append(of.Table.Rows, []string{labExact(c) + labGrams, labResult(c*ratio) + labGrams})
	}
	of.Told.Quoted = d.labSentence(extractionID, "Brew ratio describes")
}

// labExamples are three brews that are worked out beside the reader's own: grams of coffee, grams of
// drink and its solids in hundredths.
var labExamples = [][3]float64{{20, 260, 1.35}, {18, 36, 9}, {15, 225, 1.3}}

func (d *Desk) extractionPage(of *LaboratoryPage, s laboratory.ExtractionSet) {
	dry, drink, solids := laboratory.CoffeeTenths.In(s.Coffee), laboratory.DrinkTenths.In(s.Drink), laboratory.SolidsHundredths.In(s.Solids)
	inside := laboratory.Dissolved(drink, solids)
	of.Label, of.Result = "Extraction", labResult(s.Result())+labPercent
	dissolved := labResult(inside) + labGrams
	of.Drink = DrinkDrawing{
		Dry: dry, Dissolved: inside, Share: solids / labWhole, SaysDry: "Dry coffee, " + labExact(dry) + labGrams, SaysDrink: "The drink, " + labExact(drink) + labGrams + ", on a scale of its own",
		SaysDissolved: "Dissolved in the drink, " + dissolved, Short: "Dissolved, " + dissolved,
	}
	left := atlas.Plain("Not in the drink", labResult(dry-inside)+labGrams)
	if s.Too() {
		of.Drink.More, of.Drink.Over = labResult(inside-dry)+labGrams, "More would be dissolved than there was coffee."
		left = atlas.Plain("Dry coffee there was", labExact(dry)+labGrams)
	}
	of.Facts = []atlas.Row{atlas.Plain("Dissolved in the drink", dissolved), left}
	of.Table = FiguresShown{Title: "Worked examples", Heads: []string{"Coffee", "Drink", "Solids", "Extraction"}, Marked: -1}
	for _, e := range labExamples {
		of.Table.Rows = append(of.Table.Rows, []string{labExact(e[0]) + labGrams, labExact(e[1]) + labGrams, labExact(e[2]) + labPercent, labResult(laboratory.Extraction(e[0], e[1], e[2])) + labPercent})
	}
	if !s.Too() { // the words that say so have its place
		of.Told.Quoted = d.labSentence(extractionID, "Strength, also known as")
	}
}

// labWhole is all of something in hundredths.
const labWhole = 100

func (d *Desk) amountPage(of *LaboratoryPage, at LaboratoryAt) {
	cups := []laboratory.Cup{at.Amount.First, at.Amount.Second}
	for i, c := range cups {
		mg := c.Milligrams()
		of.Cups = append(of.Cups, CupDrawing{
			Name: []string{"The first cup", "The second cup"}[i], Volume: labExact(laboratory.CupMillilitres.In(c.Volume)) + labMillilitres,
			Holds: labResult(mg) + labMilligrams, Marks: laboratory.Marks(mg), Says: labMarks(mg), From: d.labValueOf([]string{at.Value, at.SecondValue}[i]),
			Tall: math.Cbrt(float64(c.Volume) / float64(laboratory.CupMillilitres.Most)),
		})
	}
	of.Label, of.Compared = "Caffeine", labCompared(cups[0], cups[1])
}

// labMarks says how many marks an amount has: about so many where they are not all of it.
func labMarks(mg float64) string {
	const none = 1e-9
	n := laboratory.Marks(mg)
	said := fmt.Sprintf("%d marks of %d mg", n, laboratory.MarkMilligrams)
	switch {
	case mg < none:
		return "No caffeine, no mark"
	case n == 0:
		return fmt.Sprintf("Less than one mark of %d mg", laboratory.MarkMilligrams)
	case n == 1:
		said = fmt.Sprintf("1 mark of %d mg", laboratory.MarkMilligrams)
	}
	if math.Abs(mg-float64(n*laboratory.MarkMilligrams)) > none {
		return "About " + said
	}
	return said
}

// labValueOf is what the button of a cup says: whose value it was set to, else that one may be put in.
func (d *Desk) labValueOf(id string) string {
	if v := d.Caffeine.Values.One(id); v != nil {
		if s := d.Caffeine.Studies.One(v.Study); s != nil {
			return "A value of " + s.Name
		}
	}
	return "Put in a value of a study"
}

// labCompared says which of two cups is the stronger and which holds more: they need not be the same
// one (FR-076).
func labCompared(a, b laboratory.Cup) string {
	more := cmp.Compare(a.Strong*a.Volume, b.Strong*b.Volume)
	names := map[int]string{1: "the first", -1: "the second"}
	switch strong := cmp.Compare(a.Strong, b.Strong); {
	case strong == 0 && more == 0:
		return "Both are as strong and hold as much."
	case strong == 0:
		return "Both are as strong; " + names[more] + " holds more."
	case more == 0:
		return "T" + names[strong][1:] + " is the stronger; both hold as much."
	case strong == more:
		return "T" + names[strong][1:] + " is the stronger and holds more."
	default:
		return "T" + names[strong][1:] + " is the stronger; " + names[more] + " holds more."
	}
}

func (d *Desk) dilutionPage(of *LaboratoryPage, s laboratory.DilutionSet) {
	first, last := laboratory.CupMillilitres.In(s.Volume), laboratory.MadeUpMillilitres.In(s.MadeUp)
	mg, now := s.Cup().Milligrams(), s.Result()
	holds := labResult(mg) + labMilligrams
	of.Label, of.Result = "Now", labResult(now)+labInAHundred
	of.Facts = []atlas.Row{atlas.Plain("Caffeine before", holds), {Label: "Caffeine after", Note: "as it was", Value: holds, Short: holds}}
	of.Told.Granted = fmt.Sprintf("What is added holds no caffeine. The volume cannot go below the first: it stops at %s.", labExact(first)+labMillilitres)
	n := laboratory.Marks(mg)
	of.Glasses = GlassesDrawing{
		First: first / last, Marks: n, Before: labExact(first) + labMillilitres, Added: labExact(last-first) + labMillilitres, Both: labExact(last) + labMillilitres,
		Key:   fmt.Sprintf("Each white mark is %d mg of caffeine: %d before, %d after.", laboratory.MarkMilligrams, n, n),
		Thin:  fmt.Sprintf("%s before and after: here there is no room for its marks.", strings.TrimSpace(holds)),
		Chart: dilutionChart(s, first, last),
	}
}

// dilutionChart is the concentration against the volume it is made up to, from the first on.
func dilutionChart(s laboratory.DilutionSet, first, last float64) atlas.Chart {
	const steps, beyond, points = 4, 2.5, 120 // beyond is how far it goes on after the last volume
	strong := laboratory.StrongHundredths.In(s.Strong)
	of := atlas.Chart{
		Title:  "Concentration in mg/100 mL, against volume in mL",
		Across: roundScale(min(last*beyond, laboratory.MadeUpMillilitres.In(laboratory.MadeUpMillilitres.Most)), steps), Up: roundScale(strong, steps),
	}
	most := of.Across.To
	for i := range points + 1 {
		v := first * math.Pow(most/first, float64(i)/points) // closer together where it bends most
		of.Curve = append(of.Curve, [2]float64{v, laboratory.Diluted(strong, first, v)})
	}
	of.Points = []atlas.ChartPoint{{At: [2]float64{last, s.Result()}, Says: labResult(s.Result()), Own: true}}
	if last > first {
		of.Points = append(of.Points, atlas.ChartPoint{At: [2]float64{first, strong}, Says: labExact(strong)})
	}
	return of
}

// labSentence is the sentence of a subject that starts so, unchanged; empty where it has none.
func (d *Desk) labSentence(id, starts string) string {
	if s := d.Subjects.One(id); s != nil {
		for _, w := range s.Words {
			for _, said := range w.Sentences {
				if strings.HasPrefix(said, starts) {
					return said
				}
			}
		}
	}
	return ""
}
