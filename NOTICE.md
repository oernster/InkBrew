# What each licence covers

InkBrew's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkBrew.

The files are in `internal/infrastructure/packed/data`.

## Words

`regions.json`, `species.json`, `subjects.json`, `things.json`, `figures.json`, `mechanisms.json`, `moments.json`,
`people.json` and `customs.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. One sentence, on the origin of the latte, is
  shortened; the app marks what is left out. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **Open papers:** sentences and figures under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), paper by paper.
  [SOURCES.md](SOURCES.md) names each with its address.
- **W. H. Ukers, "All About Coffee" (1922), F. M. Farmer, "The Boston Cooking-School Cook Book" (1906):** out of copyright in
  the United States.
- **The Cook Book of the United States Navy (1944), PubChem and the Hazardous Substances Data Bank of the National Library of
  Medicine:** works of the government of the United States, not copyrighted there.
- **Patents of the United States:** numbers, titles, dates and names only.
- **Wikidata:** the dates of three lives, [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

The app names the source beside what it gave.

## Harvests, areas, yields and exports

`countries.json` and `world.json` are taken from FAO. FAOSTAT: Production, Crops and livestock products; Trade, Crops and
livestock products. Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of green coffee alone are kept, each with its flag. No figure is changed. FAO does not endorse
  InkBrew, its views or its use of the figures.

## Species

`species.json` takes its names, their authors and where each species grows from the World Checklist of Vascular Plants, version
16, of the Royal Botanic Gardens, Kew, under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/). The areas are
written in full here.

## Protected names

`protected.json` holds names, numbers and dates from the register of the European Union
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)) and that of the United Kingdom
([Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/)).

## Recipes

`recipes.json` holds the words and the amounts of open papers, of the cookery books above and of Wikibooks (CC BY-SA 4.0). Each
names its source. Where its printed words are unclear, the steps are told in plain words written for InkBrew and the app says so.

## Caffeine

`studies.json`, `values.json` and `espresso.json` hold what 16 open papers print, under CC BY 4.0, with the table of the US Department of
Agriculture (SR Legacy, CC0 1.0) and the Australian Food Composition Database, Release 3, of Food Standards Australia New
Zealand (CC BY 4.0). No value is changed. The measured roasts and grinds come from open papers too, under CC BY 4.0. [SOURCES.md](SOURCES.md)
names that of the roasts; that of the grinds is Lee and Chang, npj Science of Food, 2026,
<https://pmc.ncbi.nlm.nih.gov/articles/PMC13812066/>.

The grain sizes of `grinds.json` come from the data published with their paper under the MIT licence:

> FilterCoffee, <https://github.com/Byoung-Yong/FilterCoffee>, commit 1062daa.
>
> MIT License. Copyright (c) 2026
>
> Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation
> files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy,
> modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the
> Software is furnished to do so, subject to the following conditions:
>
> The above copyright notice and this permission notice shall be included in all copies or substantial portions of the
> Software.
>
> THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE
> WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
> COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
> ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

The atoms of the molecule in `molecules.json` stand where PubChem has them.

## Drawings of mechanisms

The files of `geometry` are drawn for InkBrew. They explain; they are not to scale and are not of
any one maker's machine.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made smaller; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

InkBrew is not connected with any of these bodies, nor with any maker of coffee or machines; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
