package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
	"inkbrew/internal/ui/layout"
	"inkbrew/internal/ui/theme"
)

// What a tap on a page of the bean asks for.
const (
	SeeWays     = BeanActs + iota // the step At among the four ways
	SeeAfter                      // the one At of what comes after them
	SeeMore                       // the one At of the other ways
	SeeHeat                       // the one At of what roasting does
	SeeHeatMore                   // the one At of more of it
	SeeBeside                     // the step At beside the one showing
	SeeStepWay                    // the page At under "See also"
	SeeDegrees                    // eleven degrees of roast
	SeeDegree                     // the one At
	SeeRoasts                     // the measured roasts
	SeeProfile                    // the step that tells what a roast's profile is
)

// Bean draws the page the subject opens on.
func (p *Painter) Bean(h worded.Head, of application.BeanPage) atlas.Drawn {
	s, g := p.head(h), p.g.Bean.Steps
	s.Barred(g.CherryBar, "What is done to the cherry: four ways, side by side")
	s.cells(g.Ways, of.Ways, SeeWays)
	s.layered(g.Key)
	s.cells(g.After, of.After, SeeAfter)
	s.linked(g.More, of.More, SeeMore)
	s.Barred(g.HeatBar, "Roasting")
	s.cells(g.Heat, of.Heat, SeeHeat)
	s.linked(g.HeatMore, of.HeatMore, SeeHeatMore)
	s.Pressed(p.g.Along(2), atlas.Button{Label: "Eleven degrees of roast", Act: SeeDegrees}, atlas.Button{Label: "Four roasts, measured", Act: SeeRoasts})
	return s.Finish(h)
}

func (s *sheet) linked(at []image.Rectangle, of []application.BeanCell, act atlas.Act) {
	for i, c := range of {
		s.Linked(at[i], c.Name, act, i)
	}
}

// cells draws steps side by side, each in a few marks over its name.
func (s *sheet) cells(b layout.Band, of []application.BeanCell, act atlas.Act) {
	const edge, clear, oneLine, twoLines, down, nameUp, liftedUp, underPx = 3, 28, 62, 106, 8, 22, 64, 34
	boxes := atlas.Grid(b.Box, len(of), 1, 0)
	boxes[len(boxes)-1].Max.X = b.Box.Max.X
	for i, c := range of {
		r := boxes[i]
		frame := r
		if i > 0 { // two side by side share the line between them
			frame.Min.X -= edge
		}
		s.Panel(frame, 0, edge, theme.White, theme.Black)
		mid, room, lift := (r.Min.X+r.Max.X)/2, r.Dx()-clear, nameUp
		tall := r.Dy() - oneLine
		if c.Under != "" {
			tall, lift = r.Dy()-twoLines, liftedUp
			s.Shrunk(c.Under, image.Pt(mid, r.Max.Y-nameUp), room, canvas.Sans, canvas.Middle, underPx, atlas.LeastPx)
		}
		marks[c.ID](art{s.Canvas, point{float64(mid), float64(r.Min.Y + tall/2 + down)}, b.Art})
		s.Shrunk(c.Name, image.Pt(mid, r.Max.Y-lift), room, canvas.SansBold, canvas.Middle, b.Name, atlas.LeastPx)
		s.Spot(r, act, i)
	}
}

// layered is the key to what lies round a bean, in the middle of a line.
func (s *sheet) layered(at atlas.Column) {
	const px, up, middle, rx, ry, toWords, apart = atlas.AxisPx, 12, 26, 25, 16, 64, 60
	all := -apart
	for _, l := range layers {
		all += toWords + s.WidthOf(l.name, px, canvas.Sans) + apart
	}
	x := at.X + (at.Room-all)/2
	for _, l := range layers {
		a := art{s.Canvas, point{float64(x + middle), float64(at.TitleY - up)}, 1}
		if l.dashed {
			a.husk(0, 0, rx, ry, edged, smallDashs)
		} else {
			a.oval(0, 0, rx, ry, l.fill, edged, 0)
		}
		x = s.Say(l.name, image.Pt(x+toWords, at.TitleY), px, canvas.Sans, theme.Black, canvas.Start) + apart
	}
}

