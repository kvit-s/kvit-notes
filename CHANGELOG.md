# Changelog

All notable changes to Kvit Notes are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- A code block with a line longer than its panel has Wrap beside Copy. It wraps
  that block's long lines inside the panel, and then reads Unwrap, which goes
  back to one line for each line of the source. The note itself does not
  change, and other blocks stay as they are.
- A program that uses the editor can have a quote that holds a list, a table,
  code or another such block drawn as those blocks, inset along the quote's
  bar (`editor.SetQuotedBlocks`), and can leave wiki links out of what it
  reads (`editor.SetWikiLinks`). A message box can keep pasted lines together
  as one paragraph (`KeepPastedLines`), and have typed or pasted text replace
  the selected blocks (`ReplaceSelectedBlocks`). Each is off until the program
  sets it, wiki links apart, which are on.
- A program that uses the editor can have a pasted picture that is not a PNG,
  such as a JPEG, written as one while its window goes on
  (`editor.SavePastedPictureInBackground`), and wait for it before a message
  that names it is sent (`editor.WaitForPictures`).

### Fixed

- A paragraph with many formatting marks that are never closed no longer
  freezes the app when a note is opened or typed in.
- `++`, `==`, `~`, `^` and `$` in ordinary text, as in `C++ and D++`,
  `a == b`, `~/notes` or prices in dollars, are no longer taken for formatting.
  An export follows the same rules as the editor, so a page has the formatting
  the note shows.
- A web address written without brackets ends where the address does: a full
  stop, a comma or a closing bracket after it is left out of the link, and
  brackets that are part of the address stay in it.
- A paragraph indented under a list item is drawn under the item's text, and
  stays the item's when the note is saved, exported or edited. It was drawn at
  the margin like a paragraph outside the list, and the numbers after it
  started again. Tab puts a paragraph below an item into the item, and
  Backspace at its start takes it out.
- Code with a line of more than 10,000 characters opens without a long wait.
  Such a line is drawn without colours.
- Pasting a large screenshot into the message box of a program that uses the
  editor no longer holds the window while the picture is written: a PNG is
  written as it is, without its author and time notes.
- In a program that shows a document with `editor.NewDocument`, a column of
  wrapping words and a document is no longer too short, with its bottom cut
  off, after the column has become narrower. A document asked for its size with
  no width given answered with the width it was last measured at, and now
  answers 0, so what holds it has to give it a width.
  A kvit-ui column also gets the right height when another part of it asks for
  exactly the column's width.
- Pasting a screenshot taken with Alt+PrintScreen on Windows is faster: making
  a PNG of a 4K screen takes about 0.18 s, where it took 0.26 s.
- On Windows, a right click on a file or folder in an open, save or folder
  dialog can no longer end the program because of another program's add-on to
  that menu. Windows loads such add-ons into Kvit Notes, and a memory fault
  that an add-on had already dealt with could still end it, with no message.
- The arrow after the language in a code block's header is there only where a
  press opens the language menu. A note that cannot be edited, such as an
  earlier version or one in the trash, had it too, and so had Markdown kept as
  written, such as front matter, and a table's source. A press on it there
  opened nothing.
- A press at the top left of a collection query's results no longer opens the
  menu of code languages, which belongs to the query's source. A press at the
  top right of the results, or of a table of contents, no longer replaces what
  is on the clipboard with the block's source.
- In a note that cannot be edited, a table of contents, a query's results, a
  task board, a diagram and an equation stay drawn when they are pressed or the
  arrow keys reach them. They were replaced by their source.
- The menu a right-click opens in a note that cannot be edited has only the
  commands for the block that work there: Copy, Copy as and Export. It listed
  all of them, such as Delete and Turn into, which did nothing.
- A code block in a note that cannot be edited no longer says "Ctrl+Enter: new
  block" when it is clicked, since no block can be added there.
- Long lines of code indented with tabs wrap inside their panel in a PDF. They
  ran past it, and with two or more tabs their ends were cut off at the edge
  of the page.
- Typing in a long note is much faster, which shows most with a dictation
  tool that sends a whole sentence of keys at once. In a note of 1,000 KB each
  character took about 140 ms, and now takes about 1 ms, with the outline shown
  or the find bar open as well.
- Typing in a long block of code no longer waits at every key. In a block of
  6,000 lines each character, and each step of the caret, took about 2 seconds;
  a character now takes about 11 ms and a step of the caret less than 1 ms.
  With the find bar open on a word that is in the block 6,000 times, a character
  took over 3 seconds more, and now takes about 14 ms.
- Typing in a note while the find bar is open no longer scrolls away from the
  caret to the current match. The note scrolls to a match when you search or
  step to one.
- Undo takes far less memory in a long note. 200 steps in a note of 1,000 KB
  took about 760 MB, and more as editing went on; they now take about 2 MB.
- The last six searches are listed under the search field while it is empty
  and has the caret. The list was there before but never drawn. Down moves
  into it, Enter or a click searches again, and Escape closes it.
- A task board's columns show their whole names where they were cut to a
  letter or two in a narrow window. A column's buttons, to move it, add a card
  and delete it, are shown while the pointer is on its heading.
- A task board wider than the note scrolls sideways, where its last columns
  were cut off and could not be reached. Use the scrollbar under the columns,
  a sideways scroll, or Shift and the wheel; a card or a column dragged to
  the side of the board scrolls it too.
