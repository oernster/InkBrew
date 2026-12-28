package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	commonkit "remarkablepro-common/testkit"

	. "inkbrew/internal/application"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/subjects"
	"inkbrew/testkit"
)

// FR-063: the principles stand in eight groups on three pages, each with one short line under its name;
// each opens its own page.
func TestThePrinciplesListed(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Science)
	of := d.TheScience()
	same(t, "the pages", len(of.Lists), 3)
	many, seen := 0, map[string]bool{}
	for _, l := range of.Lists {
		many += len(l.Groups)
		same(t, "its credit", l.Credit != "", true)
		for _, g := range l.Groups {
			for _, m := range g.Members {
				same(t, m.Name+" has its line", m.Line != "" && !seen[m.Name], true)
				same(t, "its place", m.At, len(seen))
				seen[m.Name] = true
				d.SeePrincipleAt(m.At)
				same(t, "the page of its line, which is the bean's for what roasting does", d.Head().Title == m.Name || d.Page().Subject == Bean, true)
			}
		}
	}
	same(t, "the groups", many, 8)
}

// FR-063: the list is come back to on the page that has the principle last looked at.
func TestBackToThePageOfTheList(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("extraction")
	d.First()
	of := d.TheScience()
	same(t, "the list", of.View, AllPrinciples)
	same(t, "its page", of.Chosen, 1)
}

// FR-063: the arrows go through the principles in the order of the list, the beliefs among themselves.
func TestTheArrowsAmongThePrinciples(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePrincipleAt(0)
	stands := d.TheScience().Principle.ScienceStands
	same(t, "the first", stands, ScienceStands{After: true})
	d.Move(-1)
	same(t, "nothing before it", d.TheScience().Principle.ScienceStands, stands)
	seen := 1
	for d.TheScience().Principle.After {
		d.Move(1)
		seen++
	}
	of := 0
	for _, g := range d.Groups.Of(groups.Science) {
		for _, id := range g.Members {
			if d.Subjects.One(id).Sort == subjects.Science {
				of++
			}
		}
	}
	same(t, "all of them", seen, of)
	d.SeeBeliefs()
	same(t, "the first belief", d.Page().Science.Belief, "belief-dark")
	d.Move(1)
	at := d.Page().Science.Belief
	same(t, "another", at != "belief-dark", true)
	d.Show(World)
	d.SeeBeliefs()
	same(t, "the one last looked at", d.Page().Science.Belief, at)
}

// FR-064: the page on extraction has its drawing marked Schematic, its formula with each letter told and
// the way to its experiment.
func TestThePrincipleOfExtraction(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("extraction")
	of := d.TheScience().Principle
	same(t, "the drawing", of.Drawn && len(of.Keys) == 4, true)
	same(t, "the word for it", d.Head().Kind, "Schematic")
	same(t, "the formula", of.Formula.Left+" "+of.Formula.Over+" / "+of.Formula.Under, "E = m × s / d")
	same(t, "its letters", len(of.Formula.Letters), 4)
	same(t, "worked out", of.Worked[0][1]+" "+of.Worked[1][1], "18% 17.55%")
	same(t, "the button", of.Try, "Try extraction")
	d.TryIt()
	same(t, "the experiment", d.Page().Laboratory.View, TheExtraction)
	d.SeeSubject("diffusion")
	d.TryIt()
	same(t, "one with no experiment", d.Page().Subject, Science)
	d.SeeSubject("extraction")
	same(t, "what it leads to", len(of.See) > 0, true)
	d.SeeAlso(0)
	same(t, "the page of the first", d.Page().Subject, Grinding)
}

