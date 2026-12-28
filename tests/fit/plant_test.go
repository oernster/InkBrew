package fit

import (
	"slices"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkbrew/internal/application"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/ui/paint"
)

// toldParts is how many parts the pages of the plant are shared out among.
const toldParts = 4

// whole holds a page to its places: no box of it is empty and no word of it is cut.
func (r rig) whole(what string, d atlas.Drawn) {
	r.Boxes(what, d)
	r.Fits(what, d)
}

// waiting holds a page to its places with each thing that may come of asking for its article.
func (r rig) waiting(draw func(says string) atlas.Drawn) {
	for _, says := range atlaskit.Coming {
		r.Fits(says, draw(says))
	}
}

// FR-030, FR-032, FR-034: the pages of no one thing hold their words, each with what comes of asking for an
// article.
func TestPlantFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Plant)
		r.whole("plant", r.p.Plant(r.Head(), r.ThePlantPage()))
		for name, v := range map[string]application.PlantView{"the varieties": application.AllVarieties, "how it is grown": application.AllGrowing, "the pests": application.AllPests} {
			r.SeePlant(v)
			r.whole(name, r.p.PlantThings(r.Head(), r.TheListOfThePlant()))
		}
		r.SeePlant(application.TheCherry)
		r.whole("the cherry", r.p.PlantCherry(r.Head(), r.TheCherryPage(), ""))
		r.waiting(func(says string) atlas.Drawn { return r.p.PlantCherry(r.Head(), r.TheCherryPage(), says) })
		r.SeeSpecies("canephora")
		r.waiting(func(says string) atlas.Drawn { return r.p.PlantOne(r.Head(), r.TheSpecies(), says) })
		for _, id := range []string{"bourbon", "rust"} {
			r.SeeSubject(id)
			r.waiting(func(says string) atlas.Drawn { return r.p.PlantTold(r.Head(), r.OneOfThePlantPage(), says) })
		}
	})
}

// FR-031: the list has every species once and each has a page of its own that holds its words, as has the
// one of its other names.
func TestEverySpeciesFits(t *testing.T) {
	parted(t, toldParts, func(r rig, part int) {
		if part == 0 {
			r.SeePlant(application.AllSpecies)
			of, seen := r.AllTheSpecies(), 0
			r.EachPage("the species", func(page int) atlas.Drawn {
				d := r.p.PlantSpecies(r.Head(), of, page)
				seen += len(slices.DeleteFunc(slices.Clone(d.Spots), func(s atlas.Spot) bool { return s.Act != paint.PlantOne }))
				return d
			})
			if seen < len(of.Rows) {
				r.Errorf("%d of %d species are on the list", seen, len(of.Rows))
			}
		}
		for i, s := range r.Species.All() {
			if i%toldParts != part {
				continue
			}
			r.SeeSpecies(s.ID)
			r.Letters(s.ID, s.Name+s.Authors+s.Home)
			r.whole(s.ID, r.p.PlantOne(r.Head(), r.TheSpecies(), ""))
			r.SeePlant(application.OtherNames)
			if len(s.Others) > 0 {
				r.whole("the other names of "+s.ID, r.p.PlantNames(r.Head(), r.TheOtherNames()))
			}
		}
	})
}

// FR-032 to FR-034: each variety, part, pest and way of growing has a page that holds its words.
func TestEverySubjectOfThePlantFits(t *testing.T) {
	parted(t, toldParts, func(r rig, part int) {
		for i, s := range r.Subjects.All() {
			if i%toldParts != part || !slices.Contains([]subjects.Sort{subjects.Plant, subjects.Variety, subjects.Part, subjects.Growing, subjects.Pest}, s.Sort) {
				continue
			}
			r.SeeSubject(s.ID)
			r.whole(s.ID, r.p.PlantTold(r.Head(), r.OneOfThePlantPage(), ""))
		}
	})
}
