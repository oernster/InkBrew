package sources

import (
	"image"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"inkbrew/internal/domain/measured"
	"inkbrew/internal/infrastructure/packed"
)

// Shots are the photographs.
func Shots(all packed.All) (out []sources.Named) {
	for _, p := range all.Gallery.All() {
		s := sources.Shot{Key: p.ID, Picture: p.Picture}
		if len(p.Part) > 0 {
			s.Part = image.Rect(p.Part[0], p.Part[1], p.Part[2], p.Part[3])
		}
		out = append(out, sources.Named{Shot: s, Name: p.Shows})
	}
	return out
}

const (
	photographsHead = `# Sources of what is built in

` + "`cmd/packbrew`" + ` writes this file from the lists built into InkBrew, so the two always agree.
[NOTICE.md](NOTICE.md) says what each licence covers.

## Photographs

Each is made smaller and is otherwise unchanged; one marked "cropped" shows a part of the picture
alone. Each is linked to the page that publishes it and to its licence. A picture in the public
domain has no licence to link: its page says why it is free.
What is not listed has no photograph here.

| What | Picture | Maker | Licence |
|---|---|---|---|
`
	articlesHead = `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision linked.

`
	pagesHead = `
## Other pages, papers, patents and figures

Whole sentences, figures and the dates of patents.

| Source | Licence or terms |
|---|---|
`
	figuresHead = `
## Harvests, areas, yields and exports

FAO. FAOSTAT: Production, Crops and livestock products; Trade, Crops and livestock products.
Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The figures of coffee, green, are
as given for each country and year with the flag of each; none is worked out here. A year that is not
given is not known.

The outlines of the countries are Natural Earth's, in the public domain. The species of Coffea with
where each grows are as the World Checklist of Vascular Plants of the Royal Botanic Gardens, Kew has
them, CC BY 3.0. The protected names are as the registers of the European Union and of the United Kingdom have
them; the names, their numbers and their dates alone are taken.
`
)

// named are the sources of everything built in but the photographs.
func named(all packed.All) (out []cited.Source) {
	take := func(some ...cited.Source) {
		for _, s := range some {
			if s.Name != "" {
				out = append(out, s)
			}
		}
	}
	for _, w := range Words(all) {
		take(w.From)
	}
	for _, v := range all.Subjects.All() {
		for _, f := range v.Facts {
			take(f.From)
		}
		if v.Table != nil {
			take(v.Table.From)
		}
		if v.Formula != nil {
			take(v.Formula.From)
		}
	}
	for _, v := range all.Wares.All() {
		for _, f := range v.Facts {
			take(f.From)
		}
	}
	for _, v := range all.Wares.Recipes.All() {
		take(v.From)
	}
	for _, v := range all.Wares.Printed.All() {
		take(v.From)
	}
	for _, v := range all.Caffeine.Studies.All() {
		take(cited.Source{Name: v.Name + ": " + v.Title, Address: v.Address, Licence: v.Licence})
	}
	for _, v := range all.Caffeine.Molecules.All() {
		take(v.From)
	}
	for _, v := range all.Moments.All() {
		if p := v.Patent; p != nil {
			take(cited.Source{Name: "Patent " + p.Number, Address: p.Address, Licence: "a date, a title and names only"})
		}
	}
	for _, v := range all.People.All() {
		take(v.LifeFrom)
	}
	take(measured.GrindStudy, measured.GrindFile)
	return out
}

// Credits are the sources of everything built in with whoever made the photographs, as
// SOURCES.md says it (FR-003).
func Credits(all packed.All) string {
	return sources.Credited(sources.Heads{Photographs: photographsHead, Articles: articlesHead, Pages: pagesHead, Foot: figuresHead}, Shots(all), named(all))
}
