# InkBrew: Requirements

Written on 2026-12-28 from the user's plan of the same day. The drawings of phase 1 were approved the same day.

## 1. Introduction

### 1.1 Purpose

Everything about coffee, from bean to pot, for the reMarkable Paper Pro. It lets the reader go from a country that grows
coffee to the plant, to what is done to the bean, to the grinder, to the pot, to the drink, hot or cold. It tells what
has been measured of the caffeine in a cup and under which conditions. A small laboratory lets the reader work the
figures. Each statement says who makes it. Everything but the full articles is built in, so that part needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Three phases. **All are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | World, Plant, Bean, Grinding, Brewing with its recipes, Hot coffee, Cold coffee, Caffeine, Science, History, Laboratory (ratio, extraction, amount of caffeine, dilution), handwritten notes, a coffee of the day |
| 2 | 1.1.0 | My coffee: the reader's own equipment, beans, recipes and brews; brewing step by step with a timer; a passport; tastings; a copy of it all |
| 3 | 1.2.0 | Laboratory: cooling, ice, flow through a bed of coffee, sizes of grounds, hardness of water; blind tasting; prices through time |

Won't this time:

- Newer figures by download: newer figures come with a new version of the app.
- A roast curve of the reader's own brought in as a file: the shared code has no way to bring one in.
- How much coffee is drunk in each country: the only free figures contradict themselves (section 2.3).
- Production of Arabica and Robusta apart: no free source was found that gives it for every country.
- A list of what was read lately: Bookmarks serve that.
- Links to Chronarium, InkEpoch or InkFromage: none of them has to be there.

Out of scope (decided, not deferred):

- Coffee substitutes: chicory, barley, acorn, dandelion and the like. A sentence of a source that names one inside a
  coffee drink stays as it is.