- A PDF has every column of a task board, where those that did not fit across
  the page were left out: they go in further rows below. A page ends between
  two rows of columns, or between cards when a row is taller than a page, and
  no longer cuts through a card's text. The next page then has the names of
  the columns that go on at its top.
- The lines between a table's rows are as dark as the lines round it. They
  were paler on Windows, and elsewhere with some text sizes and line heights,
  where a row's height was not a whole number of pixels.
- Code in a PDF made on Windows can be searched, selected and copied. It was
  drawn as shapes, because Windows' own code font, Cascadia Mono, is of a
  kind the PDF writer cannot put into the file, so code is now in Consolas.
- A PDF is far smaller. It holds only the characters it uses, where it held
  the whole of every font: about 0.5 MB for each of the text's fonts, and on
  Windows 7 MB or more for one emoji, or for the mark of a done card, a due
  date, or a Success, Error, Tip or Note callout.
- A PDF made on Linux shows emoji, in colour. It left a gap for each, and for
  signs such as ↔ and ⚠ that Linux draws as emoji. They are pictures in the
  PDF, so they cannot be searched or copied as text.
- On Linux, a space after an emoji is as wide as any other, in the window and
  in a PDF. It was as wide as the emoji.
- A PDF uses the code font chosen in the settings. It always had the system's
  own.
- The dialogs that import files, insert or change a link, and change a web
  page card's address have a button that says what it does, such as Import or
  Update link, in place of OK. The import question names the files, folders
  and clashing names in plain words.
- The dialogs for a link and for a web page card's address stay open when the
  URL is missing, or is no web address for the card, and say so under the
  field, where they closed without doing anything.
- Remove link in the link dialog removes the link after its URL was changed in
  the dialog. It kept the link, with the changed URL.
- Changes other programs make to a vault are noticed when the system refuses
  to watch its folders, as Linux does once all programs together use up its
  watchers. Kvit Notes then reads the vault every few seconds, and says so in
  the status line. Before, it noticed none of them and did not say.
- Changes are also noticed in folders that arrive inside another, as when a
  folder tree is copied into a vault that is open.
- In a vault that cannot be written, the greyed-out Save and Reset buttons of
  its settings say why when the pointer is on them, and to a screen reader.
- On Windows, a note with more pictures than are kept in memory (64 MB) drops
  the one shown longest ago to make room. It could drop any of them, even the
  one just loaded, and then had to load that again.
- A click at the top of a task board no longer presses the language and Copy
  buttons of a code block, which were there without being shown.
- Names you gave keep their capitals on a Mac: folders, templates, notes and
  board columns in menus, and the buttons for a card's labels and for the
  columns it can move to. Those buttons also keep an "&" in a name, which
  they dropped on every system.
- Memory no longer grows without limit while a window shows a diagram with
  dashed or curved lines, or as more and more pictures are shown. When a
  window was drawn with the graphics card, the drawing library, canvas
  0.3.2, never freed the textures it made for them. Kvit Notes is now built
  with a copy of that release that frees them (`github.com/kvit-s/canvas`,
  v0.3.2-kvit.3).
- The downloads now include the MIT licence of Heroicons, whose
  inbox-arrow-down symbol kvit-ui redrew for its icon font
  (`fonts/Heroicons-LICENSE.txt` in the licences folder).

## [2.0.0-rc1] - 2026-12-13

The first release candidate of Kvit Notes 2.0, a test version. Kvit Notes is
written again in Go, on the unison toolkit and kvit-ui, instead of Qt: each
download holds one program and the math library, MicroTeX, which the
program loads when it starts. It opens the same vaults (folders of notes) as
1.0.0, in the same formats, so either version can open a vault, though both
never have the same vault open at once.

### Changed

- Kvit Notes is one program instead of a Qt application and its libraries.
  The downloads are a Windows installer and portable zip, a macOS disk image,
  a Linux AppImage and tar.gz, an AUR package that installs the tar.gz, and
  the sources and manifest Flathub builds the Flatpak from. The macOS app is
  universal, for Apple silicon and Intel Macs, where 1.0.0's disk image was
  for Apple silicon only. The release workflow
  (`.github/workflows/release.yml`) builds every download on GitHub's
  Windows, macOS and Linux machines and tries each one there.
- The app keeps its settings in a file of its own, `ui.json` in the user's
  configuration folder under `kvit-notes`. On its first start it copies the
  settings 1.0.0 kept in its `settings.json`, which it never writes.
- Mermaid diagrams are read by the grammar of mermaid.js 11.16.0 for
  flowcharts and sequence, class, state and entity-relationship diagrams,
  and a diagram that mermaid.js refuses is reported as an error instead of
  being drawn.
- In flowcharts and class, state and entity-relationship diagrams, the boxes
  on each level are ordered to reduce how many lines cross. A line that
  skips a level of the diagram runs in a lane of its own beside that level's
  boxes, and every line starts and ends on the outline its box is drawn
  with, such as a diamond's slanted sides or a circle's curve.
- A block's gutter is one row, the block-menu button and the drag handle
  side by side on the block's first line, and blocks sit closer together.
  The block menu's "Insert block below" adds a paragraph under the block and
  opens the / menu in it.
