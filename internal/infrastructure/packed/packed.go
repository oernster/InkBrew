// Package packed holds the data built into the app. The files in data are lists written once from the
// research; cmd/packbrew holds each to the published sources and makes the photographs
// (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"
	"remarkablepro-common/domain/molecules"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/infrastructure/photographs"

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
	"remarkablepro-common/domain/gallery"
)

// The files, then the folders of the drawings, each by the ID of its mechanism, and of the
// photographs.
const (
	CountriesFile   = "countries.json"
	WorldFile       = "world.json" // the sum of all, by FAO
	RegionsFile     = "regions.json"
	ProtectedFile   = "protected.json"
	SpeciesFile     = "species.json"
	SubjectsFile    = "subjects.json"
	DegreesFile     = "degrees.json"
	RoastsFile      = "roasts.json"
	GrindsFile      = "grinds.json"
	ConeFile        = "cone.json"
	ThingsFile      = "things.json"
	RecipesFile     = "recipes.json"
	FiguresFile     = "figures.json"
	GroupsFile      = "groups.json"
	MechanismsFile  = "mechanisms.json"
	RolesFile       = "roles.json"
	TilesFile       = "tiles.json"
	LinesFile       = "lines.json"
	StudiesFile     = "studies.json"
	ValuesFile      = "values.json"
	GapsFile        = "gaps.json"
	EspressoFile    = "espresso.json"
	MoleculesFile   = "molecules.json"
	SolventsFile    = "solvents.json"
	MomentsFile     = "moments.json"
	PeopleFile      = "people.json"
	CustomsFile     = "customs.json"
	ReadingsFile    = "readings.json"
	PhotographsFile = "photographs.json"
	Geometry        = "geometry"
	Photographs     = "photographs"

	under  = "data"
	ending = ".json"
)

// Lists are the files of which each holds one list.
var Lists = []string{
	CountriesFile, WorldFile, RegionsFile, ProtectedFile, SpeciesFile, SubjectsFile, DegreesFile, RoastsFile, GrindsFile, ConeFile, ThingsFile, RecipesFile, FiguresFile, GroupsFile,
	MechanismsFile, RolesFile, TilesFile, LinesFile, StudiesFile, ValuesFile, GapsFile, EspressoFile, MoleculesFile, SolventsFile, MomentsFile, PeopleFile, CustomsFile, ReadingsFile, PhotographsFile,
}

//go:embed data
var files embed.FS

// ErrData is data that is not that of this app.
var ErrData = errors.New("not the data of InkBrew")

// All is everything built in but the photographs themselves.
type All struct {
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

// lists are what the files hold.
type lists struct {
	countries  []growers.Country
	world      []growers.Country
	regions    []growers.Place
	protected  []growers.Protected
	species    []species.Species
	subjects   []subjects.Subject
	degrees    []measured.Degree
	roasts     []measured.Roast
	grinds     []measured.Grind
	cone       []measured.Drawn
	things     []things.Thing
	recipes    []things.Recipe
	figures    []things.Printed
	groups     []groups.Group
	mechanisms []mechanisms.Mechanism
	roles      []mechanisms.Role
	tiles      []mechanisms.Tile
	lines      []mechanisms.LineStyle
	studies    []caffeine.Study
	values     []caffeine.Value
	gaps       []caffeine.Gap
	espresso   []caffeine.Run
	molecules  []molecules.Molecule
	solvents   []caffeine.Solvent
	moments    []moments.Moment
	people     []people.Person
	customs    []customs.Custom
	readings   []readings.Reading
	gallery    []gallery.Photograph
	drawings   map[string][]cutaway.Stage
}

// Load reads what is built in. A failure is a build defect, since the files are part of the
// binary.
func Load() (All, error) {
	in, err := fs.Sub(files, under)
	if err != nil {
		return All{}, err
	}
	return withOutlines(Read(in))
}

// Read reads the data in a folder. Whatever names another thing has to name one that is there.
func Read(in fs.FS) (All, error) {
	l := lists{drawings: map[string][]cutaway.Stage{}}
	var wrong error
	for i, into := range []any{
		&l.countries, &l.world, &l.regions, &l.protected, &l.species, &l.subjects, &l.degrees, &l.roasts, &l.grinds, &l.cone, &l.things, &l.recipes, &l.figures, &l.groups,
		&l.mechanisms, &l.roles, &l.tiles, &l.lines, &l.studies, &l.values, &l.gaps, &l.espresso, &l.molecules, &l.solvents, &l.moments, &l.people, &l.customs, &l.readings, &l.gallery,
	} {
		wrong = errors.Join(wrong, read(in, Lists[i], into))
	}
	for _, m := range l.mechanisms {
		var drawn []cutaway.Stage
		wrong = errors.Join(wrong, read(in, path.Join(Geometry, m.ID+ending), &drawn))
		l.drawings[m.ID] = drawn
	}
	if wrong != nil {
		return All{}, wrong
	}
	if err := l.check(); err != nil {
		return All{}, err
	}
	return All{
		Growers: growers.New(l.countries, l.regions, l.protected, l.world), Species: species.New(l.species), Subjects: subjects.New(l.subjects),
		Measured: measured.New(l.degrees, l.roasts, l.grinds, l.cone), Wares: things.New(l.things, l.recipes, l.figures), Groups: groups.New(l.groups),
		Mechanisms: mechanisms.New(l.mechanisms, l.drawings, l.roles, l.tiles, l.lines), Caffeine: caffeine.New(l.studies, l.values, l.gaps, l.espresso, l.molecules, l.solvents),
		Moments: moments.New(l.moments), People: people.New(l.people), Customs: customs.New(l.customs), Readings: readings.New(l.readings), Gallery: gallery.New(l.gallery),
	}, nil
}

// read takes no field that the app does not know: one misspelt would be lost without a word.
func read(in fs.FS, name string, into any) error {
	f, err := in.Open(name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrData, err)
	}
	defer f.Close()
	from := json.NewDecoder(f)
	from.DisallowUnknownFields()
	if err := from.Decode(into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return nil
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	in, err := fs.Sub(files, path.Join(under, Photographs))
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, id, small)
}
