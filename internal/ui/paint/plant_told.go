package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/application"
)

// The sizes of words that are told and what stands between two groups of them.
const (
	leastTold  = atlas.AxisPx
	toldLabel  = 36
	labelStep  = 50 // from a label to the first line under it
	toldFrom   = 32 // the line that names a source
	fromStep   = 40
	toldApart  = 26
	toldFactPx = 42
)

// sayWords draws groups of words in a column as large as px where they have room, down to foot: those that must
// stand whole, of the others as many whole sentences as there is room for. It answers how far they reach.
func (s *sheet) sayWords(of []application.PlantWords, at atlas.Column, foot, px int) int {
	reach, y := at.TitleY-px, at.TitleY
	for i, w := range of {
		must := 1
		if w.Must {
			must = len(w.Sentences)
		}
		limit := foot
		for _, later := range of[i+1:] {
			if later.Must {
				limit -= s.wordsTall(later, at.Room, leastTold) + px - leastTold
			}
		}
		if i > 0 && !w.Must && y+s.wordsTall(application.PlantWords{Label: w.Label, Sentences: w.Sentences[:1]}, at.Room, leastTold)-px > limit {
			continue
		}
		y = s.sayGroup(w, at, y, limit, px, must)
		reach = y
		y += toldApart + px
	}
	return reach
}

// sayGroup draws one of them from the baseline y: where its record says which sentences weigh most, as many of
// those as have room in the least size. It answers how far it reaches.
func (s *sheet) sayGroup(w application.PlantWords, at atlas.Column, y, limit, px, must int) int {
	for _, l := range s.labelLines(w.Label, at.Room) {
		s.Label(l, image.Pt(at.X, y), at.Room, toldLabel, canvas.SansBold, canvas.Start)
		y += labelStep
	}
	if w.From != "" {
		limit -= fromStep
	}
	at.TitleY = y
	for n := len(w.Shows); n > 0; n-- {
		some := w.Weightiest(n)
		if n == 1 || s.FlowEnd([]atlas.Said{{Words: strings.Join(some, " ")}}, atlas.Flow{Beside: at}, leastTold) <= limit {
			w.Sentences, must = some, n
			break
		}
	}
	end := s.Told(w.Sentences, must, atlas.Flow{Beside: at, Foot: limit}, px, leastTold)
	if w.From != "" {
		end += fromStep - (fromStep-toldFrom)/2
		s.Shrunk(w.From, image.Pt(at.X, end), at.Room, canvas.Sans, canvas.Start, toldFrom, atlas.LeastPx)
		end += (fromStep - toldFrom) / 2
	}
	return end
}

func (s *sheet) labelLines(label string, room int) []string {
	if label == "" {
		return nil
	}
	return s.Broken(label, room, toldLabel, canvas.SansBold)
}

// wordsTall is how much height one of them takes in a size with the space over it.
func (s *sheet) wordsTall(w application.PlantWords, room, px int) int {
	tall := s.FlowEnd([]atlas.Said{{Words: strings.Join(w.Sentences, " ")}}, atlas.Flow{Beside: atlas.Column{Room: room}}, px) + px + toldApart
	tall += labelStep * len(s.labelLines(w.Label, room))
	if w.From != "" {
		tall += fromStep
	}
	return tall
}

// leastTall is the least height that words no larger than px need: the first sentence or those that weigh
// most, then those that must stand.
func (s *sheet) leastTall(of []application.PlantWords, room, px int) (tall int) {
	for i, w := range of {
		if n := len(w.Shows); n > 0 {
			w.Sentences = w.Weightiest(n)
		} else if i == 0 && !w.Must {
			w.Sentences = w.Sentences[:1]
		}
		if i == 0 || w.Must {
			tall += s.wordsTall(w, room, leastTold) + px - leastTold
		}
	}
	return tall
}

// facts draws rows from the baseline of a column, step apart; one whose value has no room beside its name
// takes two of them. It answers the last baseline.
func (s *sheet) facts(of []worded.Row, at atlas.Column, step, px int) int {
	const between, note, under = 24, 16, 22 // as the shared rows have them
	last := at.TitleY - step
	for _, r := range of {
		wide := s.WidthOf(r.Label, px, canvas.Sans) + between + s.WidthOf(r.Value, px, canvas.SansBold)
		if r.Note != "" {
			wide += note + s.WidthOf(r.Note, atlas.AppNamePx, canvas.Sans)
		}
		if last += step; wide > at.Room {
			last += step
		}
	}
	s.Rows(of, at, at.TitleY, step, max(last, at.TitleY+step)+under, px)
	return last
}

// ways are the names of some links.
func ways(of []application.PlantLink) (names []string) {
	for _, l := range of {
		names = append(names, l.Name)
	}
	return names
}

// PlantTold draws the page of one of the plant's subjects (FR-032 to FR-034).
func (p *Painter) PlantTold(h worded.Head, of application.PlantTold, says string) atlas.Drawn {
	return p.told(h, of, PlantTold, says)
}

