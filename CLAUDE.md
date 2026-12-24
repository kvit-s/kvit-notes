# kvit-notes

This repository is Kvit Notes, the Markdown block editor app. It is built on
the unison toolkit (`github.com/richardwilkes/unison`) and on kvit-ui, the
Kvit component library (`~/kvit-ui`).

## What is where

| Package | What it holds |
|---|---|
| `editor` | The block editor as a unison widget, public so that other programs can embed it. `model.go` (blocks, Markdown in and out), `spans.go` (where each block's Markdown is in the text it was read from, for a program that writes a file back unchanged where its blocks are), `itemparagraph.go` (the further paragraphs of a list item, and what an edit settles about blocks that depend on those above), `quoted.go` (a quote read as several blocks, where a program sets `SetQuotedBlocks`), `inline.go` (which markers of a block's inline spans show), `doc.go` (every operation) and `undo.go` (undo and redo: one copy of the note, and for each step the blocks it changed) know nothing of the toolkit. `editor.go` (the panel, row geometry), `rows.go` (the rows' tops and heights, worked out again only where a change can have moved them), `layout.go` (one block's text through kvit-ui's `text` package), `draw.go`, `keys.go` (with the Edit commands a menu bar sends it), `pointer.go`, `slashmenu.go` (the / menu), `blockmenu.go`, `codescroll.go` (a code block's long lines scrolled sideways) with `codewrap.go` (its Wrap control, and wrapping a block from a program that embeds the editor), `access.go` (what screen readers are told) and `probe.go` (positions for tests and tools). The block kinds drawn as something other than text each have a file: `image.go` (pictures and media) with `moving.go` (a GIF of several frames, decoded and played frame by frame) and `movingplay.go` (such a GIF drawn still with a "GIF" mark and played while the pointer is on it, or when an embedding program asks), `embed.go` (web page cards), `callout.go` (callouts and toggles), `table.go` (with `tablefit.go`, column widths as a browser sizes them, and `tablescroll.go`, a table scrolled sideways, both only where an embedding asks, and `tabletext.go`, where each cell's characters are in the table's Markdown and selecting them with the pointer in a read-only document), `toc.go` (table of contents), `board.go` (task boards) with `cardedit.go` (a card's line and description, edited in place), `boardscroll.go` (a board wider than the note, scrolled sideways) and `boardprint.go` (a board on paper: its columns in rows, and where a page may end in it), `queryblock.go` (collection queries), `dropcap.go`. A Mermaid block is `diagram.go` (its drawing, controls, zoom, preview and source), `diagramdraw.go` (painting a scene), `diagramedit.go` (the gestures on the drawing), `diagramaccess.go` (what a screen reader is told of it) and `mathdiagram.go` (its `$$…$$` labels). Math is `mathblock.go` (display equations), `mathinline.go` (inline formulas, typeset in prose, cells and cards), `mathassist.go` (the `$` pair, the backslash that opens the command menu, Tab through a template's slots) and `mathmenu.go` (the command menu). `print.go` cuts the note into pages for PDF (between lines of text and of a table's cells, a heading kept with what follows it, a table's header row drawn again on each page the table goes on to, and between a task board's rows of columns, or its cards with the columns' names drawn again). `commands.go` is what a toolbar asks of the editor, `formatbar.go` the bar over a selection, `wikicomplete.go` the `[[` list, `links.go` following and editing links, `marks.go` the find bar's matches, `stats.go` the counts, kept for each block so that a key counts only its own. For a program without a vault, `pictures.go` finds the pictures a document names and writes a pasted one, and `picturewrite.go` writes it while the window goes on |
| `inline` | The inline spans of a line of Markdown (bold, code, links, wiki links, math and the rest), in time that grows with the length of the text. The editor and the export both read them here, so that they agree |
| `vault` | A vault on disk: the scan (`scan.go`), front matter (`frontmatter.go`), `.kvit/collection.json` (`collection.go`), the lock (`lock*.go`), saving with backups and the one-time `.md.bak`, notes and folders created, renamed, moved, captured and trashed (`vault.go`), the recovery journal, backups and trash (`safety.go`), other programs' changes (`watch.go`, which reads the vault every few seconds when the system refuses to watch it), templates (`templates.go`), the picture folders in `.kvit/settings.json` (`vaultsettings.go`), and where a vault and the settings are found (`places*.go`) |
| `highlight`, `links`, `search`, `export`, `kanban`, `query`, `ignore` | Code colouring by language, with `highlight/block.go` colouring only the lines a change can have altered; wiki-link scanning, resolution, backlinks and the redirects that keep links working after a rename; finding in a note, replacing, and the search index across notes; export to Markdown, HTML and text, import, and HTML to Markdown; the task board's Markdown; the collection query's spec and evaluation; the `.gitignore` rules a vault's scan follows |
| `mermaid`, `diagram`, `textdiagram` | Diagrams: `mermaid` reads a fence into a syntax tree (flowchart, sequence, class, state and ER, each by mermaid@11.16.0's grammar), reports as an error what mermaid.js 11.16.0 refuses (`mermaidjs.go`, held to the verdicts in `mermaid/testdata`), and makes the source edits behind the gestures on a drawing; `diagram` lays a tree out into a `Scene` of shapes, paths and text in logical pixels, off the interface thread, with a cache and limits; `textdiagram` is character-cell diagrams: the classifier and straightening a fence goes through when a note is opened or text pasted (`Ingest`), a grid of characters (`Canvas`), and a scene as box-drawing text (Copy as text, `fromscene.go`) |
| `mathtex` | LaTeX math: MicroTeX lays a formula out and this package draws it on a unison canvas with the same fonts (`draw.go`). MicroTeX is loaded as a shared library at run time without cgo, through purego on Linux and macOS and the system's loader on Windows (`dl_*.go`), found beside the program, in a package's layout or in `build/` (`locate.go`); `native/` is the library's C interface |
| `mathcmd` | The math command menu's list and ranking |
| `third_party/microtex` | MicroTeX (cLaTeXMath) at a pinned commit, with Kvit's fonts and fixes; its `res/` is what goes beside the program as `math-res` |
| `app` | The vault window. `window.go` ties the panes to a vault and the editor and arranges them; the sidebar's scopes (`sidebar.go`), the note list (`notelist.go`), the tag strip, the toolbar (`toolbar.go`), the File and View menus, and on the macOS form the menu bar with them and Edit (`menus.go`), the note and folder menus and dialogs (`actions.go`), keeping work safe (`safety.go`), moving between notes (`navigate.go`), the outline (`outline.go`) and backlinks (`backlinks.go`) panes, the find bar (`find.go`, which searches only the blocks that changed while the note is typed in), search across notes (`searchview.go`), links (`links.go`) and renames that keep them working (`rename.go`), templates, settings, statistics, quick capture, export and import (`templates.go`, `settings.go`, `stats.go`, `capture.go`, `exchange.go`), pictures (`images.go`), embed previews (`embed.go`), query blocks' notes (`queries.go`), acting on several notes (`bulk.go`), PDF export (`pdf.go`), HTML on the clipboard (`clipboard.go`), the ranking of notes by name (`fuzzy.go`), the tray icon's menu and closing to the tray (`tray.go`), note files dropped on a window (`drop.go`), where a diagram's picture is saved and what the status bar says after a diagram gesture (`diagram.go`), the math command menu's list shared by every window (`mathcommands.go`) and the keyboard shortcuts list (`shortcuts.go`); `prefs.go` reads and writes the app's settings, and `perui.go` keeps a value for each interface without keeping the interface |
| `cmd/kvit-notes` | The program: a vault window, or one note file on its own (`window.go`), one running copy (`instance.go`) and what a later copy or macOS's Finder and Dock ask it to open (`openPath` in `main.go`), the tray icon with the app's icon from `icons/` and `--tray-check`, which shows it on a real desktop (`tray.go`), the version it reports (`version.go`), a console for its output when started from one on Windows (`console_*.go`), and the Windows icon, version and manifest in `rsrc_windows_amd64.syso`; with the scripted scenarios (`scenarios.go`, the math storyboards in `scenarios_math.go`), the real-window check (`check.go`), the benchmark (`bench.go`) and `--math-selftest`, which renders formulas with the packaged math library |
| `internal/realign` | Fits what is kept for each block of a note (row heights, counts, the find bar's matches) to the note after blocks were put in or taken out |
| `internal/screenrules` | For the tests only: gathers what kvit-ui's screen check (`uitest.Labels`) finds over many screens in both forms, so a problem several screens show is listed once, with the known problems of the toolbar and the block menu, which both windows show |
| `packaging` | The downloads: `build-all.sh` makes the Windows installer and zip, the macOS app, the Linux tar.gz, AppImage and AUR package, and the Flatpak sources into `dist/`; `packaging/README.md` says what each holds and how each is tried |
| `.github/workflows/release.yml` | The release workflow: builds and tries every download on GitHub's Linux, Windows and Mac machines, run by hand with a version or by a pushed `v*` tag, for which it makes a draft release; `packaging/README.md` says what each job does |
| `tools/win-check.ps1` | Reads what Windows' UI Automation reports about the check window, and saves a picture of it |
| `tools/tray-check.ps1` | Opens the tray icon's menu, chooses a line and clicks the icon by posting to the app's own windows while `kvit-notes --tray-check` runs, and says where the shell has the icon |
| `tools/build-mathlib.sh` | Builds the math library for one platform with zig's C++ compiler, rebuilding it only when its sources change |
| `tools/fetch-zig.sh` | Downloads zig 0.16.0 for this machine into a folder, checks its SHA-256 and prints the folder to put on the PATH (used by the release workflow) |
| `tools/roundtrip` | Reads Markdown files through the editor's parser and serializer and reports which come back changed, without writing them |

The editor started as a port of the Shirei prototype in `~/kvit-shirei`
(`model.go`, `inline.go`, `doc.go` nearly unchanged; the drawing and input
rewritten for unison).

## How the editor works

- **The note is a list of blocks, each holding its Markdown source.** The caret and the selection are positions in that source (`Pos`: a block id
  and a rune offset). What is drawn is the source with the markers of every
  span removed, except the spans the caret or selection touches
  (`project` in `inline.go`); a projection maps drawn offsets to source
  offsets and back.
- **One panel draws every row.** Rows are not panels: `measure` lays every
  block out once (cached by `layoutKey`), stacks the rows, and `draw` draws
  the ones in the dirty rectangle. A later `measure` compares the blocks with
  those it measured last and works out only the heights that can have changed
  (`rows.go`). So anything new that a row's height depends on, besides its
  block, the caret, the selection and the find bar's matches, goes into
  `rowBasis` when every row depends on it, or makes `keepsHeight` false for
  the blocks that do, or, when it is set for one block at a time as Wrap is,
  has that block measured again with `rows.remeasure`; add a step for it to
  `rows_test.go`, which compares the rows with a measure of the whole note. Put the editor in a `kvitui.Region` to scroll it; it takes the width it is given and is as tall as the note plus a third of the window.
- **Line spacing.** Lines are the line height times the font's own line
  height (its ascent and descent rounded up to a pixel) apart, with the baseline at the font's ascent (`text.Options.Pitch`), and each block's text
  height is rounded down to a whole pixel. The scenarios run at 15 px and 1.0.
- **Screen readers see each block as an editable text** (a virtual child of the editor's node), and the keyboard focus is reported on the block with the caret (`FocusChild`). Text, lines and caret are in drawn offsets, so they
  match what is on the screen.
- **Menus.** The / menu, the `[[` list and the math command menu are the editor's own panels in the Kvit window's popup layer, because the keyboard
  stays in the editor while they filter. The block menu is kvit-ui's menu, with "Turn into" and "Copy as" as submenus.
- **Blocks that draw.** A Mermaid block and a display equation are drawn
  away from the caret and show their source with the caret in them, as a table and a task board do; the note stores only the fence and its text.

## Vault formats

- **The lock** is `flock` on `.kvit/vault.lock` on Linux and macOS (not
  `fcntl`) and `LockFileEx` on one byte at offset 0x40000000 on Windows.
  Never change either.
- **Front matter** is edited a key at a time and every other line kept; a key
  Kvit knows is written in its established form (`tags: [a, b]`, `pinned: true`, and `false` or no tags removes the key).
- **`collection.json`** is rewritten whole, so every field it has is kept in `Collection`, used or not.
- **Never reuse** `.kvit/index.json`, `.kvit/embedcache/` or `.kvit/cache/index.json`: the first two are deleted on every open and the third is trusted by size and time.
- **Tests and trial runs never touch a real vault.** `./build.sh --win` opens
  an empty notes folder beside the Windows build (`try-vault`); `kvit-notes`
  with no argument opens the vault last had open.
- **The settings are the app's own file** (`ui.json` in the user's
  configuration folder, under `kvit-notes`), made on the first start as a
  copy of the `settings.json` of Kvit Notes versions built with Qt, whose
  keys it keeps; that file is never written.
- **`.kvit/redirects.json` and `.kvit/settings.json`:** the table of renamed
  notes the links follow, and a vault's picture folders. Both are written in their established format.

## Building and checking

```sh
./build.sh               # build every package, the math library and build/kvit-notes
./build.sh --test        # also gofmt check, go vet and the headless tests
./build.sh --shots       # the scenarios' screenshots into build/shots
./build.sh --bench       # open, scroll and type in 1,237 blocks of Kvit Notes' docs (KVIT_BENCH_VAULT names the folder)
go test ./editor -run '^$' -bench Typing   # what a typed key costs in notes of 10, 190 and 1,000 KB, and a key in 300 to 6,000 lines of code
go test ./app -run '^$' -bench Typing      # the same in the vault window, with its word count, outline and find bar
./build.sh --cross       # also kvit-notes for Windows, macOS (both) and Linux
./build.sh --win         # kvit-notes for Windows onto D:, started on the Windows desktop
./build.sh --win-check   # the same, driven through a scripted check, read through UI Automation
./build.sh --run         # start kvit-notes here (needs a display)
./build.sh --update-gh   # first move go.mod to the latest kvit-ui on GitHub
packaging/build-all.sh   # the downloads for every platform into dist/ (--test tries them)
~/kvit-ui/tools/check-all.sh   # ./build.sh --test in every Kvit Go repository
```

The git hook in `.githooks/pre-commit` checks the Go files a commit changes:
`gofmt` on them and `go vet` on their packages, in a few seconds. It does
not run the tests, so run `./build.sh --test` before committing work
(`git config core.hooksPath .githooks` enables the hook in a fresh clone).

- **Tests run headless** on `unison.StartHeadless`: the real event loop, drawing and screen-reader tree, with input injected. They never open a window on the desktop.
- **No package-level map or cache may keep an interface.** Every test makes a
  `kvitui.UI`, whose fonts take about 11 MB, so a map with an interface, its
  fonts, a window or an editor in a key or a value adds up to gigabytes over a
  test run. Hold them with `weak.Pointer`, as `lineKey` in `editor/style.go`
  and `perUI` in `app/perui.go` do. `TestAnInterfaceNoLongerUsedLetsItsFontsGo`
  and `TestAClosedWindowIsLetGo` check it.
- **The scenarios check behaviour.** Each replays a storyboard with the same
  note and input and checks the note after each step.
- **The screens are held to kvit-ui's interface rules** in the Windows form and
  the macOS form. `TestScreensFollowTheInterfaceRules` reads the vault
  window's screens in `app/rules_test.go`, and the scenarios' steps and a note
  file's window in `cmd/kvit-notes/rules_test.go`. Add a new dialog, menu or
  view to `ruleScreens` in `app/rules_test.go`, since a screen not listed
  there is not read. Each file ends with the problems known when the check was
  added: a new problem fails the test, and so does an entry whose problem is
  gone, which is then taken off the list.
- **`--win-check` opens a window on the Windows desktop** for about 20
  seconds, twice. It drives the editor through the window's own key dispatch
  and never sends input to the desktop.
- **cgo is always off,** and every build must stay cross-compilable.
- **The math library needs zig.** Every build runs `tools/build-mathlib.sh`, which compiles MicroTeX with `zig c++` into `build/libkvitmath.so` (and, with `--cross`, `kvitmath.dll` and `libkvitmath.dylib` with a `math-res`
  folder into each `build/<os>-<arch>/`; with `--win`, beside the program).
  Without zig on the PATH, `--cross` and `--win` stop, while a plain build
  warns and goes on: its program and the math tests use a library an earlier
  build left in `build/`, which may be older than its sources, and without
  one the math tests skip. The program without the library runs with math
  off: formulas show as their TeX.

## Conventions

- **Module path.** `github.com/kvit-s/kvit-notes`. kvit-ui comes from
  GitHub at the commit `go.mod` names, as any Go module does: Go records one
  exact commit, and every build uses that commit until `go.mod` is moved. So
  a change in kvit-ui reaches this repository only after it is pushed and
  `go.mod` is moved to it, which `./build.sh --update-gh` does (with any
  other option, before it); a plain build never moves it. The option runs
  `go get github.com/kvit-s/kvit-ui@main`, asking GitHub itself, since Go's
  download server gives an older commit for a while after a push, and
  `go mod tidy`. It writes the
  versions of kvit-ui and go-text into `packaging/sbom.yaml`, which packaging checks against each program,
  and rewrites `packaging/THIRD-PARTY-NOTICES.md` from it. It then names
  commits in `../kvit-ui` that are not on GitHub, and uncommitted changes
  there, since no build can have them.

  `go.mod` has one `replace` line, for canvas, the library unison draws
  with: it takes `github.com/kvit-s/canvas v0.3.2-kvit.3`, a public copy of
  canvas 0.3.2 plus three commits, on its branch `kvit`. canvas 0.3.2, drawing
  with the graphics card as the window does, never frees the textures it
  makes for dashed and curved lines, clips to a rounded path, and pictures,
  so memory grows with every redraw; the first commit frees them. It also
  puts the whole of every font a PDF uses into it, 7 MB for one emoji on
  Windows; the second commit puts in only the characters the PDF draws, and
  `TestPDFHoldsOnlyTheCharactersItUses` fails without it. And it leaves a gap
  in a PDF for an emoji whose font has only pictures, as Linux's and macOS's
  do; the third commit puts the picture in, and `TestPDFShowsEmoji` fails
  without it. The line names
  v0.3.2 alone, so it stops applying once unison or kvit-ui asks for a newer
  canvas, and `--update-gh` then says so. Remove it once the canvas release
  in use has all three fixes, and give canvas's entry in `packaging/sbom.yaml`
  that release's version and origin again; if the release lacks one, the copy
  needs a tag for that release and the line has to name both. No other
  module is replaced: kvit-ui keeps its one patched go-text package inside
  its own module, so go-text is go-text's own release.

  Never point `go.mod` at a folder such as `../kvit-ui`: a track's copy is
  committed where no such folder is beside it, and the commit then fails.
- **unison stays unmodified.** Anything missing goes in this repository or in kvit-ui, never into unison.
- **Go only, with one exception.** The math engine, MicroTeX, is C++ in `third_party/microtex`, built as a shared library with a C interface
  (`mathtex/native`) and loaded at run time, so the Go build keeps cgo off.
  No other C or C++ goes into this repository.
- **The library's rules apply here too:** colours only from the theme's
  tokens, font sizes only from the interface's type roles or the document's
  typography. `TestSourceRules` checks the source.
- **History.** Commit on `main` and keep it linear, with no branches and no
  merge commits.
- **The repository is public, and `planning/` is never committed.** It is
  ignored, and holds local working material: launch, marketing and business
  planning and notes on experiments. Strategy documents never go into this
  repository or its history. Never add an exception for `planning/` to
  `.gitignore`.
- **Requests to other projects are not files of this repository.** Write a
  request to another project's agent in a file outside the project folder,
  such as in the system's temporary folder. Kvit Works keeps it and its
  result in Kvit Works's shared box for kvit-notes, which
  `kvit-works-remote box list` lists and `box read FILE` prints. The
  requests kvit-notes sent earlier, and their results, are there too.