// FR-064, NFR-DIGITS-001: every principle has words, each letter of a formula is told and every figure
// is as its source prints it.
func TestEveryPrinciple(t *testing.T) {
	t.Parallel()
	d := opened()
	drawn := 0
	for _, s := range testkit.Sources().Subjects.All() {
		if s.Sort != subjects.Science {
			continue
		}
		d.SeeSubject(s.ID)
		of := d.TheScience().Principle
		same(t, s.ID+" has words", len(of.Words)+len(of.Asides) > 0, true)
		same(t, "its credit", strings.HasPrefix(d.Head().Credit, "Words: "), true)
		for i, f := range s.Facts {
			same(t, s.ID+", "+f.Name, of.Facts[i].Value, f.Value)
		}
		if s.Table != nil {
			for i, r := range s.Table.Rows {
				same(t, s.ID+", a row", strings.Join(of.Table.Rows[i], "|"), strings.Join(r, "|"))
			}
		}
		if of.Formula != nil {
			drawn++
			for _, l := range of.Formula.Letters {
				same(t, s.ID+", "+l.Label, l.Label != "" && l.Value != "", true)
			}
		}
	}
	same(t, "some have a formula", drawn > 1, true)
}

// FR-064: a formula is drawn as it is written: a fraction, a power and low numbers.
func TestTheFormulas(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string][4]string{
		"darcy": {"Q =", "k A Δp", "μ L", ""}, "extraction-yield": {"Y =", "M₂ t", "M₁", ""}, "viscosity": {"μ = A e", "", "", "B / (T − C)"},
	} {
		d.SeeSubject(id)
		of := d.TheScience().Principle.Formula
		same(t, id, [4]string{of.Left, of.Over, of.Under, of.Raised}, want)
	}
}

// FR-065, NFR-DIGITS-001: a belief stands beside the values of one study as printed, its conditions and
// its source; no word says that it is true or false.
func TestABeliefAndItsTest(t *testing.T) {
	t.Parallel()
	d := opened()
	seen := 0
	for _, s := range testkit.Sources().Subjects.Of(subjects.Belief) {
		seen++
		d.SeeSubject(s.ID)
		of := d.TheScience().Belief
		same(t, s.ID+" is measured", d.Head().Kind, "Measured")
		same(t, "its conditions", of.Under != "" && len(of.Conditions) > 0, true)
		const most = 3 // passages, the remark among them
		same(t, "its question", strings.HasSuffix(of.Question, "?"), true)
		same(t, "its words", of.Words.Words != "" && len(of.Others)+2 <= most, true)
		all := []string{of.Remark, of.Under, d.Head().Title, of.Words.Label}
		for _, w := range of.Others {
			all = append(all, w.Heading)
			same(t, "its source", strings.Contains(d.Head().Credit, w.Who), true)
		}
		for _, w := range strings.FieldsFunc(strings.ToLower(strings.Join(all, " ")), func(r rune) bool { return r < 'a' || r > 'z' }) {
			same(t, "it judges", w == "true" || w == "false" || w == "myth", false)
		}
		if of.Chart == nil {
			continue
		}
		same(t, "the study is named", strings.Contains(d.Head().Credit, ", doi 10."), true)
		for _, b := range of.Chart.Bars {
			same(t, b.Name+" is on the scale", b.Value > 0 && b.Value+b.Spread <= of.Chart.Scale.To, true)
			printed := func() bool {
				for _, v := range d.Caffeine.Values.All() {
					if b.Says == v.Printed+" ± "+v.Spread {
						return true
					}
				}
				return false
			}
			same(t, b.Says+" is as printed", printed(), true)
		}
	}
	same(t, "the beliefs", seen, 4)
}