- An audio or video block is drawn as a card that opens the file in the
  system's player, rather than playing inside the note.
- The caret stops blinking 10 seconds after the last key press or caret
  movement and stays shown, because each blink redraws the whole window.

### Added

- A GIF of several frames is drawn still, at its first frame with a "GIF"
  mark, and plays while the pointer is over it or while it is open full
  size.
- PDF export cuts pages between lines of text and between a table's rows,
  keeps a heading on the same page as what follows it, and repeats a table's
  header row on each page the table continues onto.
- On macOS the menu bar has an Edit menu beside File and View, and each menu
  acts on the window in front.
- Under WSL on Windows, a picture copied in a Windows program can be pasted
  into a note.
- The block editor is a public Go package, `editor`, that other programs can
  embed: as a read-only document, as a message box, or with panels and
  highlights of their own drawn between and beside its blocks.

### Removed

- The Files view in the sidebar, which listed every file in the vault's
  folder and opened text files, pictures, audio and video in viewers of its
  own.

## [1.0.0] - 2026-08-14

The first public release: the full block editor (hybrid live-preview
markdown, the complete block palette, tables and kanban, callouts, toggles,
embeds, drop caps), a notes collection with folders, tags, global search,
wiki-links with backlinks and a quick switcher, LaTeX math with the NewTX
default face, five natively rendered Mermaid diagram families with
on-diagram editing, ASCII-diagram repair, import/export (Markdown, HTML,
PDF, plain text), themes and typography settings, autosave with backups and
crash recovery, and War-and-Peace-scale performance.

Kvit Notes 1.0.0 was built with Qt. The files, settings and build options
this entry names are those of that version, in this repository at the tag
`v1.0.0`.

### Added

- The vault's files are now browsable beside its notes. A Files view in the
  sidebar lists the open root as it is on disk, expanding a folder only when
  the reader opens it and leaving out what `.gitignore`, `.git/info/exclude`
  and the vault's own ignore patterns exclude, so a working copy's build tree
  does not fill the pane. What a file opens into follows what it is: a
  markdown file opens as the note it is, a source or text file opens in a
  read-only viewer that highlights it by language and can be pointed at a
  line, an image opens in a viewer that fits and zooms it, and audio or video
  opens in a player. A file the text viewer refuses — over 16 MiB, or not
  valid UTF-8 — can still be handed to the desktop application that owns it.
  A rail beside the sidebar keeps the roots being worked in, so moving
  between two vaults does not go back through the folder picker, and a dock
  across the bottom of the window is a further slot a linked module can fill,
  as are sidebar views of its own.

- A linked module's contribution to a note now leaves with that note when it
  is exported. Such content is drawn beside the note rather than held in its
  blocks, so it was in no export at all, and the Export command silently
  dropped content the note visibly had. A module answers markdown for a given
  note and the exporter appends it where it resolves that note's own
  markdown, which carries it into all four formats and every whole-note
  scope, including a combined collection file, where each note's contribution
  goes into that note's own section. A block-scope export carries none of it,
  since the reader picked particular blocks and a contribution is about the
  note. The export dialog names each contribution by the label its module
  gives it, before the destination is chosen. With no module installed every
  export is byte-identical to what it was.

- The backup dialog now shades the part of a stored version that the note as
  it stands no longer has. A timestamp and a first line do not tell two edits
  of one afternoon apart; the comparison behind the shading aligns the two
  documents' blocks, so an inserted paragraph shifts nothing after it, and
  marks the run between each pair's common prefix and common suffix.

- A markdown document can now be drawn read-only outside the editor pane,
  rendered as blocks, swept across with the pointer as one piece of text and
  copied out as markdown. Choosing which stored version to restore is the
  first place it is used: the backup dialog draws the version under the cursor
  instead of offering one elided plain line per version, so two edits made the
  same afternoon can be told apart, and any part of an old version can be
  copied without restoring it. Inside such a document the inline markers are
  hidden, wiki-links resolve against the open collection, equations render,
  and a code fence is highlighted by language — the same rendering the editor
  gives, with no caret, no menus and no way to write. Nothing it draws is part
  of the open note: the note's blocks, their order and its undo history are
  untouched, and no file is opened for writing.

- A linked module can now mark a run of characters inside a block and have
  the editor draw it, as a background wash, as a border outline, or as both
  in colors it chooses. The editor has painted marked ranges for years for
  its own search hits, with one producer and one appearance; this is a second
  producer, so anything holding a pointer into a paragraph, such as an
  annotation over a phrase or a comment's quoted span, can show where it
  points. A span is addressed the way a search hit is, by block and by offset
  into the block's displayed text, and it is drawn rather than inserted: the
  note round-trips byte for byte and its undo history is what it would have
  been.
  Overlapping and nested marks are all drawn, and a module can ask where one
  landed, which is one rectangle per line a marked phrase wraps onto.

- An application can now reserve a subtree of the vault and nominate the few
  files in it the note index should see. The scanner has always skipped
  dot-prefixed directories, which is right for working copies and control data
  and wrong for the one document in each folder that somebody may want to find
  again. A nominated file is indexed, full-text searchable and reachable by a
  folder-qualified `[[link]]`, and it is grouped under a label of its own in
  the note list and the quick switcher. It is not one of the user's notes: it
  never resolves from a bare `[[name]]`, and it stays out of the note counts,
  the tag registry, query-block results and a vault-wide export. Nothing is
  reserved unless something registers it, and with nothing registered the
  vault behaves exactly as before.

