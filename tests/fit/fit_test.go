// Package fit lays the pages of everything built in and holds their words to
// their places.
package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkbrew"
	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/paint"
	"inkbrew/testkit"
)

// rig is a painter of one layout over what is built in.
type rig struct {
	atlaskit.Fit
	*application.Desk
	own *testkit.Own
	p   *paint.Painter
}

// over runs a test over what is built in, in each layout, beside the others.
func over(t *testing.T, test func(rig)) { parted(t, 1, func(r rig, _ int) { test(r) }) }

// parted is over with the work of each layout cut into parts done at once.
func parted(t *testing.T, parts int, test func(r rig, part int)) {
	atlaskit.Over(t, parts, func(f atlaskit.Fit, l surface.Layout, part int) {
		own := testkit.NewOwn()
		d := application.Open(testkit.Sources(), own.Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
		test(rig{f, d, own, paint.New(layout.For(l), f.Fonts, screens.About{Title: "InkBrew"}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}})}, part)
	})
}

// aTurn is more days than there are coffees of the day.
const aTurn = 150

// FR-001, FR-019: the front page of every day holds its words, whose letters the font has.
func TestTheFrontPageFits(t *testing.T) {
	over(t, func(r rig) {
		for i, s := range application.Subjects {
			r.Letters("a tile", s.String()+r.TheFront().Under[i])
		}
		seen := map[string]bool{}
		for n := range aTurn {
			r.own.Day = testkit.Today.AddDays(n)
			of := r.TheFront()
			seen[string(of.Day.ID)] = true
			r.Fits("the front page with "+string(of.Day.ID), r.p.Front(of))
		}
		if len(seen) == aTurn {
			t.Error("more days are needed to see every one of them")
		}
	})
}

// FR-010: what About says of the app and its sources ends above Back, with a
// blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkbrew.Manifest, Logo: inkbrew.Logo, Subtitle: application.Subtitle, Version: inkbrew.Version,
		Licence: inkbrew.Licence, Address: inkbrew.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(paint.New(layout.For(l), f.Fonts, info.About).Painter, info.About)
	})
}