// FR-065: the values of a belief lead to their study and the page to one that goes on from it.
func TestWhereABeliefLeads(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSubject("belief-dark")
	of := d.TheScience().Belief
	same(t, "the question", of.Question, "Does a dark roast hold more caffeine?")
	same(t, "the study's own words", of.Words.Label+": "+of.Words.Words[:27], "In the study's words: The caffeine concentrations")
	same(t, "a second study is named beside the first", len(of.Others) == 1 && of.Others[0].Heading == "Lindsey and others, 2024, in their words", true)
	same(t, "the credit", d.Head().Credit, "Rao and others, 2020, doi 10.3390/foods9070902; Lindsey and others, 2024. CC BY 4.0.")
	same(t, "the overlap", strings.HasPrefix(of.Remark, "The three spreads overlap."), true)
	d.SeeTheStudy()
	same(t, "the study", d.Page().Caffeine.Study, "rao2020")
	d.SeeSubject("belief-dark")
	d.SeeBeside()
	same(t, "the other page", of.Leads+", "+d.Page().Bean.Step, "Caffeine and roast, roast-caffeine")
	d.SeeSubject("belief-cold-acid")
	d.SeeTheStudy()
	same(t, "one with no study of values", d.Page().Subject, Science)
	d.SeeSubject("belief-cold-caffeine")
	cold := d.TheScience().Belief
	same(t, "the times", cold.Chart.Bars[0].Name+", "+cold.Chart.Bars[1].Name+", "+cold.Chart.Bars[2].Name, "Hot, 6 min, Cold, 6 h 40 min, Cold, 24 h")
	same(t, "what does not overlap", strings.HasPrefix(cold.Remark, "These values"), true)
}

// FR-004, FR-065: what the page of a belief has no room for stands in About these figures with its source.
func TestTheRestOfABelief(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Science)
	var all []string
	for _, l := range d.Figures().Body {
		all = append(all, l.Text)
	}
	said := strings.Join(all, " ")
	for _, part := range []string{
		"sample Colombia", "grind 500 to 2000 µm", "9 (3 brews, each measured 3 times)", "mean size of this drink over all the places: 34.1 mL",
		"At the same extraction yield, in the same study (Lindsey and others, 2024): However", "Measured by volume (Wikipedia): As a result",
	} {
		same(t, part, strings.Contains(said, part), true)
	}
}

// NFR-ACCURATE-001: no reader sees the number of a paper: the credits name its authors and year.
func TestNoPaperIsANumber(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range testkit.Sources().Subjects.All() {
		if s.Sort == subjects.Science || s.Sort == subjects.Belief {
			d.SeeSubject(s.ID)
			same(t, s.ID, strings.Contains(d.Head().Credit, "PMC"), false)
		}
	}
}

// FR-011, FR-006, FR-012: a principle is found by its name, kept by it and has the article its words are
// from; the list has none.
func TestAPrincipleIsFoundAndKept(t *testing.T) {
	t.Parallel()
	d := opened()
	i := slices.IndexFunc(d.Things(), func(f atlas.Findable[Page]) bool { return f.Name == "Extraction" && f.Page.Subject == Science })
	d.Look(i)
	same(t, "its page", d.Page().Science.Principle, "extraction")
	same(t, "its article", d.Article(), "Coffee extraction")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Extraction")
	d.First()
	same(t, "the list has none", d.Article(), "")
}

// openedOver is the desk over other sources than what is built in.
func openedOver(from Sources) *Desk {
	return Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// FR-065: a belief that is not among those of the app has its own title; one of words alone has no
// values beside it.
func TestABeliefOfWordsAlone(t *testing.T) {
	t.Parallel()
	from := testkit.Sources()
	all := slices.Clone(from.Subjects.All())
	wiki := cited.Source{Name: cited.FromWiki + "Coffee"}
	all = append(all, subjects.Subject{ID: "belief-plain", Sort: subjects.Belief, Title: "Is it so?", Words: []cited.Words{{Sentences: []string{"It is told."}, From: wiki}}})
	from.Subjects = subjects.New(all)
	d := openedOver(from)
	d.SeeSubject("belief-plain")
	same(t, "its title", d.Head().Title, "Is it so?")
	same(t, "the word for it", d.Head().Kind, "Sources")
	of := d.TheScience().Belief
	same(t, "nothing beside it", of.Chart == nil && of.Under == "" && of.Study == "" && of.Leads == "" && of.Words.Label == "Wikipedia", true)
}