// stages draws the way from a cherry to a bean with an arrow from each stage to the next.
func (s *sheet) stages(g layout.Step, of []application.Stage) {
	const titlePx, px, step, clear, most = 40, 36, 40, 20, 2
	const from, to, wide, head, broad = -30, 34, 8, 26, .58
	s.Label("What is left on the bean", image.Pt(g.Title.X, g.Title.TitleY), g.Title.Room, titlePx, canvas.SansBold, canvas.Start)
	each := float64(g.Stages.Dx()) / float64(len(of))
	y := float64(g.Stages.Min.Y+g.Stages.Max.Y) / 2
	for i, stage := range of {
		x := float64(g.Stages.Min.X) + each*(float64(i)+.5)
		art{s.Canvas, point{x, y}, 1}.stage(stage.Shape, g.Round)
		if i < len(of)-1 {
			a, b := point{x + each/2 + from, y}, point{x + each/2 + to, y}
			tip, base := atlas.Tipped(a, b, head, broad)
			s.Line(a[0], a[1], base[0], base[1], wide, theme.Black)
			s.Polygon(tip, theme.Black)
		}
		lines := s.Broken(stage.Words, int(each)-clear, px, canvas.Sans)
		if len(lines) > most {
			s.Cut = append(s.Cut, stage.Words)
		}
		for n, l := range lines {
			s.Say(l, image.Pt(int(x), g.Names+step*n), px, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	s.layered(atlas.Column{X: g.Title.X, Room: g.Title.Room, TitleY: g.Key})
}

// Step draws a step or what heat does: its drawing where it has one, all its sentences and as many of
// its photographs as there is room for: beside the words under a drawing that is one; says is what came of asking for its article.
func (p *Painter) Step(h worded.Head, of application.StepPage, says string) atlas.Drawn {
	const besideApart, readLeast, overPhotos = 44, 34, 36
	s, g := p.head(h), p.g.Bean.Step
	x, w := p.g.Across()
	if len(g.Beside) > 0 && len(of.Stages) > 0 && len(of.Shots) > 1 {
		of.Shots, h.Credit = of.Shots[:1], of.Alone
	}
	top := g.Top
	if len(of.Stages) > 0 {
		s.stages(g, of.Stages)
		top = g.Under
	}
	leads := p.g.Leads(x, w)
	names := of.See.Names()
	foot := s.Over(names, leads)
	s.LeadOn(names, leads, SeeStepWay)

	flow := atlas.Flow{Beside: atlas.Column{X: x, Room: w, TitleY: top}, Foot: foot}
	said := []atlas.Said{{Words: joinedWords(of.Told)}}
	fits := func(px int) bool { return s.FlowEnd(said, flow, px) <= flow.Foot }
	switch shown := len(of.Shots) > 0 || of.Marks; {
	case !shown:
		s.Flowed(said, flow, g.Px, readLeast)
	case len(g.Beside) > 0:
		for _, wide := range g.Beside { // as wide as leaves the words their room
			if flow.Beside.Room = w - wide - besideApart; fits(g.Read) {
				break
			}
		}
		s.Flowed(said, flow, g.Px, readLeast)
		s.pictured(p, image.Rect(x+flow.Beside.Room+besideApart, top-atlas.KeyPx, x+w, foot), of, len(of.Stages) > 0)
	default:
		for _, share := range underShares {
			if flow.Foot = foot - (foot-top)*share/hundred; fits(readLeast) {
				break
			}
		}
		end := s.Flowed(said, flow, g.Px, readLeast)
		s.pictured(p, image.Rect(x, end+overPhotos, x+w, foot), of, true)
	}

	var own []atlas.Button
	for i, c := range of.Beside {
		own = append(own, atlas.Button{Label: c.Name, Act: SeeBeside, At: i})
	}
	s.Footed(own, true, says)
	return s.Finish(h)
}

// underShares are how much of a tall page's room is kept for the photographs under its words, in
// hundredths: the most that leaves the words theirs.
var underShares = []int{36, 30, 24}

// pictured draws a step's photographs with their captions, side by side or one over another, else the
// step in a few marks.
func (s *sheet) pictured(p *Painter, room image.Rectangle, of application.StepPage, across bool) {
	const apart, captionPx, step, under, wide, tall = 40, 34, 42, 12, 260.0, 190.0
	if of.Marks {
		u := math.Min(float64(room.Dx())/wide, float64(room.Dy())/tall) * .8
		marks[of.ID](art{s.Canvas, point{float64(room.Min.X+room.Max.X) / 2, float64(room.Min.Y+room.Max.Y) / 2}, u})
		return
	}
	n := len(of.Shots)
	boxes := atlas.Grid(room, 1, n, apart/2)
	if across {
		boxes = atlas.Grid(room, n, 1, apart)
	}
	for i, shot := range of.Shots {
		r := boxes[i]
		lines := s.Broken(shot.Shows, r.Dx(), captionPx, canvas.Sans)
		img, _ := p.photographs.Whole(shot.ID, image.Pt(r.Dx(), r.Dy()-len(lines)*step-under), 2)
		if img == nil {
			s.Word(atlas.NoPicture, r)
			continue
		}
		size := img.Bounds().Size()
		at := screens.Rect(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y, size.X, size.Y)
		s.Picture(img, at)
		for k, l := range lines {
			s.Say(l, image.Pt((r.Min.X+r.Max.X)/2, at.Max.Y+step*(k+1)-under/2), captionPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
}