- A linked module can now draw inside the document view rather than only
  around it. Three things are registered with `DocumentDecorations`: a
  container drawn after a given block, a glyph in a reserved column at the
  right edge addressed by block and by visual text line, and a header pinned
  across the top of the editor column that the document scrolls under. The
  header is a fourth UI slot beside the existing three. Containers and glyphs
  are rendered, never inserted: the document model is untouched, so block indices
  and the note's undo history are exactly what they would have been without
  them. The editor installs nothing itself, and with nothing registered no
  column is reserved and the layout is unchanged.

- Every control the application draws itself now reaches a screen reader with
  a role, a name and its state. The buttons in a block's gutter, the find
  bar's arrows and toggles, the formatting bar, the task board's card
  controls, the table's chips and column grips, and the to-do checkbox used to
  be rectangles with a tap handler on them, which is nothing at all to an
  assistive technology and unreachable without a pointer. A button labelled
  with a glyph now says what it does rather than reading out the character it
  draws, and a to-do announces whether it is done.

- The colour, callout-type, divider-style, image-effects and date pickers take
  the keyboard. Each one announces itself when it opens, moves between choices
  with the arrow keys or Tab, names each choice ("Red", "Warning", "Full
  width") instead of reporting a hex value, takes one with Return, closes on
  Escape, and hands the keyboard back to whatever opened it. Text colour and
  callout colour previously had no keyboard route of any kind.

- An **interface size** setting on the Appearance tab, sizing the sidebar,
  note list, toolbar, status bar, dialogs and block furniture. It is separate
  from the editor font, which sizes the text of a note: enlarging one no
  longer means enlarging the other, and operating-system display scaling
  remains the way to enlarge both at once.

- **Motion** is now a three-way setting — reduce it, leave it, or follow what
  the desktop asks for, which is the default for a new installation. An
  installation that had already chosen keeps its choice.

- The operating system's high-contrast mode is followed. With the theme left
  on "System", turning on High Contrast in Windows, Increase Contrast on
  macOS, or GNOME's high-contrast setting resolves the application to its own
  high-contrast theme; an explicit theme choice still wins.

- A dialog now opens with the keyboard on the control it is about, and hands
  it back to whatever opened it when it closes. A dialog that is a question
  and a few buttons opens on the one that changes nothing.

- Menu access keys on Windows and Linux. Every command in the File, View and
  Insert menus, and in each of the twelve menus the pointer opens, now has one
  letter of its label underlined; typing that letter while the menu is open
  runs the command. Submenus have their own, so a path can be typed whole: in
  the block menu `A` then `C` is Align → Center. The three toolbar menus stand
  in for a menu bar the window does not have, so Alt+F, Alt+V and Alt+I open
  them from anywhere, including while typing in a block. Pressing Alt on its
  own still does nothing, because Qt Quick binds the key combinations but does
  not implement the Windows menu-bar activation a bare Alt press expects. The
  underlines are also drawn from the start rather than appearing when Alt is
  held, since Qt does not read the Windows "Underline access keys" setting.
  macOS has no access-key convention and shows no underlines; its menus keep
  the system menu bar and the Command shortcuts. The code-block language
  chooser is deliberately left out, since its entries are values rather than
  commands. A command with no key, and two commands in one menu claiming the
  same letter, both leave a menu that photographs correctly, so the letters
  are checked (`tools/check-menu-access-keys.py`) rather than reviewed.

- The text on a web embed card, in a collection query's results, and in a
  table of contents can now be selected with the pointer and copied. Those
  blocks draw their text rather than putting it in an editor, so it behaved
  like a picture of text: it could not be swept, and the only way to take any
  of it was the block menu's "Copy as → Plain text", which takes all of it.
  A drag now selects a span the way it does in a paragraph, from mid-word in
  one line to mid-word in another, with a double-click taking the word under
  the pointer and a third click the whole line. Ctrl+A takes everything the
  block drew before it takes the document, Ctrl+C copies what is highlighted,
  and Escape drops it. What lands on the clipboard is the text on screen:
  cells that share a line are joined by tabs and lines by newlines, so a
  swept query grid pastes as a grid. Selecting a query row no longer opens the
  note it names, and sweeping a table-of-contents entry no longer jumps to
  that heading. A selection that runs across one of these blocks from the
  paragraphs around it is unchanged: the block joins that range whole and
  still contributes its markdown source.
- A new note names itself from its first block. Notes are created before
  there is anything in them to name them after, so they arrive as "Untitled",
  "Untitled 2" and so on, and a list of those says nothing about what is in
  them. The first block usually does: the note takes that heading, or the
  first 60 characters of the paragraph where there is no heading, as soon as
  the caret leaves the block or the note is saved. It happens once — only a
  note still carrying the automatic name is renamed this way, so a name you
  typed, or one this produced, stays put however the heading is edited later.
  A name already taken, or a first block that is a table, an image or a code
  fence, leaves the note called what it was called.
- A rectangle of table cells can be selected by dragging from one cell to
  another, and copied with Ctrl+C. What lands on the clipboard is a table of
  its own: the selected cells under the header cells of the columns they came
  from, since markdown has no notation for a fragment of a table. Ctrl+X
  copies and empties the rectangle, Backspace or Delete empties it, Escape or
  a click in a cell drops it, and the right-click menu carries the same copy
  and clear commands while cells are selected. A selection could only ever be
  the text inside a single cell before, so there was no way to take part of a
  table anywhere.
- Ctrl+Enter in a table cell makes a block below the table and puts the caret
  in it, the same key the code, equation, diagram and query blocks use where
  their own Enter belongs to their content. A hint under the grid names it
  while a cell is being edited, as those blocks name theirs.
- The table size grid answers the arrow keys: left and right change the number
  of columns, up and down the number of rows, within the 8 by 8 grid. Enter
  inserts the selected size and Escape dismisses the grid, as before. Each
  opening starts from the 3 by 3 default rather than from the last selection.
- Each block gutter now has a visible menu button below its drag handle. The
  menu can copy the block normally, copy it explicitly as Markdown, plain text
  or HTML, and export just that block as Markdown, HTML, PDF or plain text. On
  a block selection the same commands act on the whole selection. Menu and
  Shift+F10 provide the keyboard route.
- The block menu opens on a right-click anywhere in a block's left gutter, for
  every block type. It answered the drag handle alone before, a fourteen-pixel
  target that appears on hover, so the commands on it — Turn into, Duplicate,
  Delete, Move, Indent, Remove line breaks — were reachable by whoever already
  knew where to aim. A gutter right-click on a block inside a block selection
  opens the selection menu, as the handle does.
- A caret in the space between two blocks. Pointing at the blank line between
  two blocks draws a line in it; clicking turns that into a blinking caret, and
  typing makes a paragraph there holding what was typed. "/" opens the block
  type menu instead, and Enter leaves the paragraph empty. Up and Down walk the
  caret between spaces and Escape leaves it. Ctrl+Enter on selected blocks
  places it after them, which is the keyboard route to the space below a table,
  code block or diagram, whose own Enter key belongs to editing them.
- Single-file mode: `kvit-notes <file.md>` opens a lone markdown file with
  no vault. Collection chrome stays hidden, startup is immediate, and the
  full block editor (math, diagrams, tables, kanban) works in-file. A quiet
  status-bar line, "Create vault from this folder…", upgrades the file's
  folder into a vault without touching its files.
- Disclosed, opt-out update check: at startup, at most once per day, the
  editor asks the GitHub Releases API whether a newer version exists and
  shows a passive status-bar notice if so. Settings → General turns it off.
  No telemetry, no automatic download.
- `--math-selftest` flag: headless probe that verifies the installed math
  resources resolve and render (packaging QA).
- Cross-platform build presets (`CMakePresets.json`), install targets, and a
  relocatable math-resource path for packaged builds.
- Application icon.

### Changed

- The editor opens at 14 px with a line height of 1.3, where it used to open
  at 15 px on the font's own line height, which sets prose solid — no leading
  between lines, so a paragraph reads as a block of text rather than lines of
  it. Nothing about the type scale changes: heading and code sizes remain
  ratios against a 15 px base, so at 14 they come out 30/22/19/16 with code at
  12, and setting the base back to 15 in Settings reproduces the previous
  32/24/20/17 and 13 to the pixel.

- A product built on this editor's core keeps its own settings file. The
  organization and application names decide where the per-user profile lives,
  and the core set them itself with no way for another binary to say
  otherwise, so two products built from it read and wrote one file: each
  restored state the other had written. The names are now given at
  construction, and this application's own name is unchanged, so its profile
  is where it has always been.

- Colours across all four themes now meet WCAG 2.1 level AA: 4.5:1 for text
  and 3:1 for the parts of a control that show where it is and what state it
  is in. Fourteen token pairs were below the line, concentrated in the light
  and sepia themes — faint text, code comments and strings, warning and
  success text, the outline of an unchecked to-do box, the bar beside a quote,
  list bullets. Each moved to the nearest value of the same hue that clears
  the floor, so the appearance shifts as little as the requirement allows.

- The label drawn on an accent-filled control is now computed from the accent
  rather than stored as white. A custom accent chosen from Settings therefore
  gets a label that suits it, where a pale one used to produce white text on a
  pale fill; the accent picker also warns when the chosen colour is too faint
  against the page.

- On macOS the File and View menus are in the system menu bar at the top of
  the screen, where a Mac application's menus belong, rather than on buttons
  inside the window; "Settings…" and the quit command appear in the
  application menu the way macOS places them. The toolbar keeps its File and
  View buttons on Windows and Linux, and both places show the same commands
  because they are the same two menu definitions.

- macOS packages from release tags and manual `main` packaging runs are now
  Developer ID-signed, notarized and stapled. The packaging job fails instead
  of uploading an ad-hoc artifact when credentials, signing, notarization or
  Gatekeeper verification fails.
- The default gap between editor blocks is now 4 px instead of 8 px. It can
  still be adjusted from 0–40 px under Settings → Typography → Block spacing;
  previously saved choices are left unchanged.
- The caret in the space between blocks now accepts Ctrl+V / Cmd+V. Plain
  lines become paragraphs at that exact seam, structured Clipboard content
  keeps its block types, and paste-as-plain drops formatting; the caret then
  continues at the end of the pasted blocks.
- A collection query's spec editor now opens above its results instead of in
  place of them, the way a diagram and an equation keep their preview while
  their source is being written. The results are the only preview a query has,
  so putting them away for the duration hid the answer to the question being
  asked.

- A newly inserted block no longer fades in. While a list is running that
  fade it discards any height a row reports, and never revisits it, so a row
  that acquires its height while the animation runs was drawn over the row
  below it until the reader next edited something. Diagrams, images and
  anything else that sizes itself asynchronously are the rows that hit it.
  Insertions, deletions and reorders still slide the rows below them, under
  the reduced-motion setting as before.

- Enter in a table cell moves down the column, the way it does in a
  spreadsheet and the way Down now does. It ended the edit and left the caret
  on the block before, which meant filling a column was a press of Enter
  followed by a click or a Tab across the whole row. Shift+Enter still breaks
  a line inside the cell.
- The window's two menus sit next to each other at the left of the toolbar, and
  File holds what acts on documents. Export, Import, Settings, the keyboard
  shortcut reference, quick capture and the template commands were spread
  between a View menu at the far right of the toolbar and a Templates button
  beside it, so the menu named after what the window shows was also the way to
  write a PDF. View now holds the panels, the editor modes, the theme and the
  motion setting, and nothing else.
- The project is licensed under MPL-2.0 (LICENSE, per-file headers).
- A task-board card carries its labels and its due date in a strip under the
  title, which is also where both are set: "+ tag" opens a field offering the
  labels the board already uses, so one can be reused rather than retyped, and
  each label chip removes itself. "+ due date" opens a calendar, so the one
  date the storage grammar is strict about never has to be typed. Typing
  `#label` on the card's own line still works, since that is what the file
  holds, but nothing about a line of text said so.
- Task-board cards record the day they were added and the day they were last
  changed, and say so at their foot. Both ride in an HTML comment at the end of
  the card's line, where they stay out of the text being edited and render as
  nothing in every other markdown tool; a card written before this says only
  what it knows rather than claiming a day.
- Task boards are edited on the board. Clicking a card's text opens an editor
  on the card's own line, where a typed `#label` becomes a label and a typed
  `📅 2026-08-01` a due date; clicking under it opens one on the description,
  which now shows on the card, holds as many lines as it is given, and
  renders formulas and `[[wiki-links]]` like the rest of a note. The dialog
  that used to be the only way in keeps the structured fields (labels, due
  date) and the pointer-free "Move to column" and "Delete card", and is
  reached by right-clicking a card.
- A task board's filter chips do something visible: the cards without the
  chosen label leave the columns instead of dimming, the column counts read
  "2 of 5", and a line beside the chips reports how much of the board is
  showing, with a way back. A "Hide done" chip keeps finished cards out.
- A task board column can be renamed by clicking its name, collapsed by the
  triangle beside it, and deleted with its cards; its header controls
  highlight and name themselves under the pointer. A new column and a new
  card open their editor rather than arriving called "New column" and
  "New card".

### Fixed

- The Tags and Search views in the sidebar now show what they answer.
  Notes, Folders, Tags and Search are four ways into one collection, each
  narrowing the same note list, and the list was drawn for the Notes view
  alone: choosing a tag filtered a list that was not on screen, and the
  Search view typed into a field whose matches were drawn inside a pane the
  shell had hidden. What appeared instead was the pane's own contents spread
  down an otherwise empty column, under a heading that still read "Notes".
  The heading now names the view the rail chose, the note list says which tag
  is filtering it, both views say what they are for while empty, and the
  recent searches stand on their own in the Search view.

- A launch with no arguments comes back to the vaults that were open when the
  session ended. Quitting with two vaults open reopened one of them, and
  closing the only window reopened the default vault rather than the one just
  closed, because the record of what is open is rewritten every time a window
  is handed back — right while the application runs, and wrong on the way
  out, where the last window to go recorded nothing at all.

- A profile naming a sidebar view this build has no pane for no longer opens
  a blank sidebar. A stored view id was restored as it stood, so an id from a
  build with a module installed, or from a version that has since dropped a
  view, left every pane declining to draw — including the buttons that would
  have switched back, so the View menu was the only way out. An unknown id
  now falls back to the note list.

- Under WSL, "Open with desktop" opens the file that was clicked rather than
  the Windows Documents folder. Every such click hands the opener a `file://`
  URL naming a path in the Linux session, which `explorer.exe` cannot follow;
  given one it opens Documents, and because it exits 1 on success the click
  was recorded as opened, so the reader got an unrelated window and no sign
  of a failure. Each opener now says which spelling of a file it takes, and
  where a path cannot be spelled for it the opener is skipped and the click
  is reported as failed.

- The editor's scrollbar handle no longer changes size while the reader
  scrolls. The document view builds only the rows near the window and works
  out how tall the note is from the average of those, keeping no record of a
  row once it has scrolled away. In a note of very unequal rows (headings,
  one-line paragraphs, wrapped paragraphs, fenced blocks, lists) that figure
  moved on every notch of the wheel and the handle grew and shrank with it, on
  the way down and on the way back up alike. The heights the view measures are
  now remembered for as long as the note is open, and a row nobody has built
  yet is estimated from the measured rows drawn the same way and holding about
  as much text, so the figure settles instead of wandering and is exact once
  the reader has been through the note. Measured over one read of a
  150-block note, the handle's length varied by 48% before and does not vary at
  all now. Dragging the handle also lands where the bar says it will, whatever
  part of the note has been built: a drag resolves to a block rather than to a
  scroll offset, whose zero moves under the reader as the view builds and
  discards rows.

- An inline equation now stands on the same baseline as the words around it.
  `$x$` sat about a pixel lower than the `x` beside it, because the math
  engine reports a formula's height as a whole number of pixels while drawing
  it from the unrounded one, and the baseline the editor aligned to was
  derived from the rounded height. The formula's extents are also rounded up
  rather than down, so the last row and column of a glyph can no longer fall
  outside its own bitmap.
- An equation is drawn at the size of the text around it on a high-resolution
  screen. Formulas are rasterized at the display's device pixel ratio so they
  stay sharp, but a Qt image reports such a bitmap's size in physical pixels,
  and that number was used as the drawn size. Every inline and display formula
  therefore came out at the ratio's multiple of the size it should have had:
  double on a Retina Mac or a 4K screen at the default scaling, where a
  formula overlapped the words beside it and the block below, and half again
  as large on Windows at 125%. The equation blocks, the inline overlay and the
  `\` completion menu's preview glyphs now convert that pixel count back to
  logical units, so a formula matches its text at every ratio and still uses
  the full-resolution bitmap.
- A block that grows just after it is added no longer draws over the blocks
  below it. The note list used to slide the rows under an insertion to
  positions measured from the new row's height at that instant. A pasted
  Mermaid diagram has not rendered its picture or opened its source editor at
  that point, so it could later cover about 160 pixels of the text below it.
  Displaced rows now take their positions directly from the list as delegate
  heights change instead of animating toward stale coordinates.
- A fenced block copied from outside Kvit and pasted into a note becomes the
  block it describes. A ```mermaid diagram used to arrive either as a stack of
  paragraphs with the backticks still in them, or as a single code block
  holding the whole thing, fence markers and all, whenever the source offered
  an HTML flavour of the selection the way every code editor does. Neither is
  what anyone pastes triple backticks meaning to get, so a payload opening one
  is now read from the clipboard's plain text and parsed the way Kvit's own
  copied blocks are, whatever else the source put on the clipboard. The fence
  may be indented, as one under a list item is; the indent is stripped with
  it. Prose with no fence in it still splices in line by line, and a paste
  into a code block still keeps every character, because there a fence is part
  of the listing.
- Ctrl+Enter out of a diagram, an equation, a query or a table leaves the new
  block directly under it. These blocks are a different height while they are
  being edited — a diagram shows its source above its preview, a query puts
  its results away while its spec is written — and the block list positions an
  inserted row against the height its neighbour has at that moment, without
  re-reading it afterwards. Folding the editor away in the same frame as the
  insert left a band of empty space the height of the editor between the block
  and the new one, and nothing reclaimed it: not scrolling, not a forced
  relayout. The block now folds first and the row is inserted a frame later.
- A part of a block that only exists while it is being edited opens where it
  can be seen. A task-board card grows a description field when it is clicked,
  and at the end of a note that field appeared below the bottom of the window:
  scrolling to it was impossible, because the moment the pointer left the card
  the field folded away and the note was short again. The editor now scrolls
  the field into view as it opens and while typing grows it, and it does the
  same for a table row growing around its live cell.
- The note scrolls past its last block, by about a third of the window. The
  end of a note could only ever sit against the bottom edge of the window,
  which is the worst place to work on it — anything a block grows downwards
  there had nowhere to go.
- A table fills the same content column as the blocks around it. Its grid
  stopped 36 pixels short of the right edge a paragraph's text reaches, so a
  table read as indented from the right for no reason, and the rounding of
  the per-column shares could leave it a pixel or two short of that edge even
  once the width was right.
- The arrow keys move around a table. Up and Down walk the column, from the
  header row through the data rows and out of the table into the blocks above
  and below it; Left and Right cross to the neighbouring cell from the two
  ends of a cell's text, wrapping to the next or previous row past the last
  and first column, and the caret enters each cell on the side it came in
  from. Each key belongs to the cell's own text until the caret reaches that
  edge of it, so a cell holding line breaks or a long wrapped value is still
  edited normally. None of the four did anything for the table before: they
  reached the block list's own navigation instead, which moved the view to
  whichever row it still called current, so pressing Down in a table at the
  end of a note scrolled to the top of the note.
- Clicking a cell of a table that already had one live puts the caret in the
  cell that was clicked. The block took the keyboard back off the cell's
  editor immediately after handing it over, so what was typed went nowhere.
- A block that grows when it is inserted is scrolled into view at its full
  height. An inserted table replaces a one-line paragraph with a grid several
  times taller, and the view was positioned before the grid had that height,
  so a table inserted at the foot of the view showed its header row and
  nothing else. The focused row is now followed for a few frames and brought
  back into view as its height settles: fully visible where it fits, header
  row at the top of the view where it does not.
- An insert dialog opened from the slash menu keeps the keyboard. Choosing
  Table, Image, Audio / Video or Web Embed put the caret back into the block
  behind the dialog one tick after it appeared, so keys went to the block
  rather than to the dialog — visibly so on the table size grid, whose arrow
  keys moved the caret instead of the selection.
- A chooser that drops out of a button stays inside the window. On a callout
  at the foot of a long note, the list of kinds ran past the bottom edge and
  was cut off there: of the seven kinds only the first few were visible, and
  the rest could not be reached at all. Qt does not push a popup within its
  window unless it is given a margin, and nine of them had none, so the same
  thing happened to the callout colour dot, the divider style picker, the
  image effects popover, a to-do's due-date calendar, a task-board card's
  label list, the tag suggestions, the replace-all preview and the diagram
  label editor. Each is now moved up rather than clipped, which can overlap
  the block it belongs to. The block menu, the slash menu and the two
  completion menus already did their own edge handling and are unchanged.
- A block equation, a Mermaid diagram and a query spec can be left from the
  keyboard. All three edit a fenced source where Enter is a line break, since
  an `aligned` body, a list of diagram statements and a `from:`/`where:` spec
  each need more than one line, and none of them offered the Ctrl+Enter exit
  the code block has had. The caret could only get out by an arrow key onto an
  existing neighbour, or not at all when the block was the last one in the
  note.
  Ctrl+Enter now commits the source and starts a paragraph below in all three,
  and each names the key in its own bottom-right corner while its editor is
  open, where the code block already names it. In a Mermaid block Ctrl+Enter
  previously forced the preview to re-render, which the 250 ms debounce does by
  itself moments later.
- A query block exports as its answer. HTML and PDF export printed the
  `from:`/`where:` spec as a code listing, in the board view as well as the
  table view, so what reached the file was the one part of the block a reader
  never sees on screen. Both views now carry what the block shows, evaluated
  against the collection as the export runs, and a spec that does not parse
  exports its error rather than passing for content. A note exported with no
  vault open still exports the spec, since there is nothing to ask.
- A web embed exports as a link. An `![](url)` naming a page rather than an
  image file was written out as an `<img>` pointing at the page, which every
  viewer draws as a broken image, so the card looked as though it had been
  dropped. It now carries the page title and description where the preview
  cache already held them, and the URL where it did not.
- A task-board card exports with what is on it. Only the title and the tick
  survived; the labels, the due date and the description went missing, and the
  columns carried no card counts.
- Images stay inside the page in an export. The stylesheet's width cap was
  written with a doubled percent sign, which the string formatter passes
  through as it stands, so browsers discarded the rule and a wide picture ran
  past the text and off the edge.
- Highlighted text is legible in an export made under a dark theme. The `==`
  background was a fixed pale yellow whatever the theme, and the dark themes
  export near-white body text onto it.
- Selecting text by dragging downward through a block works. The block list
  flicks on a drag with enough vertical travel, and it filters its rows' mouse
  events to do it, so it took the pointer away from the editor as soon as a
  downward drag passed the threshold. Nothing highlighted and the caret landed
  wherever the button came up, which looked like a selection starting in a
  random place; a sideways drag, which the list has no use for, always worked.
  Text under the pointer now holds the drag until the button is released.
  Wheel, scrollbar and edge auto-scrolling are unchanged.
- A task-board card whose title carries a formula lines its checkbox up with
  the title again. A formula makes that line taller than a line of text and
  the words inside it sit lower to make room, so a checkbox pinned to the top
  of the row floated above the title it belongs to.
- Dragging a card between task-board columns works, as does dragging a column
  by its name to reorder it. Two things were taking the gesture: the editor's
  own drop area, which covers the page above every block and accepted the
  drag before the board's targets could see it, and the board's sideways
  scroll and the document's downward scroll, which took the grab as soon as
  the pointer moved so the view slid while the card stayed put. A drop now
  lands where the pointer is, with a line showing the slot it will take.
- A `[[wiki-link]]` written in a table cell or on a task-board card renders as
  a link and opens the note, rather than showing as ordinary text that did
  nothing when clicked. Links in both are drawn in the theme's link colour
  instead of Qt's default blue.
- The task-board card dialog follows the light and dark theme. Its fields
  were left to the Fusion style, which reads the desktop palette rather than
  the note theme, so a dark note opened a light dialog.
- Settings dialog: the title bar now drags the dialog, so it can be pushed
  aside to watch a theme or typography change land in the document behind
  it. The tab strip no longer spills past the dialog's right border — the
  theme cards had demanded more width than the dialog had, and now wrap.
- Diagram labels now use the same font as the text around them. With no
  editor font chosen — the default — the diagram canvas was handed an empty
  family name, which Qt matches against nothing and resolves to whatever the
  font database offers first, a serif face on a stock Linux install.
- Inline math is no longer cut off or blurred. Equation bitmaps were exactly
  as wide as the formula's advance, so glyphs that paint outside it lost
  their ends (an italic `f` lost both its hook and its tail), and they were
  drawn at whatever sub-pixel offset the line's text advances added up to,
  which filtered them across neighbouring pixels. The renderer now leaves a
  transparent side margin, and the overlay places each image on a whole
  device pixel at its bitmap's own size.

[unreleased]: https://github.com/kvit-s/kvit-notes/compare/v2.0.0-rc1...HEAD
[2.0.0-rc1]: https://github.com/kvit-s/kvit-notes/compare/v1.0.0...v2.0.0-rc1
[1.0.0]: https://github.com/kvit-s/kvit-notes/releases/tag/v1.0.0
