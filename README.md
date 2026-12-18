<div align="center">
<img
    alt="Кошка"
    align="center"
    src="https://raw.githubusercontent.com/astrogewgaw/logos/main/koshka/koshka.png"
/>
<br/>
<h3>Meow-ster of cat-alogs 🐱 !</h3>

![License][license]
![GitHub Stars][stars]
[![Gitmoji][gitmoji-badge]][gitmoji]

</div>
<br/>
<div align="justify">

**Кошка** (pronounced *koshka*; means **cat** in Russian) is a terminal user interface
(TUI) for searching through catalogs of radio transients: pulsars, RRATs, FRBs, magnetars,
and long-period transients. I am making this for fun, so expect to find cat puns everywhere.
Every cat-alog ships inside the binary, so **Кошка** works offline, from anywhere, and you
can always fetch fresher copies from upstream. If (and only if) there is sufficient interest,
I will release this project properly, so that people can install it via their respective
package managers. So, if you use this and find it fun, let me know by starring the repository
:star:, spreading the word :speech_balloon:, and/or contacting me directly (details on my
home page).

### Cat-alogs

| Tab           | What                         | Source                                         |
| ------------- | ---------------------------- | ---------------------------------------------- |
| Whole Litter  | Every cat-alog at once       | All of the below                               |
| Pulsars       | Radio pulsars                | [**ATNF Pulsar Catalogue**][atnf]              |
| RRATs         | Rotating radio transients    | [**RRATalog**][rratalog]                       |
| FRBs          | Fast radio bursts            | [**Transient Name Server**][tns_frbs]          |
| Magnetars     | Magnetars                    | [**McGill Online Magnetar Catalog**][mcgill]   |
| LPTs          | Long-period radio transients | [**LPT catalogue**][lpt]                       |

For LPTs, every table of the catalogue (main, polarisation and position) and every object's
own page are combined, exactly as the catalogue writes them. Each object gets one row, showing
the most precise value reported for each parameter. Every reported value is kept too, with its
reference, confidence and frequency band, from orbits and masses to flux densities. Objects the
catalogue gives no position for have none. Save a search with <kbd>Ctrl</kbd>+<kbd>S</kbd> or
use `koshka sniff --json` to see everything.

### Usage

You will need the latest version of Go; you can check out how to install it
[**here**][go_install]. Then:

```bash
go install github.com/astrogewgaw/koshka@latest
koshka
```

or, from a clone of this repository, just `go run .`.

Use <kbd>Tab</kbd> and <kbd>Shift</kbd>+<kbd>Tab</kbd> to switch between cat-alogs, the arrow
keys to move around (<kbd>Shift</kbd>+<kbd>←</kbd>/<kbd>→</kbd> to scroll wide tables), and
<kbd>Ctrl</kbd>+<kbd>F</kbd> to search. A search runs across every cat-alog at once, and each
tab shows how many matches it has. Press <kbd>Enter</kbd> to browse the results, and
<kbd>Esc</kbd> to clear them. <kbd>Ctrl</kbd>+<kbd>S</kbd> saves the full records for every
match to `koshka.json`, <kbd>Ctrl</kbd>+<kbd>T</kbd> changes the cat's coat, and <kbd>?</kbd>
shows every key.

**Кошка** also has a few commands:

```bash
koshka sniff 1935             # Search every cat-alog, without the TUI.
koshka sniff J1810 --json     # ...and get full records, as JSON.
koshka hunt                   # Fetch fresh cat-alogs from upstream.
koshka hunt pulsars rrats     # ...or just some of them.
koshka nap                    # Forget the hunted cat-alogs; use the ones Кошка came with.
koshka coats                  # List the coats (themes) the cat can wear.
koshka --help                 # Everything else.
```

Fresh cat-alogs are kept in your cache directory (`~/.cache/koshka` on Linux). The TNS asks
everyone who downloads its list of FRBs to say who they are, so `koshka hunt` only fetches
FRBs when you give your full name with `--tns-name` (or `KOSHKA_TNS_NAME`). If you have a TNS
account or bot, add its ID with `--tns-id` (and `--tns-type bot` for a bot). Without a name,
`koshka hunt` leaves the FRBs as they are.

### Theming

**Кошка** comes in many coats (themes). Its own are `koshka` (the default), `tabby`, `tuxedo`,
`siamese` and `russian-blue`. It also wears coats in the colours of some well-known palettes:
`gruvbox`, `nord`, `catppuccin`, `dracula`, `tokyo-night`, `solarized`, `rose-pine` and
`kanagawa`. Each coat has a dark pelt and a light pelt (Mocha and Latte for `catppuccin`, for
example), and the cat picks the one that suits your terminal's background. Press <kbd>Ctrl</kbd>+<kbd>T</kbd> to try on the next coat.
Use `--coat tabby` (or `KOSHKA_COAT=tabby`) to wear a coat for one run, or set one for good,
and sew your own, in `~/.config/koshka/koshka.toml`:

```toml
coat  = "midnight"   # Which coat to wear.
light = "auto"       # Which pelt to show: auto, dark or light.

[coats.midnight]     # A coat of your own. Leave out a pelt to use the other one for both.
dark  = { ink = "#000000", accent = "#7AA2F7", text = "#C0CAF5", muted = "#3B4261" }
light = { ink = "#FFFFFF", accent = "#2E7DE9", text = "#3760BF", muted = "#A8AECB" }
```

`text` is for everything you read; `accent` paints the title, the active tab and the selected
row; `muted` is for inactive tabs and quiet borders; and `ink` is the text on the status bar,
which is painted in `text`. Colours are `#RRGGBB`, `#RGB` or ANSI numbers (0 to 255). A coat
with the name of a built-in one replaces it. `koshka coats` shows them all. The help that
`--help` prints follows `KOSHKA_COAT` and the config file, but not `--coat`.

<img
    align="center"
    src="https://raw.githubusercontent.com/astrogewgaw/koshka/gifs/coats.gif"
    alt="Кошка trying on every coat"
/>

### Development

```bash
just run          # Run the application.
just test         # Run all the tests.
just hairball     # Cough up a fresh data/koshka.db, the litter box baked into the binary.
just gif          # Record koshka.gif and coats.gif from their tapes, with VHS, to look at.
```

`just hairball` needs `KOSHKA_TNS_NAME` to restock the FRBs, and `just gif` needs
[**VHS**][vhs]. You never need to commit the GIFs: on every push to `main` that touches the
app, the data or a tape, CI records them afresh and puts them on the `gifs` branch, where the
README finds them.

### Preview

<img
    align="center"
    src="https://raw.githubusercontent.com/astrogewgaw/koshka/gifs/koshka.gif"
    alt="Кошка Preview GIF"
/>

### Acknowledgements

This project could not have been built without the [**psrqpy**][psrqpy] package, written in
Python and developed by [**Matt Pitkin**][mattpitkin], or the entire ecosystem of libraries
created by the [**Charm Project**][charm], such as the [**Bubbletea**][bubbletea] library,
[**Bubbles**][bubbles], [**Lipgloss**][lipgloss] and [**Fang**][fang]. The cat-alogs come from
the [**ATNF Pulsar Catalogue**][atnf] (Manchester et al. 2005), the [**RRATalog**][rratalog],
the [**Transient Name Server**][tns], the [**McGill Online Magnetar Catalog**][mcgill]
(Olausen & Kaspi 2014), and the [**LPT catalogue**][lpt]; please cite them, and the papers
they draw on, if you use their data. I am also thankful for the amazing
[**bubble-table**][bubble-table] library, developed by [**Brandon Fulljames**][Evertras],
that gave me a super easy way to display the data in beautifully formatted, paginated
tables, right there in the terminal.

[charm]: https://charm.sh
[gitmoji]: https://gitmoji.dev
[Evertras]: https://github.com/Evertras
[go_install]: https://go.dev/doc/install
[mattpitkin]: https://github.com/mattpitkin
[psrqpy]: https://github.com/mattpitkin/psrqpy
[bubbles]: https://github.com/charmbracelet/bubbles
[lipgloss]: https://github.com/charmbracelet/lipgloss
[atnf]: https://www.atnf.csiro.au/research/pulsar/psrcat
[rratalog]: https://rratalog.github.io/rratalog
[tns]: https://www.wis-tns.org
[tns_frbs]: https://www.wis-tns.org/comment/67093#comment-67093
[lpt]: https://lpt.mwa-image-plane.cloud.edu.au/published/tables/1
[vhs]: https://github.com/charmbracelet/vhs
[mcgill]: https://www.physics.mcgill.ca/~pulsar/magnetar/main.html
[fang]: https://github.com/charmbracelet/fang
[bubbletea]: https://github.com/charmbracelet/bubbletea
[bubble-table]: https://github.com/Evertras/bubble-table
[stars]: https://img.shields.io/github/stars/astrogewgaw/koshka?style=for-the-badge
[license]: https://img.shields.io/github/license/astrogewgaw/koshka?style=for-the-badge
[gitmoji-badge]: https://img.shields.io/badge/gitmoji-%20😜%20😍-FFDD67.svg?style=for-the-badge
