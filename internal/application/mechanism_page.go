package application

import (
	"fmt"

	"remarkablepro-common/domain/cutaway"

	"inkbrew/internal/domain/mechanisms"
)

// What each drawing of a thing cut open says of itself (FR-045).
const (
	explains     = "This drawing explains. It is not to scale and of no one maker's machine."
	noWayToOpen  = "It is not a guide to opening one."
	whatIsWhat   = "What is what"
	stagesNumber = "The %s stages"
)

// MechanismPage is a mechanism at one of its stages (FR-044). Name is what it is called where its
// title has no room. Tiles and Lines of With are what the drawing is made with; Key are the roles it
// shows. Heading stands over the names of the stages. Said are the words of the stage showing, none
// where no source tells of it; Ways are the pages it leads to.
type MechanismPage struct {
	Name    string
	Stage   int // from 0
	Stages  []string
	Heading string
	Drawn   *cutaway.Stage
	With    *mechanisms.List
	KeyName string
	Key     []*mechanisms.Role
	Said    []string
	Notes   []string // under the drawing
	Ways    []string
	Article bool
}

// TheMechanism is that page.
func (d *Desk) TheMechanism() MechanismPage {
	m, at := d.mechanism(), *d.cutAt()
	of := MechanismPage{
		Name: m.Name, Stage: at.Stage, Heading: fmt.Sprintf(stagesNumber, fewWords[len(m.Stages)]),
		Drawn: &d.Mechanisms.Drawn(m.ID)[at.Stage], With: d.Mechanisms, KeyName: whatIsWhat, Key: d.Mechanisms.KeyTo(m, at.Stage),
		Notes: []string{explains}, Article: d.Article() != "",
	}
	for _, s := range m.Stages {
		of.Stages = append(of.Stages, s.Name)
	}
	if len(m.Stages) == 1 {
		of.Heading = m.Stages[0].Name
	}
	for _, w := range d.stage().Words {
		of.Said = append(of.Said, w.Sentences...)
	}
	if m.Pressure {
		of.Notes = append(of.Notes, noWayToOpen)
	}
	for _, w := range d.mechanismWays() {
		of.Ways = append(of.Ways, w.name)
	}
	return of
}

// SeeStage shows the stage in a place among those of the mechanism showing; FollowMechanism the page
// in a place among those it leads to.
func (d *Desk) SeeStage(at int)        { d.cutAt().Stage = at }
func (d *Desk) FollowMechanism(at int) { d.mechanismWays()[at].see() }
