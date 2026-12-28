// Package application is what the app shows and how it answers the reader: the page showing,
// where each subject was left and the words and figures of each page, ready to be drawn. The
// bookmarks, the notes and the search are the shared desk's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/gallery"

	"inkbrew/internal/domain/caffeine"
	"inkbrew/internal/domain/customs"
	"inkbrew/internal/domain/groups"
	"inkbrew/internal/domain/growers"
	"inkbrew/internal/domain/measured"
	"inkbrew/internal/domain/mechanisms"
	"inkbrew/internal/domain/moments"
	"inkbrew/internal/domain/people"
	"inkbrew/internal/domain/readings"
	"inkbrew/internal/domain/species"
	"inkbrew/internal/domain/subjects"
	"inkbrew/internal/domain/things"
)

// Sources are what the pages show.
type Sources struct {
	Growers    *growers.List
	Species    *species.List
	Subjects   *subjects.List
	Measured   *measured.List
	Wares      *things.List
	Groups     *groups.List
	Mechanisms *mechanisms.List
	Caffeine   *caffeine.List
	Moments    *moments.List
	People     *people.List
	Customs    *customs.List
	Readings   *readings.List
	Gallery    *gallery.List
	Outlines   *countries.Outlines
}

// Experiments keeps the settings of the experiments over a restart.
type Experiments interface {
	// Read is what was kept; the zero one when there is nothing.
	Read() (LaboratoryAt, error)
	Write(LaboratoryAt) error
}

// Own is what the app asks of the tablet itself. Today is the day by its clock.
type Own struct {
	Today       func() dates.Date
	Experiments Experiments
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page Page
	own  Own
	log  logging.Logger
}

// Open is the desk on the front page with each subject as it first shows (FR-009), the experiments
// as they were left and the bookmarks. A state that cannot be read is logged and leaves none of
// it.
func Open(from Sources, own Own, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{Sources: from, own: own, log: log}
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	d.takeUp()
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk, which shows the
// page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}

// topic is a subject as the shared desk uses it; nil for the front page. A page that another
// file has of a subject answers by a topic of its own over that of the subject.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := ofOne{Desk: d, of: s}
	switch s {
	case World:
		return worldTopic{rest}
	case Plant:
		return plantTopic{rest}
	case Bean:
		return beanTopic{rest}
	case Grinding:
		return d.cutOpen(grindingTopic{Desk: d}, d.page.Grinding.View == GrinderCutOpen)
	case Brewing:
		return d.cutOpen(brewingTopic{rest}, d.page.Brewing.View == BrewerCutOpen)
	case Hot, Cold:
		return drinksTopic{rest}
	case Caffeine:
		if d.page.Caffeine.onDecaffeination() {
			return decafTopic{caffeineTopic{rest}}
		}
		return caffeineTopic{rest}
	case Science:
		return scienceTopic{rest}
	case History:
		return historyTopic{Desk: d}
	case Laboratory:
		return laboratoryTopic{rest}
	}
	return nil
}

// cutOpen is a subject's topic, else that of the drawing of one of its things cut open.
func (d *Desk) cutOpen(t atlas.Topic[Page], shows bool) atlas.Topic[Page] {
	if shows {
		return mechanismTopic{t, d}
	}
	return t
}

// OnAMechanism and OnDecaffeination say that the page showing is one of those that a file of their
// own has within another subject.
func (d *Desk) OnAMechanism() bool {
	return d.page.Subject == Grinding && d.page.Grinding.View == GrinderCutOpen || d.page.Subject == Brewing && d.page.Brewing.View == BrewerCutOpen
}

func (d *Desk) OnDecaffeination() bool {
	return d.page.Subject == Caffeine && d.page.Caffeine.onDecaffeination()
}

// ofOne is what every topic begins with: the desk and the subject whose name heads its pages.
type ofOne struct {
	atlas.Bare
	*Desk
	of Subject
}
