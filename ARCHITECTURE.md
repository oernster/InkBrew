# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout. What each choice costs is in
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `TestTheWordsAreClean` in `internal/infrastructure/sources`; `cmd/packbrew` against the sources themselves |
| I-11 | Whatever names another thing names one that is there; what has neither a photograph nor a drawing is known by name | `TestBadDataIsRefused` and `TestWhatIsNotHeld` in `internal/infrastructure/packed` |
| I-12 | The laboratory's formulas agree with values worked out apart from the app | the tests of `internal/domain/laboratory` |
| I-13 | A photograph that is not the one chosen or whose licence does not let it be passed on stops the packing | `TestEachPartFindsItsFault` in `cmd/packbrew` |

## 2. Layers

```
internal/domain/
  growers                   the countries with their harvests, areas, yields and exports; the growing places; the
                            protected names
  species, subjects         the species of Coffea; everything told in words: varieties, parts, steps, principles, beliefs
  measured                  the degrees of roast, the measured roasts and grinds
  things                    brewers, tools, grinders and drinks with their recipes and printed figures
  groups                    what is shown together, in the order it is shown in
  mechanisms                the surfaces, the lines and the names of every stage; the patterns they are drawn in
  caffeine                  the studies, their values, the espresso caught in fractions, the molecule, what is missing
  moments, people, customs  the past by part of the world and by sort; the lives; the customs by country
  laboratory                every formula, with the limits of each setting
                            (asides, facts, the photographs, a harvest's figures and a molecule's atoms are the
                            shared module's domain/told, gallery, harvests and molecules)
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared desk; files for each subject
internal/infrastructure/
  packed                    the data and photographs built in and the reading of them
  sources                   what is quoted of each source and the credits
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the app's own pages, on the shared painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/inkbrew                 the composition root
cmd/packbrew                holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packbrew` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Load` refuses data that points at something InkBrew does not hold. The outlines of the countries are the
shared module's.

### 3.2 A subject

Hot coffee and Cold coffee are two subjects over one list. In every layer the pages stand in files of
their group's name: `world`, `plant`, `bean`, `grinding`, `mechanism`, `brewing`, `drinks`, `caffeine`, `decaf`,
`science`, `laboratory` and `history`. A mechanism belongs to Brewing or to Grinding, whichever subject it was opened from;
taking the caffeine out belongs to Caffeine. What joins them is `application/desk.go`,
`application/page.go`, `application/see.go` (the ways from one subject into another),
`layout/layout.go`, `paint/acts.go`, `paint/front.go` and `app/app.go`.

### 3.3 A mechanism in stages

`packed/data/geometry` holds each stage of a mechanism as surfaces, lines and names, already where they
are. Nothing is worked out on the tablet. `mechanisms.json` holds its title, its words and its key; `roles.json` what each
part is made of with its colour and its pattern; `tiles.json` and `lines.json` the patterns and the lines of the app's own.
`paint/cutaway.go` draws any of them on the shared `ui/atlas` cutaway.

### 3.4 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.5 What is kept

| File | Holds |
|---|---|
| `~/.config/inkbrew/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkbrew/experiments.json` | the settings of the experiments |
| `~/.config/inkbrew/notes/` | one file for each thing written about |
| `~/.cache/inkbrew/articles/` | one file an article, with an index |
| `~/.cache/inkbrew/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and which coffee has its turn on it |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every such app has: bookmarks, notes, moves, the head and foot of a page, the lists, the line of time, the choices, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/cutaway`, `ui/atlas` | a drawing of a thing cut open, stage by stage |
| `domain/geography`, `domain/countries`, `infrastructure/countries` | the countries of today on a map |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an app under test, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | the shared one | a copy of it | one fix reaches every app |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| How a mechanism moves | stages, one tap apart | animation | the panel cannot show one |
| Its shapes | outlines made beforehand | outlines worked out on the tablet | each stage was tested part against part before it was built in |
| What tells two surfaces apart | a pattern and a colour | a colour alone | colour alone tells nothing to some eyes and little on this panel |
| What a part is made of | a role with a colour and a pattern | a colour given to each surface | water is the same water in every pot, so one key serves them all |
| Two studies | two charts | one chart of all brewers | they differ in coffee, amounts and what a value is counted against |
| A cold recipe with no temperature | left out | shown with a warning | nobody can keep a temperature that is not said |
| The counts on the front page | counted from the data | written down | a drink left out would make them wrong |
| What has neither photograph nor drawing | a page of words | an empty box or a picture of something else | a picture of something else is a wrong statement |
| A photograph whose maker is not named | left out | shown with no maker | its licence asks for the name |
| The settings of the experiments | a file of their own | the bookmarks' file | they outlive the app's run, whatever page it was left on |
| The laboratory's starting values | set as the desk opens | zeros in a new bookmark | no coffee in no water has no ratio |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
