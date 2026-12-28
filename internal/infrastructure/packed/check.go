package packed

import (
	"errors"
	"fmt"
	"slices"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/told"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/customs"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/growers"
	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/people"
	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// Pages are the pages that a record may lead to by "page/" and a name.
var Pages = []string{"grinds", "espresso", "roasts", "ratio", "yield", "amount", "dilution", "decaf", "gaps", "studies"}

// names are those there are of one sort of thing.
type names map[string]bool

// of are the names of some things; an empty one stands for none, so that is always there.
func of[T any, N ~string](all []T, name func(T) N) names {
	out := names{"": true}
	for _, v := range all {
		out[string(name(v))] = true
	}
	return out
}

// same is a name that is itself.
func same[N ~string](s N) N { return s }

// faults are what is wrong with the lists.
type faults []error

// need is a fault for each name that who gives and there is none of.
func (f *faults) need(who string, there names, some ...string) {
	for _, n := range some {
		f.unless(there[n], who, n)
	}
}

// unless is a fault but where what who says holds.
func (f *faults) unless(holds bool, who, says string) {
	if !holds {
		*f = append(*f, fmt.Errorf("%w: %s names %q", ErrData, who, says))
	}
}

// there is every name that another may give.
type there struct {
	countries, species, subjects, things, recipes, figures, works, roles, studies, moments, people, customs, shots names
	// refs are those of every sort a Ref may name.
	refs map[string]names
}

// check holds every name to what it names.
func (l lists) check() error {
	t := there{
		countries: of(l.countries, func(v growers.Country) string { return v.ID }),
		species:   of(l.species, func(v species.Species) string { return v.ID }),
		subjects:  of(l.subjects, func(v subjects.Subject) string { return v.ID }),
		things:    of(l.things, func(v things.Thing) string { return v.ID }),
		recipes:   of(l.recipes, func(v things.Recipe) string { return v.ID }),
		figures:   of(l.figures, func(v things.Printed) string { return v.ID }),
		works:     of(l.mechanisms, func(v mechanisms.Mechanism) string { return v.ID }),
		roles:     of(l.roles, func(v mechanisms.Role) string { return v.ID }),
		studies:   of(l.studies, func(v caffeine.Study) string { return v.ID }),
		moments:   of(l.moments, func(v moments.Moment) string { return v.ID }),
		people:    of(l.people, func(v people.Person) string { return v.ID }),
		customs:   of(l.customs, func(v customs.Custom) string { return v.ID }),
		shots:     of(l.gallery, func(v gallery.Photograph) string { return v.ID }),
	}
	t.refs = map[string]names{
		"thing": t.things, "subject": t.subjects, "species": t.species, "recipe": t.recipes, "moment": t.moments, "person": t.people, "custom": t.customs, "country": t.countries, "study": t.studies,
		"page": of(Pages, same),
	}
	var f faults
	l.checkWorld(t, &f)
	l.checkSubjects(t, &f)
	l.checkThings(t, &f)
	l.checkMechanisms(t, &f)
	l.checkCaffeine(t, &f)
	l.checkHistory(t, &f)
	return errors.Join(f...)
}

// leads holds each Ref of who to a page there is.
func (t there) leads(f *faults, who string, some []told.Ref) {
	for _, r := range some {
		sort, id := r.Of()
		f.unless(id != "" && t.refs[sort][id], who, string(r))
	}
}

func (l lists) checkWorld(t there, f *faults) {
	registers := of([]string{"European Union", "United Kingdom"}, same)
	for _, v := range slices.Concat(l.countries, l.world) {
		f.unless(v.Harvest.Holds() && v.Area.Holds() && v.Yield.Holds() && v.Exports.Holds(), v.ID, "a year without its figure or its flag")
	}
	for _, v := range l.regions {
		f.unless(v.Country != "", v.ID, "no country")
		f.need(v.ID, t.countries, v.Country)
	}
	for _, v := range l.protected {
		f.unless(v.Country != "" && v.Register != "", v.ID, "no country or no register")
		f.need(v.ID, t.countries, v.Country)
		f.need(v.ID, registers, v.Register)
	}
	for _, v := range l.species {
		f.need(v.ID, t.shots, v.Photographs...)
		for _, a := range v.Areas {
			f.need(v.ID, t.countries, a.Country)
		}
	}
}

func (l lists) checkSubjects(t there, f *faults) {
	sorts := of(subjects.Sorts, same)
	for _, v := range l.subjects {
		f.unless(v.Sort != "", v.ID, "no sort")
		f.need(v.ID, sorts, string(v.Sort))
		f.need(v.ID, t.subjects, v.Children...)
		f.need(v.ID, t.moments, v.Moments...)
		f.need(v.ID, t.shots, v.Photographs...)
		t.leads(f, v.ID, v.See)
		sentences := 0
		for _, w := range v.Words {
			sentences += len(w.Sentences)
		}
		for _, i := range v.Shows {
			f.unless(i >= 0 && i < sentences, v.ID, fmt.Sprintf("sentence %d of %d", i, sentences))
		}
		if v.Table != nil {
			for _, r := range v.Table.Rows {
				f.unless(len(r) == len(v.Table.Heads), v.ID, fmt.Sprintf("%d figures in a row", len(r)))
			}
		}
	}
	for _, v := range l.degrees {
		f.unless(v.Photograph != "", v.ID, "no photograph")
		f.need(v.ID, t.shots, v.Photograph)
	}
	for _, v := range l.grinds {
		f.unless(len(v.Sizes) == len(v.Shares), v.ID, "a size without its share")
	}
	for _, v := range l.readings {
		f.unless(v.Day != dates.Date{}, v.ID, "no day")
	}
	on := of(groups.On, same)
	for _, v := range l.groups {
		f.unless(v.On != "", v.ID, "of nothing")
		f.need(v.ID, on, v.On)
		f.need(v.ID, t.shots, v.Faces...)
		members := t.things
		if v.On == groups.Bean || v.On == groups.Science {
			members = t.subjects
		}
		f.need(v.ID, members, v.Members...)
	}
}

func (l lists) checkThings(t there, f *faults) {
	sorts, fills, made := of(things.Sorts, same), of(things.Fills, same), of(things.Made, same)
	for _, v := range l.things {
		f.unless(v.Sort != "", v.ID, "no sort")
		f.need(v.ID, sorts, string(v.Sort))
		f.need(v.ID, t.recipes, v.Recipes...)
		f.need(v.ID, t.figures, v.Figures...)
		f.need(v.ID, t.works, v.Mechanism)
		f.need(v.ID, t.shots, v.Photographs...)
		t.leads(f, v.ID, v.See)
		if v.Cup != nil {
			f.unless(v.Cup.Basis != "" && (t.recipes[v.Cup.Basis] || t.figures[v.Cup.Basis]), v.ID, v.Cup.Basis)
			for _, p := range v.Cup.Parts {
				f.unless(p.Fill != "" && fills[string(p.Fill)], v.ID, string(p.Fill))
			}
		}
	}
	for _, v := range l.recipes {
		f.need(v.ID, t.things, v.Of)
		f.unless(v.MadeFor != "" && made[v.MadeFor], v.ID, v.MadeFor)
	}
	for _, v := range l.figures {
		f.unless(v.Of != "" && t.things[v.Of], v.ID, v.Of)
	}
}

func (l lists) checkMechanisms(t there, f *faults) {
	patterns := of(slices.Concat(cutaway.Patterns, mechanisms.Tiled), same)
	styles := of(l.lines, func(s mechanisms.LineStyle) cutaway.Style { return s.ID })
	tiles := of(l.tiles, func(s mechanisms.Tile) cutaway.Pattern { return s.ID })
	for _, v := range l.roles {
		f.unless(v.Pattern != "" && patterns[string(v.Pattern)], v.ID, string(v.Pattern))
		f.unless(!slices.Contains(mechanisms.Tiled, v.Pattern) || tiles[string(v.Pattern)], v.ID, string(v.Pattern))
	}
	for _, v := range l.mechanisms {
		drawn := l.drawings[v.ID]
		f.unless(len(drawn) > 0 && len(drawn) == len(v.Stages), v.ID, fmt.Sprintf("%d stages", len(v.Stages)))
		f.need(v.ID, t.roles, v.Key...)
		for i, s := range drawn {
			f.unless(i >= len(v.Stages) || s.Name == v.Stages[i].Name, v.ID, s.Name)
			for _, p := range s.Surfaces {
				f.unless(p.Role != "" && t.roles[p.Role], v.ID, p.Role)
				f.unless(p.Pattern != "" && patterns[string(p.Pattern)], v.ID, string(p.Pattern))
			}
			for _, a := range s.Lines {
				f.unless(a.Style != "" && styles[string(a.Style)] && len(a.Points) > 1, v.ID, string(a.Style))
			}
		}
	}
}

func (l lists) checkCaffeine(t there, f *faults) {
	for _, v := range l.values {
		f.unless(v.Study != "" && t.studies[v.Study], v.ID, v.Study)
		f.unless(v.Printed != "" && v.Unit != "" && v.Basis != "", v.ID, "a value without its unit or what it is of")
	}
	for _, v := range l.gaps {
		t.leads(f, v.ID, v.See)
	}
	for _, v := range l.solvents {
		f.unless(v.Subject != "" && t.subjects[v.Subject], v.ID, v.Subject)
	}
	for _, v := range l.molecules {
		for _, b := range v.Bonds {
			f.unless(v.Atom(b.From) != nil && v.Atom(b.To) != nil, v.ID, fmt.Sprintf("a bond from %d to %d", b.From, b.To))
		}
	}
}

func (l lists) checkHistory(t there, f *faults) {
	sorts, regions := of(moments.Sorts, same), of(moments.Regions, same)
	for _, v := range l.moments {
		f.unless(v.Sort != "" && v.Region != "" && v.Date != "", v.ID, "no sort, no part of the world or no date")
		f.unless(v.Legend == (v.Sort == moments.Legend), v.ID, "a legend that is told as an event")
		f.need(v.ID, sorts, v.Sort)
		f.need(v.ID, regions, v.Region)
		f.need(v.ID, t.people, v.People...)
		f.need(v.ID, t.shots, v.Photographs...)
	}
	for _, v := range l.people {
		f.need(v.ID, t.moments, v.Moments...)
		f.need(v.ID, t.shots, v.Photograph)
		f.unless(v.Photograph != "" || !v.Face && !v.House, v.ID, "a face without a photograph")
	}
	for _, v := range l.customs {
		f.unless(len(v.Countries) > 0, v.ID, "no country")
		f.need(v.ID, t.shots, v.Photographs...)
		t.leads(f, v.ID, v.See)
	}
}
