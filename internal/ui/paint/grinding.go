package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// What a tap on the pages of the grinders asks for.
const (
	SeeHandGrinder  = GrindingActs + iota // its place among those worked by hand
	SeeMotorGrinder                       // its place among those worked by a motor
	SeeBurrs                              // the page of the burrs
	SeeBurrsAtWork                        // the burrs cut open
	SeeGrinds                             // the measured grinds
	FollowGrinder                         // the way's place among those of the page
	CutGrinderOpen                        // the drawing of the grinder showing
	SeeTheCone                            // the brewer the grinds were drawn through
	SeeExtraction                         // the experiment
)

const (
	howBurrsWork     = "How burrs work"
	schematicDrawing = "schematic drawing"
	measuredGrinds   = "Measured grinds"
	stillBurr        = "burr that stands still"
	turningBurr      = "burr that turns"
)

// Grinding draws the grinders in their two groups with the burrs under them (FR-040).
func (p *Painter) Grinding(h worded.Head, of application.GrindingPage) atlas.Drawn {
	s := p.head(h)
	at := s.g.Grinding.All
	for i, group := range of.Groups {
		s.Barred(at.Groups[i].Bar, group.Name)
		for j, tile := range group.Tiles {
			p.grinderTile(s, at.Groups[i].Tiles[j], tile, at.Groups[i].Px)
			s.Spot(at.Groups[i].Tiles[j], SeeHandGrinder+atlas.Act(i), j)
		}
	}
	s.Barred(at.Bar, of.Burrs.Name)
	s.Card(at.Box)
	s.Spot(at.Box.Union(at.Bar), SeeBurrs, 0)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Burrs.Photograph, Held: true, Box: at.Photo})
	s.burrs(at.Burrs)
	s.Para(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, at.Lines, at.Px, at.Step)
	still, turns := stillBurr, turningBurr
	if s.g.Wide() {
		still, turns = "stands still", "turns"
	}
	s.burrKey(at.Key, still, turns)
	s.Pressed(s.g.Along(2), atlas.Button{Label: measuredGrinds, Act: SeeGrinds}, atlas.Button{Label: howBurrsWork, Act: SeeBurrsAtWork})
	return s.Finish(h)
}

// grinderTile draws a grinder in its box: its photograph whole, else a drawing that says it is one, over
// its name.
func (p *Painter) grinderTile(s *sheet, r image.Rectangle, of application.GrinderTile, px int) {
	const (
		inside, air            = 12, 14
		foot, footDrawn        = 66, 108 // what the words take
		nameUp, overUnder, sub = 22, 42, atlas.AxisPx
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-2*air
	name := of.Name
	if s.WidthOf(name, px, canvas.SansBold) > room {
		name = of.Short
	}
	y := r.Max.Y - nameUp
	art := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, r.Max.Y-foot-2)
	if of.Photograph == "" {
		under := schematicDrawing
		if s.WidthOf(under, sub, canvas.Sans) > room {
			under = "drawing"
		}
		s.Label(under, image.Pt(mid, y), room, sub, canvas.Sans, canvas.Middle)
		y, art.Max.Y = y-overUnder, r.Max.Y-footDrawn
	}
	s.Shrunk(name, image.Pt(mid, y), room, canvas.SansBold, canvas.Middle, px, atlas.AxisPx)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Photograph, Held: of.Photograph != "", Box: art, Otherwise: func(r image.Rectangle) { s.sketched(r) }})
}

// burrs draws the two sorts of burr side by side with their names.
func (s *sheet) burrs(at layout.Burrs) {
	const px, room = atlas.AxisPx, 300
	s.flatBurrs(at.Flat, at.Unit)
	s.conicalBurrs(at.Cone, at.Unit)
	s.Label("flat", image.Pt(at.Flat.X, at.NameY), room, px, canvas.Sans, canvas.Middle)
	s.Label("conical", image.Pt(at.Cone.X, at.NameY), room, px, canvas.Sans, canvas.Middle)
}

// burrKey says which burr turns.
func (s *sheet) burrKey(at [2]image.Point, still, turns string) {
	s.sampled(at[0], theme.BurrStill, still)
	s.sampled(at[1], theme.BurrTurns, turns)
}

// sampled draws a sample of a colour before what it stands for, on a baseline.
func (s *sheet) sampled(at image.Point, col color.RGBA, words string) {
	const wide, tall, up, edge, apart = 44, 32, 28, 3, 14
	r := screens.Rect(at.X, at.Y-up, wide, tall)
	s.Panel(r, 0, edge, col, theme.Black)
	s.Say(words, image.Pt(r.Max.X+apart, at.Y), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
}
