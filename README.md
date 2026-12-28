# InkBrew

For your delectation: a complete discussion of coffee; from bean to pot for your eInk reMarkable Paper Pro device

![The front page in landscape: the coffee of the day beside the eleven subjects](cmd/screenshot/testdata/inkbrew-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkbrew-front-portrait.png).
Grey boxes stand where the app shows photographs.*

It goes from a country that grows coffee to the plant, to what is done to the bean, to the grinder, to the
pot and to the drink, hot or cold. Everything but the full articles is built in, so that part needs no network.

> **Commercial licences available.** InkBrew is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
drinks coffee and wonders about it. A jar of instant coffee is as welcome as a lever machine.

## Who it is not for

- An unmodified tablet.
- Anyone who wants advice on health, on how much caffeine to take or on when to take it: the app gives none.
- Anyone who wants to choose what to buy, where to buy it or what to invest in.
- Anyone who wants to open or repair a machine that holds pressure: its drawings explain and are no guide to that.
- Anyone who wants chicory, barley or another substitute for coffee.

## What it does

- **World:** the harvest of each country from 1961 to 2024 on a map and in a list, with 156 places where it grows or grew.
- **Plant:** the 134 species of *Coffea* that Kew accepts, 28 varieties, the parts of the plant, how it is grown and what
  harms it.
- **Bean:** the steps from the cherry to the roast; one coffee at eleven degrees of roast; four roasts as they were measured.
- **Grinding:** 7 grinders and three measured grinds.
- **Brewing:** 37 brewers in six groups with their tools, 23 mechanisms cut open in 45 stages and 59 recipes. No recipe for cold brew
  steeps it above 5 °C.
- **Hot coffee and Cold coffee:** 45 and 18 drinks. Where a source gives proportions a cup is drawn by them.
- **Caffeine:** 270 measurements of 18 studies and food tables, each with its unit, what it is counted against and its
  conditions. No chart joins two studies. What has no sound measurement is named.
- **Science:** 69 principles in eight groups; four beliefs beside what was tested.
- **History:** 185 dated moments, 5 legends that are called legends, 35 people and 17 customs. Slavery, forced labour and
  the taking of land are told as sorts of their own.
- **Laboratory:** ratio, extraction, amount of caffeine and dilution. It works out what is in a cup and says nothing of
  how much to drink.
- **Coffee of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic. What no source gives is
written "not known"; a condition that a study does not give is "not given". A study's figures are those of its own coffee, not
of yours. InkBrew does not hold every brewer, drink or variety.

It asks for no account and uses no AI. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; open papers; W. H. Ukers, "All About Coffee" (1922) |
| Harvests, areas, yields and exports | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Species | the [World Checklist of Vascular Plants](https://powo.science.kew.org/) of the Royal Botanic Gardens, Kew |
| Caffeine | open papers and the food tables of the United States and of Australia |
| Recipes | open papers, Wikibooks, the Boston Cooking-School Cook Book (1906), the Cook Book of the United States Navy (1944), Ukers |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Prepare the tablet with
   [SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md):
   developer mode, SSH, then xovi and AppLoad.
3. Clone this repository and run its build and deploy scripts. The shared module
   is fetched beside it automatically the first time.

With Go 1.26 installed and the tablet prepared:

```powershell
git clone https://github.com/oernster/InkBrew.git
```

```powershell
Set-Location InkBrew
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/InkBrew.git
cd InkBrew
./build.sh
./deploy.sh <tablet address>
```

Then start InkBrew from AppLoad. After a reMarkable software update, AppLoad
does not come back until xovi is set up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Supporting the project

InkBrew is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkBrew" width="120"></a>

## Licence

© Oliver Ernster. InkBrew's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