- Advice on how much caffeine to take, on when to take it, on sleep or on health; a tally of what the reader drank.
- What to buy, where to buy it, what it costs in a shop, investing or trading.
- The flavour wheel and the lexicon of others.
- Opening, changing or defeating any part of a machine that holds pressure; making nitrogen coffee at home.
- How to take the caffeine out of coffee at home.
- How long a coffee keeps, unless a food safety authority says it.
- Text written or summarised by AI.
- Animation, sound, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named study or table published), Worked out (the app's own arithmetic) or Schematic (a drawing that explains, not to scale) |
| Species | A species of *Coffea* that Kew accepts. Robusta is a trade name of *Coffea canephora*; Excelsa belongs to *Coffea dewevrei* |
| Variety | A cultivated sort within a species or a cross, such as Bourbon |
| Harvest | Green coffee grown in a country in a year, in tonnes, as FAO gives it |
| Flag | FAO's word for where one figure comes from: official, estimated, worked out by FAO, from another body or missing |
| Brewer | A thing coffee is made in, such as the Moka pot |
| Way of brewing | What a brewer does, such as steeping. A drink is not a way of brewing |
| Recipe | Amounts and steps as one source gives them |
| Ratio | Grams of water poured in to one gram of dry coffee, written 1:15. For espresso it is grams of drink to one gram of coffee and says so |
| Solids | What is dissolved in the drink, as a share of its mass |
| Extraction | The share of the dry coffee that is in the drink |
| Concentration | Caffeine in a given volume or mass of drink |
| Amount | All the caffeine in one drink: its concentration times its volume |
| Measurement | One value a study or a food table printed, with its unit, its basis and its conditions |
| Basis | What a value is counted against: a volume of drink, a mass of drink, one serving or a mass of dry coffee |
| Study | One published paper or one food table |
| Moment | One dated event, each with its sort |
| Custom | A way of making and sharing coffee that belongs to a people or a place |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Kew, World Checklist of Vascular Plants, version 16
- FAO, FAOSTAT, crops and livestock products
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkFromage: REQUIREMENTS.md, the nearest app in shape (world, steps, food tables, passport)
- Luminarium: REQUIREMENTS.md (drawings in stages, laboratory), WildFolio: REQUIREMENTS.md (notebook and journal)
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. A jar of instant coffee is as welcome as a lever machine.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in
RGB565, taps in surface pixels and a rotation code on connecting and on every turn. The tablet falls asleep within
seconds of the last touch and every program on it stands still until it wakes; the shared `awake` package holds it awake
while a program asks.

The sources, measured on a computer on 2026-12-28:

| Source | What it gives | Measured |
|---|---|---|
| Kew | Species, where each is native and where it was taken | 134 accepted species, 66 of them native to Madagascar |
| Wikipedia, open papers | The plant, processing, roasting, chemistry, water and taste | 126 subjects in 370 sentences; seven varieties have a photograph worth showing; 12 well known ones, Typica and SL28 among them, have no article of their own |
| FAOSTAT | Harvest, area, yield and trade | 1961 to 2024; 78 countries with a harvest in 2024, of which 27 figures are official (79.7% by mass). Nicaragua has no figure for 2024. The figure of the Central African Republic for 2024 is 324,923 t beside exports of 50 t |
| Wikipedia, registers of protected names | Growing regions | 156 places, 103 of them growing coffee now; 14 names with a document in English |
| Wikipedia, Ukers (1922), patents of the United States | History | 193 moments, 35 people, 12 coffeehouses, 17 customs, 16 patents |
| Wikipedia, Wikibooks, open papers, old cookery books | Brewers, grinders and drinks | 123 things, 102 with sentences and 96 with a photograph; 117 entries of amounts, 59 of them whole recipes that need no caution, for 29 ways and drinks |
| Open papers, two national food tables | Caffeine | 270 usable measurements of 299 from 16 papers and 2 tables. All 24 of the one paper with eight brewers are held back: 11 of them hold more caffeine than the coffee could give |
| The same | Series | 48 espressos caught in fractions, 162 filter brews, five grinds, 43 capsules, four roasts by their markers, three measured grinds |

No sound free measurement was found of the caffeine in Moka coffee, in Turkish coffee or in a brewed decaffeinated
coffee. FAO's "food supply" of coffee is what is left over in its accounts: 1.07 kg a head in Brazil for 2024 against 6.16
for 2018; it is not used.

The counts are those of the research. What the app ships is counted again when its data are made.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkBrew"; its folder is
  `/home/root/xovi/exthome/appload/inkbrew`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a
  piece a second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests;
  domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the
  sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Mass and volume are never exchanged for one
  another.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of brown beans at eleven degrees of roast can be told apart on the panel | The user, on the tablet | The first build shown on the tablet |
| A-2 | Figures that change while a brew runs can be redrawn alone, often enough to be of use, with the tablet held awake | A timing run on the tablet, by arrangement with the user | Before phase 2 is drawn |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkBrew shall show a front page with one tile for each subject in that release; a tap on a tile opens its subject.
Acceptance: 1.0.0 shows eleven tiles; 1.1.0 shows twelve, My coffee among them.

**FR-002 Label of a page** (Must, phase 1)
InkBrew shall show on every subject's page the word Sources, Measured, Worked out or Schematic for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkBrew shall name on every subject's page the source of its figures, words and pictures with their licence; a photograph
also names its maker.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkBrew shall show the subject's sources, their versions and
licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkBrew shall write "not known" in its place.
Acceptance: the harvest of Nicaragua for 2024 shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkBrew shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes
it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkBrew shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkBrew shall draw whatever is showing again in the landscape layout for codes 1 and 2
and in the portrait layout for codes 0 and 3, keeping the choices, the stage, the settings of an experiment and an
article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkBrew starts, it shall show the front page. When the reader taps a tile, InkBrew shall show the page that subject
opens on. Until it is closed, the choices made and the settings of each experiment stay as they were left.
Acceptance: set the coffee to 30 g, go to the front page, open the experiment: it is still 30.

**FR-010 Corner menu** (Must, phase 1)
InkBrew shall offer in the shared corner menu: About these figures, About, Licence, Close InkBrew and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkBrew shall describe each thing with whole sentences of its source, unchanged, taken from a revision or a page that is
recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkBrew shall show the Wikipedia article of what is showing in the shared reader
(its credits at the end) and keep it with its pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkBrew shall say on the page whether Wi-Fi is needed, Wikipedia is
busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkBrew shall list what matches: a word of a name starting with them,
another name it goes by or its name in its own language. Accents count for nothing.
Acceptance: "bialetti" lists the Moka pot; "ca phe" lists cà phê sữa đá; "french press" lists the cafetière.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkBrew shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, InkBrew shall open the shared notebook for it; everything written
is listed from Bookmarks. A page about no one thing offers no Notes.
Acceptance: a note on a recipe is there after a restart; the list of brewers has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkBrew shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
InkBrew shall show everything in English but proper names; a drink, a pot or a custom may also show its name in its own
language beside the English one.
Acceptance: every custom has an English name; no picture's own words are in another language but a maker's name.

**FR-019 Coffee of the day** (Must, phase 1)
InkBrew shall show on the front page one brewer, drink, plant or custom that has a photograph. It shall be the same one
all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same one on every start; none comes twice before each has come once.

**FR-020 No picture held** (Must, phase 1)
If no free photograph or drawing of a thing is held, then InkBrew shall lay the page out without a place for one.
Acceptance: a test finds no empty box on any page.

**FR-021 No way to nowhere** (Must, phase 1)
If a thing has no recipe, mechanism, measurement or article, then InkBrew shall show no button for it.
Acceptance: a test finds something behind every button of every page.

### 3.2 Phase 1: World

**FR-022 The map of harvests** (Must)
World shall open on a map of the world with each country that harvested coffee in the chosen year filled in one of five
steps, told apart by hue and by pattern, with the key on the page; it shall show the year and the world's harvest. A tap on a country
opens it.
Acceptance: Brazil stands in the highest step for 2024; the key names all five steps and "not known".

**FR-023 Another year** (Must)
When the reader steps the year, InkBrew shall draw the map of that year, from 1961 to the last year held.
Acceptance: 2023 shows Nicaragua filled; 2024 shows it as not known.

**FR-024 The countries as a list** (Must)
InkBrew shall list the countries of the chosen year with harvest, area and yield, sorted by any of the three or by name,
each figure with its flag's word where it is not official.
Acceptance: the Central African Republic's figure for 2024 shows that it is not official.

**FR-025 One country** (Must)
InkBrew shall show for a country its map with its growing places numbered and named in a key, its harvest through time as
a chart, its words and its moments and customs, each of which a tap opens. A place the source tells of only in the past
says "in the past".
Acceptance: every number on every map has its name on the same page at every zoom.

**FR-026 A large harvest and hardly any exports** (Must)
Where a country's exports of green coffee in a year are under a hundredth of a harvest of more than 10,000 t, InkBrew shall
write both figures beside each other and give no verdict on them.
Acceptance: a test lists the countries this marks; the Central African Republic in 2024 is one.

**FR-027 Never added up twice** (Must)
InkBrew shall show China as the mainland alone and shall never add FAO's several rows for China.
Acceptance: the world's harvest equals FAO's own row.

### 3.3 Phase 1: Plant

**FR-030 The plant** (Must)
Plant shall open on five groups: species, varieties, the parts of the plant, how it is grown, pests and diseases; each
with a photograph and its number.
Acceptance: the numbers equal those a test counts in the data.

**FR-031 One species** (Must)
InkBrew shall show for a species its scientific name with its authors, where Kew says it is native and where it was taken
as a map, its other names and its words where a source has any.
Acceptance: Robusta leads to *Coffea canephora*; the list says how many species Kew accepts.

**FR-032 One variety** (Must)
InkBrew shall show for a variety its species or its parents, its words and its photograph where a sound one is held.
Acceptance: Typica shows its cherries.

**FR-033 Where sources differ** (Must)
Where two sources say different things, InkBrew shall show both, each with its source.
Acceptance: the home of Arabica and the share of peaberries each show two.

**FR-034 From flower to seed** (Must)
InkBrew shall show a cherry cut through, marked Schematic, with its layers numbered and named; a tap on a layer opens it.
Acceptance: skin, pulp, mucilage, parchment, silverskin and bean are each reached.

### 3.4 Phase 1: Bean

**FR-035 From cherry to roast** (Must)
Bean shall open on two rows of steps in order: what is done to the cherry, with the ways side by side (natural, washed,
honey, wet-hulled), then roasting.
Acceptance: each step opens its page.

**FR-036 Eleven degrees of roast** (Must)
InkBrew shall show eleven photographs of one coffee from unroasted to the darkest, one step at a time, each with the
temperature its photographer gives in Fahrenheit and the Celsius worked out from it; it shall say that names for roasts are not the same everywhere.
Acceptance: the first is unroasted; the last is the one at 480 °F.

**FR-037 Measured roasts** (Must)
InkBrew shall chart four roasts by their measured moments, time against temperature, points only and joined by a
dashed line that says it is not measured. It shall say that the study takes the first point as the heat of the roaster and the
others as that of the beans.
Acceptance: the points equal the paper's table.

**FR-038 The civet** (Must)
Where InkBrew tells of coffee from the civet, it shall show the sentences about caged animals on the same page.
Acceptance: a test finds both on that page.

### 3.5 Phase 1: Grinding

**FR-040 Grinders by hand and by motor** (Must)
Grinding shall show the grinders in two groups of equal size on the page, by hand and by motor, with the burrs after them.
Acceptance: mortar, box mill and hand grinder stand in the first; blade and burr grinder in the second.

**FR-041 Measured grinds** (Must)
InkBrew shall chart the three measured grinds, share against size, each with its own dash and name; it shall tell how solids and
draining time changed over five grinds of one coffee.
Acceptance: the points equal the source; the page names the study and says that the sizes of one grinder's settings are
not those of another.

### 3.6 Phase 1: Brewing

**FR-042 The brewers** (Must)
Brewing shall show the brewers in six groups: steeped, poured through, heated in the pot, espresso, instant with capsules and
pods, tools; each with a photograph where one is held.
Acceptance: each brewer stands in one group; instant coffee has a page like any other.

**FR-043 One brewer** (Must)
InkBrew shall show for a brewer its photograph, its words, how it works, its recipes, its drinks, its people, its patent and
its measured caffeine, each of which a tap opens where it is held.
Acceptance: the Moka pot leads to its mechanism and to its recipes and says "no sound measurement of its caffeine was
found".

**FR-044 Stage by stage** (Must)
InkBrew shall show the brewers it holds a mechanism for cut open and marked Schematic, their parts numbered and named, one
stage at a time, with water, coffee and steam told apart by hue and by pattern; two arrows step on and back.
Acceptance: a test finds a name for every number and no part lying over another.

**FR-045 Drawn to explain** (Must)
InkBrew shall write on each such page that the drawing is not to scale and is of no one maker's machine; where the machine
holds pressure it shall add that the drawing is not a guide to opening one.
Acceptance: inspection of the golden images.

**FR-046 The recipes** (Must)
InkBrew shall list the recipes by brewer and drink with coffee, water, ratio, temperature and time; the reader may choose hot
or cold. What a source does not give is left as "not given"; a recipe with no amounts at all
is told as "told in words".
Acceptance: every recipe of the data with no caution is in the list once.

**FR-047 One recipe** (Must)
InkBrew shall show a recipe's amounts, its words and its source and say what it was made for: a cookery book, a navy's galley
or a study in a laboratory, which "was made to compare brews, not for taste". It leads to the ratio in the Laboratory with
its amounts filled in. Where the printed words are garbled InkBrew shall give the steps in plain words of its own and say so.
Acceptance: 15 g and 225 g open the ratio at 1:15.

**FR-048 Cold and not cold enough** (Must; the failure path of FR-046)
If a cold recipe steeps or drips above 5 °C or gives no temperature, then InkBrew shall leave the recipe out and tell of the
way of brewing alone.
Acceptance: a test finds no such recipe in the data.

### 3.7 Phase 1: Hot coffee and Cold coffee

**FR-050 Hot coffee** (Must)
Hot coffee shall show the drinks in three groups: coffee alone, with milk, with spirits.
Acceptance: each drink stands in one group.

**FR-051 Cold coffee** (Must)
Cold coffee shall open on two groups with a sentence of a source for each: brewed cold, iced or mixed cold; it shall
have a tile of its own.
Acceptance: cold brew stands in the first; frappé, freddo and cà phê sữa đá in the second.

**FR-052 One drink** (Must)
InkBrew shall show for a drink its names, its photograph, its words, where it is from where a source says so, the brewer it
begins with and its recipes. Where a source gives proportions, InkBrew shall draw a cup filled by them, each part named.
Acceptance: a drink whose source gives no proportions shows no such cup.

**FR-053 No one right cup** (Must)
InkBrew shall write on the page of every drink with proportions that they are its source's and that others make it otherwise.
Acceptance: inspection of the golden images.

### 3.8 Phase 1: Caffeine

**FR-055 What caffeine is** (Must)
Caffeine shall open on its molecule, drawn from recorded positions of its atoms, with its formula, its molar mass and doors to:
measured in the cup, measured in the bean, through an espresso, taking it out.
Acceptance: the drawing has 8 carbon, 4 nitrogen and 2 oxygen atoms.

**FR-056 The measurements by study** (Must)
InkBrew shall list the studies with what each measured, its basis and its number of values; a tap opens one.
Acceptance: the values that are held back are in none of them.

**FR-057 One study** (Must)
InkBrew shall chart the values of one study with one basis as bars in the study's own unit, with the spread where it is
printed, what the spread is and the conditions they share.
Acceptance: no chart holds values of two studies or of two bases.

**FR-058 One value** (Must)
InkBrew shall show for a value all that its source gives: coffee, roast, grind, amounts, time, temperature, method of analysis,
number of samples; whether it was measured or worked out by its authors.
Acceptance: what is missing reads "not given".

**FR-059 Strong is not much** (Must)
InkBrew shall write on every page of measurements whether it shows concentration or amount; it shall write there that the
value is of that study's coffee, not of the reader's cup.
Acceptance: inspection of the golden images.

**FR-060 Through an espresso** (Must)
InkBrew shall chart, for a chosen flow, grind and temperature, the caffeine and the solids in each part of an espresso
against the mass that has run through.
Acceptance: the points of one run equal the paper's file.

**FR-061 No sound value** (Must; the failure path of FR-056)
If no sound value is held for a brewer, then InkBrew shall say so on Caffeine's page of gaps, with the reason.
A value that one paper repeats from another is not held.
Acceptance: Moka, Turkish and brewed decaffeinated coffee are named there.

**FR-062 Decaffeination** (Must)
InkBrew shall tell how caffeine is taken out with water, carbon dioxide, ethyl acetate and dichloromethane in the words of its
sources and give what is left as printed; it shall never call such a coffee free of caffeine.
Acceptance: a person reads every sentence before release.

### 3.9 Phase 1: Science

**FR-063 The principles** (Must)
Science shall list the principles in eight groups: what is in the bean, getting it out, water, milk and foam, taste, heat,
keeping it fresh, instant coffee; each has one short line under its name. Besides them stands a list of common beliefs that a
source has put to the test.
Acceptance: each principle stands in one group; no sentence speaks of illness, medicines, pregnancy or how much is safe.

**FR-064 One principle** (Must)
InkBrew shall show a principle's words, its formula where it has one with each letter explained and a drawing marked Schematic
where one is made; it leads to the experiment that shows it.
Acceptance: the page on extraction leads to that experiment.

**FR-065 A belief and its test** (Must)
InkBrew shall show for a belief what a study found and under which conditions, never "true" or "false"; where a second
study found otherwise it is named beside the first.
Acceptance: a test finds the source and its conditions beside each.

### 3.10 Phase 1: History

**FR-066 Through time** (Must)
History shall open on the moments in order, each with its date as its source writes it, its sort and its place, below one line of
time for each part of the world; the reader may choose a part of the world or a sort. Marks with no room beside one another
are drawn as one with their number.
Acceptance: Africa has a line of its own; a legend is never drawn as a date.

**FR-067 One moment** (Must)
InkBrew shall show a moment's date, place, sort, words and source; it leads to the brewer, the people and the country it is about.
The day a patent was filed stands apart from the day it was granted.
Acceptance: a legend carries the word legend above its name.

**FR-068 Slavery, forced labour and land** (Must)
InkBrew shall show moments of slavery, forced labour and land in the timeline and on the page of their country, in the words of
their source, as sorts of their own.
Acceptance: each of the three sorts can be chosen.

**FR-069 The people** (Must)
InkBrew shall list the people in the order they lived and show for each a portrait where a sound one is held, dates, words and
what they are joined to. A credit that is disputed is shown on the page of each person it names.
Acceptance: Kaldi is called a legend; the patent for the press pot shows the inventor it names beside the usual story.

**FR-070 Customs** (Must)
InkBrew shall show the customs by country, each with its English name, its own name and its words.
Acceptance: all 17 are reached from their country and from History.

### 3.11 Phase 1: Laboratory

**FR-071 Every experiment** (Must)
InkBrew shall list the experiments of that release and show on each its settings with their units, its result, a chart or a
drawing, its formula, what it takes for granted, its source and Reset; what it shows is labelled Worked out.
Acceptance: Reset gives the settings of the first start; 1.0.0 shows four, 1.2.0 shows nine.

**FR-072 Limits of a setting** (Must; the failure path of FR-071)
If a step would take a setting past its limit, then InkBrew shall leave it at the limit and write the limit beside it.
Coffee runs from 1 to 100 g, water from 10 to 2000 g, a drink from 5 to 2000 g, solids from 0 to 20%, caffeine from 0 to
400 mg/100 mL, a cup from 10 to 500 mL, what it is made up to as far as 1000 mL.
Acceptance: the mass of coffee never reaches 0.

**FR-073 Ratio** (Must)
When the reader sets a mass of coffee and a mass of water, InkBrew shall show the ratio; when the reader holds the ratio and
changes one of them, InkBrew shall show the other. It shall say that grind and time do not scale with them.
Acceptance: 20 g and 300 g give 1:15; at that ratio 32 g of coffee needs 480 g of water.

**FR-074 Extraction** (Must)
When the reader sets the dry coffee, the mass of the drink and its solids, InkBrew shall show how much of the coffee is in the
drink; it shall say that what stays in the wet grounds is not counted and that no one value is right.
Acceptance: 18 g, 36 g and 9% give 18%; 20 g, 260 g and 1.35% give 17.55%.

**FR-075 More than there is** (Must; the failure path of FR-074)
If the result is above 100%, then InkBrew shall say that more would be dissolved than there was coffee.
Acceptance: 10 g, 200 g and 6% show the words.

**FR-076 Amount of caffeine** (Must)
When the reader sets a concentration and a volume, InkBrew shall show the amount of caffeine; a value of a study may be put in
with a tap. It shall draw two cups beside each other so that a strong small one can hold less than a weak large one.
Acceptance: 150 mg/100 mL in 40 mL gives 60 mg; 40 mg/100 mL in 250 mL gives 100 mg.

**FR-077 Dilution** (Must)
When the reader sets a concentration, a volume and the volume it is made up to, InkBrew shall show the new concentration and that
the amount of caffeine stays as it was.
Acceptance: 150 mg/100 mL and 40 mL made up to 160 mL give 37.5 mg/100 mL and 60 mg.

**FR-078 Not made smaller** (Must; the failure path of FR-077)
If the last volume would be less than the first, then InkBrew shall leave it at the first and say so.
Acceptance: a test on both sides.

**FR-079 Not advice** (Must)
InkBrew shall write on both experiments with caffeine that they work out what is in a cup and say nothing of how much to drink.
Acceptance: inspection of the golden images.

### 3.12 Phases 2 and 3

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to FR-005, FR-011 to FR-021, FR-071 and
FR-072 hold for each.

**FR-080 My equipment and my beans** (Must, phase 2)
When the reader adds a thing they brew with or a bag of coffee, InkBrew shall keep it by hand first, by keys where wanted: name,
maker, kind, setting of the grinder; for a bag its roaster, origin, process, roast date, day opened, mass and what is left. A
kettle and a jar of instant are entries like any other.
Acceptance: an entry is there after a restart; an update of the app leaves it as it was.

**FR-081 My recipes** (Must, phase 2)
When the reader takes a copy of a recipe or starts one of their own, InkBrew shall keep it apart from those built in.
Acceptance: the built-in recipe is the same after its copy was changed.

**FR-082 Brewing step by step** (Must, phase 2)
When the reader starts a recipe, InkBrew shall show its steps one at a time, go on when the reader taps and count the time of a step
where the recipe gives one, with pause and go on.
Acceptance: a step of 30 s shows 30 s after 30 s of the clock that runs on in sleep.

**FR-083 Asleep while counting** (Must, phase 2; the failure path of FR-082)
If the tablet slept while a step was counted, then InkBrew shall show the time that passed by the clock that runs on in sleep and say
that the tablet slept.
Acceptance: a test with a clock that jumps by 90 s.

**FR-084 A brew** (Must, phase 2)
When the reader writes down a brew, InkBrew shall keep the recipe as it was, the equipment, the bag, what was really used, the time,
the taste by hand, stars if wanted and measured solids if there are any. It shall take the coffee from the bag only when asked.
Acceptance: changing the recipe later leaves the brew as it was.

**FR-085 Passport and tastings** (Must, phase 2)
InkBrew shall show which of the growing countries it holds the reader has written a brew from, as a map and as a number of those it
holds; it shall list the tastings.
Acceptance: a brew with an unknown origin counts for no country.

**FR-086 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, InkBrew shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

**FR-087 An entry that cannot be saved** (Must, phase 2; the failure path of FR-080 to FR-084)
If an entry cannot be saved, then InkBrew shall say so and keep what was entered on the screen.
Acceptance: with the folder read-only, the words are shown.

**FR-088 A copy of it all** (Must, phase 2)
When the reader asks for a copy, InkBrew shall write all their entries into one folder on the tablet and name it on the screen.
Acceptance: as InkFromage's.

**FR-090 Cooling and ice** (Must, phase 3)
When the reader sets a start, a room and a rate, InkBrew shall chart the ideal cooling; with ice it shall work out what melts from the
heat of melting. It shall say that a real cup loses heat in other ways too.
Acceptance: 90 °C in 20 °C at 0.05 a minute gives 62.46 °C after 10 minutes.

**FR-091 Flow through a bed** (Must, phase 3)
When the reader sets a permeability, an area, a pressure, a viscosity and a depth, InkBrew shall show the flow by Darcy's law; it shall
say that a real bed swells and shifts and that this sets no machine.
Acceptance: the flow doubles with the pressure and halves with the depth.

**FR-092 Sizes of grounds** (Must, phase 3)
When the reader sets a width, InkBrew shall show the surface to volume of an ideal ball, 6 over its width, beside the measured grinds.
Acceptance: half the width gives twice the value.

**FR-093 Hardness of water** (Must, phase 3)
When the reader sets calcium, magnesium and hydrogen carbonate, InkBrew shall show hardness and alkalinity apart, each as mg/L of
calcium carbonate; it shall call no water the best.
Acceptance: worked twice from the molar masses before it is built.

**FR-094 Blind tasting** (Must, phase 3)
When the reader starts a blind tasting, InkBrew shall give each cup a number by chance, keep the names covered until asked and show the
reader's own scores with how many there are.
Acceptance: the names show only after the last cup or when asked.

**FR-095 Prices through time** (Could, phase 3; waits on Q-2)
InkBrew shall chart the yearly price of Arabica and Robusta in the money of the day or of one year, with no forecast.
Acceptance: the points equal the source.

### 3.13 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with reference values worked out in two ways apart from the app to 1 part in 1,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | A test over every value shown |
| NFR-GEOMETRY-001 | In every stage of a drawing no part lies over another by more than the width of a drawn line, unless the data names the pair | A test that steps each through its stages |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: areas differ in pattern, lines in their dashes, parts carry numbers | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched or a step is being counted, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every brewer, drink or variety; that a study's figures are those of coffee in general. Both are said in
About these figures.

### 3.14 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.15 Data requirements

- **Countries:** harvest, area, yield and trade by year, each with its flag; growing places with their position where one is known.
- **Species, varieties, parts, steps, brewers, grinders, drinks, principles, customs, people, moments:** a stable name, other names,
  words with their source and what each leads to.
- **Recipes:** amounts as the source prints them with their units, words, what it was made for.
- **Measurements:** the value as printed, its unit, basis and conditions, its spread and what the spread is, whether it is
  measured or worked out by its authors, whether it is held back and why.
- **Drawings in stages:** the outline of every part and its place at every stage.
- **Photographs:** each with its maker, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the pens as last left, the settings of the experiments and articles; from 1.1.0 the reader's own entries. They stay
  until the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia, Wikibooks | CC BY-SA 4.0 | Sentences, recipes and articles, each from a recorded revision |
| Open papers | CC BY 4.0, paper by paper | Measurements, series, sentences and recipes |
| Kew, World Checklist of Vascular Plants | CC BY 3.0 | Names and where species are native |
| FAOSTAT | CC BY 4.0 with terms of FAO's own; the user agreed to its use on 2026-12-28 | Harvest, area, yield and trade |
| USDA SR Legacy | CC0 1.0 | Caffeine in foods |
| Australian Food Composition Database | CC BY 4.0 | Caffeine in foods |
| Register of protected names of the European Union | CC BY 4.0 | Words on growing regions |
| Ukers 1922, Farmer, the United States Navy's cookery book, patents of the United States | Out of copyright in the United States or a work of its government | Recipes, dates |
| Wikidata | CC0 1.0 | Dates of people that no article gives, each from a recorded revision |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Maps |

Left out: World Coffee Research's catalogue, which may be passed on only unchanged and unsold; the International Coffee Organization's
figures, which are for members and subscribers; the standards and the flavour wheel of the Specialty Coffee Association; pictures the
Science Museum Group gives for non-commercial use only.

InkBrew is not connected with any of them, nor with any maker of coffee or machines; it uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling: cafetière, not French press, which Find also knows. A quoted sentence keeps its source's spelling.
Names in other languages keep their accents; those in letters the type does not hold, such as Japanese, are written in Latin letters.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a study's figure taken for the reader's own cup; FR-057, FR-058, FR-059
and FR-079 answer it. The next is food kept too warm: FR-048 answers that. The next is a machine under pressure: FR-045 answers that.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Parchment, espresso brown, copper and burgundy | Pure colours on white | Muted shades read as grey on this panel |
| Five tabs | Eleven tiles on a front page with the coffee of the day | As the other apps |
| My coffee in the first release | A release of its own, straight after | Its timer has to be tried on the tablet first; the encyclopaedia need not wait for it |
| Original explanations | Sentences of the sources, unchanged | No text written by AI |
| One chart of all brewers' caffeine | One chart for each study | Studies differ in coffee, amounts and basis; the one with eight brewers fails its own arithmetic |
| World Coffee Research for varieties | Wikipedia and open papers | Its terms do not allow it |
| Consumption by country | Not offered | The only free figures contradict themselves |
| Recipes for cold brew at room temperature | Left out | No food safety authority's words allow them |
| Roast curves brought in as a file | Measured roasts built in | The shared code has no way to bring one in |
| Content packs, downloaded and installed | Built into the app | Nothing can be half installed |
| Handwriting as an extra | Handwriting first | The pen is why people own this tablet |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-2 | The World Bank gives its price table under CC BY 4.0; the coffee prices in it come from the International Coffee Organization. May they be used? | The user | Before phase 3 is drawn |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheSubjects`, `TestWhatTheTilesShow`; `ui/app`: `TestBeanOpens`, `TestBrewingOpens`, `TestCaffeineOpens`, `TestDecafOpens`, `TestDrinksOpens`, `TestGrindingOpens`, `TestHistoryOpens`, `TestLaboratoryOpens`, `TestMechanismOpens`, `TestPlantOpens`, `TestScienceOpens`, `TestWorldOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage`, `TestTheCreditOfADrawing`, `TestTheHeadsOfCaffeine`, `TestThePageOfEachBrewer`, `TestWhatStandsRoundThePlant` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestAGrinder`, `TestEachSubjectsPage`, `TestTheCreditOfADrawing`, `TestTheHeadsOfCaffeine`, `TestWhatStandsRoundThePlant`, `TestWhatThePagesOfTheBeanAreCalled`, `TestWhatThePagesOfTheWorldAreCalled`, `TestWhoseTheBrewersAre`; `cmd/packbrew`: `TestAGoodListPasses`; `infrastructure/sources`: `TestTheCreditsNameEverySource`, `TestTheWordsAreClean` |
| FR-004 | `application`: `TestAboutTheGrinders`, `TestAboutTheseFigures`, `TestBehindTheValues`, `TestDecaffeinationIsFound`, `TestTheRestOfABelief`, `TestWhatIsBehindTheRecipes`, `TestWhatNoSourceTellsOf`, `TestWhatStandsRoundThePlant`, `TestWhatThePagesOfTheWorldAreCalled`; `domain/readings`: `TestTheDayInWords` |
| FR-005 | `application`: `TestAGrinder`, `TestAWorldOfWhichNothingIsKnown`, `TestFromMomentToMoment`, `TestSteppingTheYear`, `TestTheFigures`, `TestTheList`, `TestWhereASpeciesIsOffTheMap` |
| FR-006 | `application`: `TestABookmarkOfNothing`, `TestADrawingIsKeptAndFound`, `TestAKeptExperiment`, `TestAPrincipleIsFoundAndKept`, `TestBookmarks`, `TestFindingAGrinder`, `TestWhatAValueIsCalled`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`; `ui/app`: `TestBookmarks` |
| FR-008 | `application`: `TestFromDrinkToDrink`, `TestWhatThePagesOfTheBeanAreCalled`, `TestWhatThePagesOfTheWorldAreCalled`; `ui/app`: `TestBeanOpens`, `TestBrewingOpens`, `TestCaffeineOpens`, `TestDecafOpens`, `TestDrinksOpens`, `TestGrindingOpens`, `TestHistoryOpens`, `TestLaboratoryOpens`, `TestMechanismOpens`, `TestPlantOpens`, `TestScienceOpens`, `TestWorldOpens` |
| FR-009 | `application`: `TestADrawingIsKeptAndFound`, `TestAnExperimentIsFoundAsItWasLeft`, `TestHistoryIsFoundAndMended`, `TestOneWayOfTakingItOut`, `TestOpensOnTheFrontPage`, `TestTheExperimentsStayOverARestart`, `TestTheWaysFromOneToAnother`, `TestWhatStaysWithAnotherPage`, `TestWhereASubjectLeads`; `ui/app`: `TestBookmarks`, `TestWhereTheGrindsLead` |
| FR-010 | `application`: `TestTheNotesOfCaffeine`, `TestWhatAValueIsCalled`; `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `application`: `TestAGrinder`, `TestAPrincipleIsFoundAndKept`, `TestAnExperimentIsFoundAsItWasLeft`, `TestBehindAPageOfHistory`, `TestTheWordsOfTheGrindersAreTheirSources`; `infrastructure/packed`: `TestAShortenedSentence`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked`, `TestTheWordsAreClean`; `cmd/packbrew`: `TestAGoodListPasses`, `TestEachPartFindsItsFault`; `tests/fit`: `TestGrindingFits`, `TestMechanismFits` |
| FR-012 | `application`: `TestAGrinder`, `TestAPrincipleIsFoundAndKept`, `TestEachSubjectsPage`, `TestFromDrinkToDrink`, `TestTheCreditOfADrawing`, `TestTheHeadsOfCaffeine`; `tests/fit`: `TestEveryPageOfHistoryFits` |
| FR-013 | `application`: `TestFromDrinkToDrink`, `TestHistoryIsFoundAndMended`; the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-014 | `application`: `TestADrawingIsKeptAndFound`, `TestDecaffeinationIsFound`, `TestFindingABrewer`, `TestFindingADrink`, `TestFindingAGrinder`, `TestFindingAPlace`, `TestFindingWhatWasMeasured`, `TestThePlantIsFound`, `TestWhatThePagesOfTheBeanAreCalled`; `ui/app`: `TestFinding` |
| FR-015 | `application`: `TestNothingFound`; `ui/app`: `TestFinding` |
| FR-016 | `application`: `TestADrawingIsKeptAndFound`, `TestAListOfDrinks`, `TestFindingAGrinder`, `TestNotesOfABrewer`, `TestWhatStandsRoundThePlant`, `TestWhatThePagesOfTheBeanAreCalled`, `TestWhatThePagesOfTheWorldAreCalled`; `ui/app`: `TestAmongTheDrinks` |
| FR-017 | the `ui/writing` tests, in reMarkablePro-common (`TestInkThatCannotBeSaved`) |
| FR-018 | `cmd/packbrew`: `TestTheFontsHaveEveryLetter`; the `wikipedia` tests, in reMarkablePro-common (`TestADrawingInAnotherLanguageIsLeftOut`) |
| FR-019 | `application`: `TestTheCoffeeOfTheDay`, `TestWhatIsToldOfTheDay`; `ui/app`: `TestTheDay`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-020 | `application`: `TestAStep`, `TestDecaffeinationWithoutWords`, `TestTheSubjectsOfCaffeine`, `TestWhatIsHeldOfABrewer`; the `domain/gallery` tests, in reMarkablePro-common (`TestThoseThatAreHeld`); `infrastructure/packed`: `TestThePhotographsAreLargeEnough`, `TestWhatIsNotHeld`; `infrastructure/sources`: `TestTheWordsAreClean`; `ui/layout`: `TestThePartsOfAPageKeepApart`; `tests/fit`: `TestCaffeineFits`, `TestDrinksFits`, `TestEveryBrewerFits`, `TestEveryDrinkFits`, `TestEveryStepFits` |
| FR-021 | `application`: `TestEveryRefOpensAPage`, `TestFromAStudyToItsList`, `TestTheArrowsReachEverySetting`, `TestTheWaysFromOneToAnother`, `TestTheWaysOnFromHistory`, `TestTheWaysThroughThePlant`, `TestWhereADrawingLeads`, `TestWhereASubjectLeads`; `ui/app`: `TestFromAGroupToARecipe`, `TestTheWaysOfGrinding`; `tests/fit`: `TestCaffeineFits`, `TestDrinksFits`, `TestEveryWayOfHistoryLeads`, `TestTheStudiesFit` |
| FR-022 | `application`: `TestATapOpensACountry`, `TestTheMapOfAYear`, `TestTwoMaps`, `TestWhatTheTilesShow`; `domain/growers`: `TestTheList`, `TestTheSteps`; the `domain/harvests` tests, in reMarkablePro-common (`TestAYear`); `infrastructure/packed`: `TestTheHarvests`; `ui/app`: `TestTheMapMoves`, `TestTheMapOfTheWorld`; `ui/theme`: `TestTheColoursOfTheWorld`; `tests/fit`: `TestTheHarvestsFit` |
| FR-023 | `application`: `TestSteppingTheYear`; the `domain/harvests` tests, in reMarkablePro-common (`TestAYear`); `infrastructure/packed`: `TestTheHarvests`; `ui/app`: `TestTheMapOfTheWorld`; `tests/fit`: `TestTheHarvestsFit` |
| FR-024 | `application`: `TestTheList`; the `domain/harvests` tests, in reMarkablePro-common (`TestAYear`); `ui/app`: `TestTheListOfCountries`; `tests/fit`: `TestTheCountriesFit` |
| FR-025 | `application`: `TestACountry`, `TestTheFigures`, `TestTheMapOfACountry`, `TestTheNumbersStandApart`, `TestTheWaysFromOneToAnother`, `TestTheWordsOfAPlace`; `domain/growers`: `TestTheList`; `ui/app`: `TestACountryWithNoMap`, `TestACountrysPage`; `tests/fit`: `TestAChosenPlaceIsTold`, `TestEveryCountryFits`, `TestNoMarkCoversAnother` |
| FR-026 | `application`: `TestWhatDoesNotFitTogether`; `domain/growers`: `TestFewExports`; the `domain/harvests` tests, in reMarkablePro-common (`TestAYear`); `infrastructure/packed`: `TestTheHarvests`; `ui/app`: `TestTheFiguresOfACountry`; `tests/fit`: `TestEveryCountryFits`, `TestTheExportsAreDashed` |
| FR-027 | `application`: `TestNothingIsAddedUp`; `infrastructure/packed`: `TestNothingIsCountedTwice` |
| FR-030 | `application`: `TestThePlant`, `TestTheWaysThroughThePlant`; `domain/species`: `TestTheSpeciesOfACountry`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheWaysThroughTheSpecies`; `ui/layout`: `TestThePlantIsThatOfTheDrawings`; `tests/fit`: `TestPlantFits` |
| FR-031 | `application`: `TestASpecies`, `TestTheListOfSpecies`, `TestThePlantIsFound`, `TestWhereASpeciesIsOffTheMap`; `ui/app`: `TestTheWaysOnFromAVariety`, `TestTheWaysThroughTheSpecies`; `ui/layout`: `TestThePlantIsThatOfTheDrawings`; `tests/fit`: `TestEverySpeciesFits` |
| FR-032 | `application`: `TestAVariety`, `TestParentsHaveASource`, `TestTheListsOfThePlant`, `TestWhatNoSourceTellsOf`; `ui/app`: `TestTheWaysOnFromAVariety`, `TestTheWaysThroughTheLists`; `tests/fit`: `TestEverySubjectOfThePlantFits`, `TestPlantFits` |
| FR-033 | `application`: `TestTheWeightiestSentences`, `TestWhereSourcesDiffer`; `infrastructure/packed`: `TestBothSidesAreTold`; `tests/fit`: `TestEverySubjectOfThePlantFits` |
| FR-034 | `application`: `TestTheCherryCutThrough`, `TestWhatNoSourceTellsOf`; `ui/app`: `TestTheWaysThroughTheCherry`, `TestTheWaysThroughTheLists`; `ui/layout`: `TestThePlantIsThatOfTheDrawings`; `ui/theme`: `TestThePlantIsInPureHues`; `tests/fit`: `TestEverySubjectOfThePlantFits`, `TestPlantFits` |
| FR-035 | `application`: `TestAStep`, `TestTheSteps`, `TestTheStepsInARow`; `ui/app`: `TestAStepLeadsOn`, `TestEachStepOpens`; `ui/theme`: `TestTheColoursOfTheBean`; `tests/fit`: `TestEveryStepFits`, `TestTheBeanFits` |
| FR-036 | `application`: `TestTheDegrees`; `infrastructure/packed`: `TestTheMeasurements`; `ui/app`: `TestTheRoasts`; `tests/fit`: `TestEveryDegreeFits` |
| FR-037 | `application`: `TestTheRoasts`; `infrastructure/packed`: `TestTheMeasurements`; `ui/app`: `TestTheRoasts`; `ui/theme`: `TestTheColoursOfTheBean`; `tests/fit`: `TestTheBeanFits` |
| FR-038 | `application`: `TestKopiLuwak`, `TestTheCreditOfOnePhotograph`; `domain/measured`: `TestTheHeatOfARoast`; `infrastructure/packed`: `TestBothSidesAreTold`; `ui/paint`: `TestEveryStageKeepsToItsRoom` |
| FR-040 | `application`: `TestTheArrowsOfAGrinder`, `TestTheGrinders`; `domain/groups`: `TestTheGroupOfAThing`; `infrastructure/packed`: `TestEachIsOfOneGroup`; `ui/app`: `TestTheWaysOfGrinding`; `tests/fit`: `TestGrindingFits` |
| FR-041 | `application`: `TestTheMeasuredGrinds`; `infrastructure/packed`: `TestTheMeasurements`; `ui/app`: `TestTheWaysOfGrinding`, `TestWhereTheGrindsLead`; `ui/paint`: `TestTheLineOfAGrindGoesThroughItsPoints`; `ui/theme`: `TestTheColoursOfGrinding`; `tests/fit`: `TestGrindingFits` |
| FR-042 | `application`: `TestGoingOnAmongTheBrewers`, `TestInstantCoffee`, `TestTheGroupsOfBrewers`, `TestTheWaysFromOneToAnother`, `TestWhatIsHeldOfABrewer`; `domain/groups`: `TestTheGroupOfAThing`; `domain/things`: `TestTheThings`; `infrastructure/packed`: `TestEachIsOfOneGroup`, `TestWhatIsBuiltIn`; `ui/app`: `TestFromAGroupToARecipe`, `TestInstantCoffeeOpens`; `tests/fit`: `TestBrewingFits` |
| FR-043 | `application`: `TestSinceWhenABrewerIs`, `TestTheFiguresOfABrewer`, `TestThePageOfEachBrewer`, `TestWhereABrewerLeads`, `TestWhereADrawingLeads`; `ui/app`: `TestFromAGroupToARecipe`; `tests/fit`: `TestEveryBrewerFits` |
| FR-044 | `application`: `TestTheStages`, `TestTheWaysFromOneToAnother`, `TestWhatIsCutOpen`; `infrastructure/packed`: `TestTheDrawings`, `TestWhatIsBuiltIn`; `ui/app`: `TestMechanismOpens`; `ui/paint`: `TestDashesKeepTheirSpaces`; `tests/fit`: `TestMechanismFits`, `TestNoPartLiesOverAnother` |
| FR-045 | `application`: `TestWhatADrawingSaysOfItself`; `domain/mechanisms`: `TestTheKeyOfAStage`; `tests/fit`: `TestMechanismFits` |
| FR-046 | `application`: `TestALineOfTheRecipes`, `TestATimeInParts`, `TestChoosingABrewer`, `TestGoingOnAmongTheBrewers`, `TestTheListOfTheRecipes`; `domain/things`: `TestTheThings`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheListOfTheRecipesIsUsed`; `tests/fit`: `TestTheRecipesFit` |
| FR-047 | `application`: `TestEveryRecipe`, `TestInstantCoffee`, `TestIntoTheLaboratory`, `TestThePageOfARecipe`, `TestWhereARecipeLeads`; `ui/app`: `TestARecipeIsWorkedWith`; `tests/fit`: `TestEveryRecipeFits` |
| FR-048 | `application`: `TestChoosingABrewer`, `TestColdBrew`; `infrastructure/packed`: `TestTheRecipesAndTheCups`; `ui/app`: `TestARecipeIsWorkedWith`; `tests/fit`: `TestEveryBrewerFits`, `TestTheRecipesFit` |
| FR-050 | `application`: `TestAListOfDrinks`, `TestTheHotDrinks`; `domain/groups`: `TestTheGroupOfAThing`; `domain/things`: `TestTheThings`; `infrastructure/packed`: `TestEachIsOfOneGroup`; `ui/app`: `TestAmongTheDrinks`; `tests/fit`: `TestDrinksFits` |
| FR-051 | `application`: `TestTheColdDrinks`; `infrastructure/packed`: `TestEachIsOfOneGroup`; `ui/app`: `TestFromTheColdDrinks`; `tests/fit`: `TestDrinksFits` |
| FR-052 | `application`: `TestADrinkWithProportions`, `TestTheWaysOfADrink`, `TestWhatIsToldOfADrink`; `ui/app`: `TestAmongTheDrinks`; `tests/fit`: `TestEveryDrinkFits` |
| FR-053 | `application`: `TestADrinkWithProportions`, `TestTheWaysFromOneToAnother`; `infrastructure/packed`: `TestTheRecipesAndTheCups`; `tests/fit`: `TestEveryDrinkFits` |
| FR-055 | `application`: `TestTheMolecule`, `TestTheSubjectsOfCaffeine`; `infrastructure/packed`: `TestTheMolecule`; `ui/app`: `TestFromTheMolecule`; `tests/fit`: `TestCaffeineFits` |
| FR-056 | `application`: `TestTheStudies`; `infrastructure/packed`: `TestAValueIsNeverAlone`, `TestWhatIsBuiltIn`; `ui/app`: `TestFromTheMolecule`, `TestFromTheStudiesToAValue`; `tests/fit`: `TestTheStudiesFit` |
| FR-057 | `application`: `TestAStudyOfMany`, `TestOneStudyAndOneBasis`, `TestTheDecaffeinatedCapsules`, `TestTheFillsOfTheBars`, `TestTheSizesOfACup`, `TestWhatAChartSays`, `TestWhatTheyShare`; `domain/caffeine`: `TestTheBasesOfAStudy`; `infrastructure/packed`: `TestAValueIsNeverAlone`; `ui/app`: `TestAmongManyBars`, `TestFromTheStudiesToAValue`; `tests/fit`: `TestEveryStudyFits` |
| FR-058 | `application`: `TestEveryValue`, `TestFromValueToValue`, `TestSomeValues`; `infrastructure/packed`: `TestAValueIsNeverAlone`; `ui/app`: `TestFromTheStudiesToAValue`; `tests/fit`: `TestEveryValueFits` |
| FR-059 | `application`: `TestEveryValue`, `TestTheStudies`, `TestTheWayToTheAmount`, `TestWhatAChartSays`; `domain/caffeine`: `TestAnAmountIsNoConcentration`; `tests/fit`: `TestEveryStudyFits` |
| FR-060 | `application`: `TestAValueIntoTheLaboratory`, `TestAnEspressoPartByPart`, `TestEveryRun`, `TestIntoTheLaboratory`, `TestTheArrowsReachEverySetting`, `TestTheSameAgain`; `ui/app`: `TestAmongManyBars`, `TestTurningTheDials`; `tests/fit`: `TestEveryEspressoFits` |
| FR-061 | `application`: `TestWhatIsMissing`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestFromWhatIsMissing`; `tests/fit`: `TestCaffeineFits` |
| FR-062 | `application`: `TestOneWayOfTakingItOut`, `TestTakingItOut`; `ui/app`: `TestTheWaysThroughDecaf`, `TestWhatIsMissingIsReached`; `ui/layout`: `TestDecafIsThatOfTheDrawing`; `ui/theme`: `TestDecafIsInPureHues`; `tests/fit`: `TestDecafFits` |
| FR-063 | `application`: `TestBackToThePageOfTheList`, `TestTheArrowsAmongThePrinciples`, `TestThePrinciplesListed`; `domain/groups`: `TestTheGroupOfAThing`; `infrastructure/packed`: `TestEachIsOfOneGroup`; `ui/app`: `TestAPrincipleFromTheList` |
| FR-064 | `application`: `TestEveryPrinciple`, `TestTheFormulas`, `TestThePrincipleOfExtraction`; `ui/app`: `TestWhereAPrincipleLeads` |
| FR-065 | `application`: `TestABeliefAndItsTest`, `TestABeliefOfWordsAlone`, `TestTheRestOfABelief`, `TestWhereABeliefLeads`; `ui/app`: `TestABeliefAndWhereItLeads` |
| FR-066 | `application`: `TestALegend`, `TestFromMomentToMoment`, `TestTheLinesOfTime`, `TestTheListStaysAtAMoment`, `TestTheMomentsOfALine`, `TestWhatIsListed`; `domain/moments`: `TestTheMoments`; `infrastructure/packed`: `TestThePast`; `ui/app`: `TestTheListStaysWhereItWasTurnedTo`, `TestTheMomentsAreChosen`; `ui/layout`: `TestTheCellsOfAList`, `TestTheLinesOfTimeStandOverTheirList`; `ui/paint`: `TestTheMarksThatHaveNoRoomAreOne`; `ui/theme`: `TestTheMarksOfALineOfTime`; `tests/fit`: `TestTheHistoryFits`, `TestTheListsOfHistoryFit` |
| FR-067 | `application`: `TestALegend`, `TestAMoment`, `TestTheMomentsBesideOne`, `TestTheWaysOnFromHistory`; `domain/moments`: `TestTheMoments`; `infrastructure/packed`: `TestThePast`; `ui/app`: `TestThePagesOfHistory`; `ui/layout`: `TestThePartsOfAPageKeepApart`; `tests/fit`: `TestEveryPageOfHistoryFits` |
| FR-068 | `application`: `TestWhatIsToldPlainly`; `infrastructure/packed`: `TestThePast`; `tests/fit`: `TestEveryPageOfHistoryFits`, `TestTheListsThatLeaveNothingOut` |
| FR-069 | `application`: `TestADisputedCredit`, `TestSourcesTogether`, `TestTheFourOfEspresso`, `TestThePeople`, `TestTheWordsOfSomebody`; `infrastructure/packed`: `TestThePast`, `TestWhatIsBuiltIn`; `ui/app`: `TestThePagesOfHistory`; `ui/layout`: `TestTheCellsOfAList`, `TestThePartsOfAPageKeepApart`; `tests/fit`: `TestEveryPageOfHistoryFits`, `TestTheListsOfHistoryFit`, `TestTheListsThatLeaveNothingOut` |
| FR-070 | `application`: `TestTheCustoms`, `TestTheWaysFromOneToAnother`; `domain/customs`: `TestTheCustomsOfACountry`; `infrastructure/packed`: `TestThePast`, `TestWhatIsBuiltIn`; `ui/app`: `TestThePagesOfHistory`; `ui/layout`: `TestTheCellsOfAList`, `TestThePartsOfAPageKeepApart`; `tests/fit`: `TestEveryPageOfHistoryFits`, `TestTheListsOfHistoryFit` |
| FR-071 | `application`: `TestAnExperimentWithNoSentence`, `TestEveryExperiment`, `TestReset`, `TestTheWayToTheAmount`; `domain/laboratory`: `TestTheFirstSettings`; `ui/app`: `TestTheRatioIsSetByTaps` |
| FR-072 | `application`: `TestAHeldRatioAtALimit`, `TestAKeptExperiment`, `TestAKnobStopsAtItsLimit`; `domain/laboratory`: `TestTheLimits`; `tests/fit`: `TestLaboratoryFits` |
| FR-073 | `application`: `TestAHeldRatioAtALimit`, `TestTheRatioOnItsPage`; `domain/laboratory`: `TestARatioThatIsHeld`, `TestTheFormulas`; `ui/app`: `TestTheRatioIsSetByTaps` |
| FR-074 | `application`: `TestTheExtractionOnItsPage`; `domain/laboratory`: `TestTheFormulas` |
| FR-075 | `application`: `TestMoreThanThereIsOnItsPage`; `domain/laboratory`: `TestMoreThanThereIs` |
| FR-076 | `application`: `TestAValueOfAStudyInACup`, `TestTwoCups`; `domain/caffeine`: `TestInAHundredMillilitres`; `domain/laboratory`: `TestTheFirstSettings`, `TestTheFormulas`; `ui/app`: `TestACupLeadsToTheStudies`; `tests/fit`: `TestCupsFit` |
| FR-077 | `application`: `TestTheDilutionOnItsPage`; `domain/laboratory`: `TestTheFormulas`; `tests/fit`: `TestCupsFit` |
| FR-078 | `application`: `TestNotBelowTheFirstVolume`; `domain/laboratory`: `TestItIsNotMadeSmaller` |
| FR-079 | `application`: `TestAboutTheseFigures`, `TestTheExperimentsAreNoAdvice` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `application`: `TestNoPaperIsANumber`; `cmd/packbrew` against the sources themselves |
| NFR-ACCURATE-002 | `domain/laboratory`: every test |
| NFR-DIGITS-001 | `application`: `TestABeliefAndItsTest`, `TestAnEspressoPartByPart`, `TestEveryPrinciple`, `TestOneStudyAndOneBasis`, `TestTheDigitsOfAResult` |
| NFR-GEOMETRY-001 | `tests/fit`: `TestAPartInAnotherIsFound`, `TestNoPartLiesOverAnother` |
| NFR-COLOUR-001 | `ui/theme`: `TestDecafIsInPureHues`, `TestOnlyPureHuesAndGreys`, `TestTheColoursOfCaffeineAndTheDrinks`, `TestTheColoursOfGrinding`, `TestTheColoursOfTheBean`, `TestTheColoursOfTheLaboratory`, `TestTheColoursOfTheWorld`, `TestTheMarksOfALineOfTime`, `TestThePlantIsInPureHues` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common (`TestTextOnAHueIsTheOneThatReadsBest`) |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `ui/paint`: `TestWhatTheStagesAreDrawnWith`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| NFR-LEGIBLE-001 | the golden images |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | `application`: `TestEveryRecipe`, `TestTheExperimentsStayOverARestart`; the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage`; the `wikipedia` tests, in reMarkablePro-common |
| NFR-LOG-001 | the `runtime` tests, in reMarkablePro-common |