// onward is a group of ways on along the foot of a page told in words.
type onward struct {
	title string
	of    []application.PlantLink
	act   atlas.Act
}

// ledOn places groups of ways on over a line, each over the one before; it draws them if draws and
// answers the lowest that what stands over them may reach.
func (s *sheet) ledOn(groups []onward, room image.Rectangle, foot int, from atlas.Act, draws bool) int {
	const over = 20 // from the buttons up to what they are called
	for _, g := range groups {
		if len(g.of) == 0 {
			continue
		}
		names := ways(g.of)
		at := atlas.Leads{Title: g.title, X: room.Min.X, Room: room.Dx(), Top: foot - atlas.LeadTall, TitleY: foot - atlas.LeadTall - over}
		if draws {
			s.LeadOn(names, at, from+g.act)
		}
		foot = s.Over(names, at)
	}
	return foot
}

// told draws a page told in words, whose ways on ask for the acts that start at from.
func (p *Painter) told(h worded.Head, of application.PlantTold, from atlas.Act, says string) atlas.Drawn {
	const (
		apart       = 50 // the words from the photograph
		captionPx   = 34
		captionDown = 42
		factStep    = 72
		factsDown   = 50
		toWords     = 62 // from the facts, over the size of the words
		inPortrait  = 70 // from the photograph down to the words
		airy        = 40 // what the ways on keep from what is over them when they are lifted
	)
	s, at := p.head(h), p.g.Plant.Told
	room := at.Room
	groups := []onward{{"", of.See, ToldSee}, {"In the story of coffee", of.Story, ToldStory}, {"Varieties that come from it", of.Kin, ToldKin}}
	foot := s.ledOn(groups, room, room.Max.Y, from, false)
	box := at.Photo
	if len(of.Story) > 0 {
		box = at.Small
	}
	pictured := of.Shown != "" || of.Layer > 0
	stacked := pictured && !s.g.Wide() && len(of.Facts) > 0
	if !s.g.Wide() && !stacked { // nothing stands beside it
		box.Max.X = room.Max.X
	}
	under := foot // of the photograph with its caption
	if !s.g.Wide() {
		under -= s.leastTall(of.Told, room.Dx(), at.Px) + inPortrait - at.Px
	}
	var caption []string
	if of.Caption != "" {
		caption = s.Broken(of.Caption, box.Dx(), captionPx, canvas.Sans)
		under -= captionDown * len(caption)
	}
	box.Max.Y = min(box.Max.Y, under)
	words := atlas.Column{X: room.Min.X, Room: room.Dx(), TitleY: room.Min.Y + factsDown}
	reach := room.Min.Y
	if pictured {
		shown := box
		if of.Shown != "" {
			shown = p.framed(s, of.Shown, box)
		} else {
			s.Card(box)
			s.cherryIn(box, of.Layer)
		}
		reach = shown.Max.Y
		for _, l := range caption {
			reach += captionDown
			s.Label(l, image.Pt(box.Min.X+box.Dx()/2, reach), box.Dx(), captionPx, canvas.Sans, canvas.Middle)
		}
		if s.g.Wide() {
			words.X = box.Max.X + apart
			words.Room = room.Max.X - words.X
		} else {
			words.TitleY = reach + inPortrait
		}
	}
	switch {
	case stacked:
		s.stacked(of.Facts, image.Rect(box.Max.X+apart*3/5, box.Min.Y, room.Max.X, box.Max.Y))
	case len(of.Facts) > 0:
		words.TitleY = s.facts(of.Facts, words, factStep, toldFactPx) + toWords + at.Px
	}
	reach = max(reach, s.sayWords(of.Told, words, foot, at.Px))
	s.ledOn(groups, room, room.Max.Y-max(0, foot-reach-airy)/2, from, true)
	var own []atlas.Button
	if of.Species.Name != "" {
		own = []atlas.Button{{Label: "Its species", Act: from + ToldSpecies}}
	}
	s.plantStrip(own, of.HasArticle, says, of.Before, of.After)
	if !of.InList {
		return s.Finish(h)
	}
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// stacked draws facts one over the other beside a photograph: what each is, then under that its value.
func (s *sheet) stacked(of []worded.Row, r image.Rectangle) {
	const (
		labelPx    = 36
		leastValue = 36
		first      = 40
		valueStep  = 50
		air        = 80 // from a value to the next label
	)
	y := r.Min.Y + first
	for _, f := range of {
		s.Shrunk(f.Label, image.Pt(r.Min.X, y), r.Dx(), canvas.Sans, canvas.Start, labelPx, atlas.LeastPx)
		px, lines := s.Fitting(f.Value, r.Dx(), canvas.SansBold, toldFactPx, leastValue), []string{f.Value}
		if s.WidthOf(f.Value, px, canvas.SansBold) > r.Dx() {
			lines = s.Broken(f.Value, r.Dx(), px, canvas.SansBold)
		}
		for _, l := range lines {
			y += valueStep
			s.Shrunk(l, image.Pt(r.Min.X, y), r.Dx(), canvas.SansBold, canvas.Start, px, atlas.LeastPx)
		}
		y += air
	}
}
