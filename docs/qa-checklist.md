# Test pass for the Kvit Notes downloads

A release of Kvit Notes 2 is done only after a person has tried its
downloads on Windows, macOS and Linux and recorded the result. This list is
that test pass. It covers the five downloads the README offers: the Windows
installer and portable zip, the macOS disk image, and the Linux AppImage and
tar.gz. For each one the tester installs or unpacks it, gets past the
warnings an unsigned program meets, starts it on an empty notes folder, and
then tries each feature the README lists. Two short parts follow: one on a
Linux desktop running Wayland, and one with a large note. A table at the end
records the run.

Every expectation below was checked against the program's source (`app/`,
`editor/`, `cmd/kvit-notes/`) on 2026-12-03, at commit `c70ae49`. Where the
code does something a tester might not expect, the step says so, so that a
surprise is recorded as what it is.

## How to use this list

**Order on each platform.** Do "Before you start" once per machine. Then
take the platform's first download (the Windows installer, the macOS disk
image, the Linux AppImage), do its install steps, and run the feature pass
(F-1 to F-14) with it. Then do the short section for the platform's second
download (the Windows zip, the Linux tar.gz), which runs the same program
file in another layout. The Wayland part is done once, on Linux. The
large-note part is done once per platform.

**Time.** The install steps and the feature pass take about 13 minutes, and
the second download about 2, so a platform takes at most 15 minutes. The
Wayland part and the large-note part take about 5 minutes each.

**Steps a script already checks.** Three scripts try the downloads
automatically: `packaging/windows/test-windows.ps1`,
`packaging/macos/test-macos.sh` and `packaging/linux/test-linux.sh`. The
release workflow (`.github/workflows/release.yml`) runs them on GitHub's
machines, in its `windows`, `macos` and `linux` jobs, against the same
files it publishes. A step marked **Scripted** is one of these checks. When
the workflow run that built the downloads passed, skip the step and write
"scripted" in the record with the run's address. When there is no passed
run, do the step by hand; each one says how.

**Keys.** Keys are written as on Windows and Linux. On macOS, Ctrl is Cmd
and Alt is Option, except where a step says otherwise.

**Results.** Each step says what to do, then what should be seen after
"Expect". Write one of: **pass**; **fail**, with what was seen instead;
**scripted**; or **n/a**, with the reason. Judge against the expectation as
written: several steps check a detail that is easy to miss.

**No real notes.** Use only the notes these steps make. Pictures taken for
the record, and the screenshots step F-3 asks for, must show only the test
notes.

## Before you start (once per machine, about 3 minutes)

**P-1. A clean start.** Kvit Notes with no folder named opens the folder it
had open last, and on its first start it copies the settings of a Kvit
Notes 1.x installation, including the folders that one had open. So that
the first start opens an empty folder, use a user account that has never
run Kvit Notes. Where that is not possible, rename these out of the way
until the pass is over:

| | Settings of this version | Settings of Kvit Notes 1.x, copied on the first start | The folder opened when none is known |
|---|---|---|---|
| Windows | `%APPDATA%\kvit-notes\` | `%LOCALAPPDATA%\Kvit\Kvit Notes\settings.json` | `Documents\Kvit` (Documents may be in OneDrive) |
| macOS | `~/Library/Application Support/kvit-notes/` | `~/Library/Preferences/Kvit/Kvit Notes/settings.json` | `~/Documents/Kvit` |
| Linux | `~/.config/kvit-notes/` | `~/.config/Kvit/Kvit Notes/settings.json` | `Kvit` in the Documents folder (`XDG_DOCUMENTS_DIR`, else `~/Documents`) |

*Expect:* none of the three exists for the account.

**P-2. The downloads and their checksums.** Download the platform's files
and `SHA256SUMS.txt` from the release page into one folder, and compare:

- Windows (PowerShell): `Get-FileHash .\Kvit_Notes-* | Format-List`
- macOS: `shasum -a 256 Kvit_Notes-*`
- Linux: `sha256sum -c SHA256SUMS.txt --ignore-missing`

*Expect:* each file's SHA-256 is the one `SHA256SUMS.txt` gives for it (on
Linux, "OK" after each name). Write the first 12 characters of each in the
record.

**P-3. A sample note file.** Make a folder `kvit-qa` in your home folder,
outside the notes folder, and in it a text file `Sample.md` holding these
three lines:

```markdown
# Sample note

A note file for the Kvit Notes test pass, with a formula $a^2 + b^2 = c^2$.
```

*Expect:* the file is saved as `Sample.md`, not `Sample.md.txt` (on
Windows, turn on File name extensions in Explorer's View menu to see).

## Windows installer (about 3 minutes, then the feature pass)

**WI-1. The unsigned warning.** Start `Kvit_Notes-<version>-setup.exe`.
*Expect:* Windows may show "Windows protected your PC". **More info**, then
**Run anyway**, starts the installer. With Smart App Control on, Windows
blocks it without offering **Run anyway**; record that and stop this
download.

**WI-2. The installer's pages.** If asked how to install, choose **Install
for me only**. Keep the default folder and the defaults on the tasks page,
then install. *Expect:* no administrator prompt. The default folder is
`%LOCALAPPDATA%\Programs\Kvit Notes`. The tasks page offers "Create a
desktop shortcut" (off) and, under "File associations:", "Open .md files
with Kvit Notes" (on). The last page offers to launch Kvit Notes, ticked.

**WI-3. Scripted** (`test-windows.ps1`, with a test copy of the installer
under another name). The installed files, the Start-menu shortcut and the
`.md` association. *By hand:* the install folder holds `kvit-notes.exe`,
`kvitmath.dll`, `math-res\` and `licenses\`; the Start menu has a "Kvit
Notes" folder with "Kvit Notes" and "Uninstall Kvit Notes".

**WI-4. First start.** Click **Finish** with the launch box ticked.
*Expect:* one window, titled "Kvit — Kvit Notes", showing the Welcome note.
Step F-1 checks what it shows. `Documents\Kvit` now exists.

**WI-5. Version.** In PowerShell:
`& "$env:LOCALAPPDATA\Programs\Kvit Notes\kvit-notes.exe" --version | Out-Host`.
*Expect:* `kvit-notes <version>`, such as `kvit-notes 2.0.0-rc1`, and no
second window.

**WI-6. Scripted** (`test-windows.ps1`). The math library loads from the
install folder. *By hand:* the same command with `--math-selftest` instead
of `--version`. *Expect:* `math-lib:` names `kvitmath.dll` in the install
folder, and the last line starts `selftest: OK`.

Now run the feature pass, F-1 to F-14, then come back for WI-7.

**WI-7. Scripted** (`test-windows.ps1`). Uninstalling removes the program
folder, the Start-menu folder and the association keys. Do not uninstall
yet if the zip is next: WZ-3 uses the settings and notes this run made.

## Windows zip (about 2 minutes, after the installer's pass)

**WZ-1. Scripted** (`test-windows.ps1`). The zip holds one folder,
`Kvit_Notes-<version>-windows-x64`, with `kvit-notes.exe` in it, and the
program starts from it and draws its window. *By hand:* in Explorer,
right-click the zip, **Extract All…**, and look inside.

**WZ-2. The unsigned warning.** Quit the installed copy first (its tray
icon, **Quit**): a copy started while another runs hands its request to the
running one and exits, so the zip's program would never be seen. Then start
`kvit-notes.exe` from the extracted folder. *Expect:* "Windows protected
your PC" may appear again, since Explorer marks the extracted files as
downloaded; **More info**, **Run anyway**.

**WZ-3. Start.** *Expect:* the window opens `Documents\Kvit` again, with the
theme and the notes from the feature pass: the program found the folder in
the settings the installed copy wrote. The note "QA test" shows its
formulas typeset rather than as TeX source.

**WZ-4. Version.** In PowerShell, in the extracted folder:
`.\kvit-notes.exe --version | Out-Host`. *Expect:* the same version as WI-5.

**WZ-5. Scripted** (`test-windows.ps1`). The math self-test passes with the
zip folder's own `kvitmath.dll`. *By hand:* as WI-6, with `.\kvit-notes.exe`.

**WZ-6. Tray and quit.** *Expect:* the tray icon is there, as in F-14. Its
**Quit** closes the window and removes the icon. Then uninstall the
installed copy (Settings, Apps, Installed apps, Kvit Notes, Uninstall) and
delete the extracted folder.

## macOS disk image (about 3 minutes, then the feature pass)

**MD-1. The disk image.** Open `Kvit_Notes-<version>-macos-universal.dmg`
and drag `kvit-notes` onto the Applications link beside it. **Scripted**
(`test-macos.sh`): the image holds `kvit-notes.app` and a link to
Applications; only the drag is left to do by hand.

**MD-2. The unsigned warning.** Open `kvit-notes` from Applications.
*Expect:* if the workflow log of `test-macos.sh` says "signed by: Developer
ID Application: …" and the image was notarised, it opens with at most
macOS's question about a downloaded app. Otherwise, as the README
describes: on macOS 15 and later, "could not verify that 'kvit-notes' is
free of malware", **Done**, then System Settings, Privacy & Security,
**Open Anyway**, confirmed with your password; on macOS 13 and 14,
Control-click, **Open**, **Open**. If it says the app is damaged,
`xattr -dr com.apple.quarantine /Applications/kvit-notes.app` and open it
again. Record which of these you met.

**MD-3. First start.** *Expect:* macOS may ask whether kvit-notes may
access files in your Documents folder; **Allow**. Then one window, titled
"Kvit — Kvit Notes", showing the Welcome note (step F-1), and the app's icon
in the Dock. `~/Documents/Kvit` now exists.

**MD-4. The menu bar.** Look at the menu bar at the top of the screen while
the window is in front, and open its menus. *Expect:* a "Kvit Notes" menu
holding About Kvit Notes (greyed out), Settings… (Cmd+,), Services, Hide
Kvit Notes (Cmd+H), Hide Others, Show All and Quit (Cmd+Q); File, from
Open File… to Keyboard shortcuts…, without Settings…; Edit, with Undo,
Redo, Cut, Copy, Paste and Select All; View, from Sidebar to Focus editor;
and Window, with Minimize and Zoom. The window's toolbar has no File or
View button, since those menus are in the menu bar. Settings… opens the Settings dialog
over the window; Cmd+H hides the app, and clicking its Dock icon shows it
again. In a note, select a word and choose Edit, Copy, then Edit, Paste
elsewhere: the word is pasted.

**MD-5. Version.** In Terminal:
`/Applications/kvit-notes.app/Contents/MacOS/kvit-notes --version`.
*Expect:* `kvit-notes <version>`.

**MD-6. Scripted** (`test-macos.sh`). The app's signature checks out
(`codesign --verify --deep --strict`), and the math self-test passes with
the app's own library, on Apple silicon and, through Rosetta, as Intel.
*By hand:* the command of MD-5 with `--math-selftest`. *Expect:* `math-lib:`
inside `kvit-notes.app/Contents/Frameworks/`, and `selftest: OK`.

Now run the feature pass, F-1 to F-14, then MD-7.

**MD-7. Quitting with Cmd+Q.** Start the app again, type a word into a
note, and press Cmd+Q at once. *Expect:* the window closes and the app
quits, leaving no icon in the menu bar and no `kvit-notes` process; started
again, the note has the word.

## Linux AppImage (about 3 minutes, then the feature pass)

**LA-1. Start.** `chmod +x Kvit_Notes-<version>-x86_64.AppImage`, then
start it by double-clicking it in the file manager, or with
`./Kvit_Notes-<version>-x86_64.AppImage`. *Expect:* one window, titled
"Kvit — Kvit Notes", showing the Welcome note (step F-1). It starts
without `libfuse2` installed, since its runtime does not use it. The `Kvit`
folder in your Documents folder now exists.
The AppImage adds no launcher to the desktop's menu, so opening `.md` files
from the file manager is not part of this download.

**LA-2. Scripted** (`test-linux.sh`). The AppImage starts as users start it
and draws its window; its mounted image holds the math library and its
resources; the math self-test passes inside it. *By hand:*
`./Kvit_Notes-<version>-x86_64.AppImage --math-selftest`. *Expect:*
`math-lib:` inside the image's mount, under `/tmp`, and `selftest: OK`.

**LA-3. Version.** `./Kvit_Notes-<version>-x86_64.AppImage --version`.
*Expect:* `kvit-notes <version>`.

Now run the feature pass, F-1 to F-14.

## Linux tar.gz (about 2 minutes, after the AppImage's pass)

**LT-1. Scripted** (`test-linux.sh`). The archive unpacks to one folder,
`Kvit_Notes-<version>-linux-x86_64`, whose `bin/kvit-notes` starts and draws
its window, and whose math self-test passes with its own `lib/` and
`share/`. *By hand:* `tar -xzf Kvit_Notes-<version>-linux-x86_64.tar.gz`,
then `Kvit_Notes-<version>-linux-x86_64/bin/kvit-notes --math-selftest`.

**LT-2. Start.** Quit the AppImage first (tray icon **Quit**, or close its
window): a copy started while another runs hands its request to the running
one and exits. Then run `Kvit_Notes-<version>-linux-x86_64/bin/kvit-notes`.
*Expect:* the window opens the `Kvit` folder again, with the theme and notes
from the feature pass. The note "QA test" shows its formulas typeset
rather than as TeX source.

**LT-3. Version and quit.** `bin/kvit-notes --version` prints the same
version as LA-3. The tray icon's **Quit**, or closing the window, ends the
program.

## Feature pass (once per platform, about 10 minutes)

Run these in order, in the window the first start opened. Each builds on
the one before.

**F-1. The first window.** *Expect:*

- Across the top, a toolbar: File, View (on macOS these two are in the
  menu bar instead), Back and Forward arrows, a "Block type" list, the
  format buttons (B, I, U, S, `<>`, H, x², x₂, Link, A), three alignment
  buttons, and Insert.
- At the left, the sidebar: "Notes", a "Search all notes" field, then "All
  Notes", "★ Favorites", "Folders" and "Trash". Next to it the note list,
  headed "All Notes", holding one note, "Welcome".
- The Welcome note, drawn rather than shown as Markdown: the heading
  "Welcome to Kvit Notes", "brown" in bold and "seven" in italic with no
  stars around them, a bulleted list, two to-dos with the second ticked, a
  quotation, a code block that keeps its indentation, a divider, and a last
  line showing highlighted, struck-through and underlined text and a link.
- Clicking into the word "brown" shows `**` on both sides of it; clicking
  elsewhere hides them again.
- At the bottom, a status line: "Saved", the caret's block, line and column,
  "Welcome.md", and the counts of blocks, characters and words.
- In the notes folder: `Welcome.md` and a folder `.kvit` holding
  `collection.json` and `vault.lock`.

**F-2. A new note, saving, and block types.** Press Ctrl+P, type `QA test`,
press Enter. In the new note, type `# ` and a title, Enter, then a line of
text and Enter. Then type `/` on the empty line and choose from the menu,
in turn:

- **To-do**: type a task, then Enter twice (Enter on the empty item ends
  the list).
- **Code**: click "plain text ▾" at the top left of the code panel, choose
  **Go**, click into the panel, type `func main() { return }`, then
  Ctrl+Enter. In a code block with a line longer than its panel, press
  **Wrap** left of **Copy**, then press the same place again.
- **Table**: Enter takes a 3 by 3 grid; click a cell, type, then
  Ctrl+Enter.
- **Callout**: type a line, then Enter.

*Expect:* "QA test" appears at the top of the note list. `# ` turns the
line into a heading as it is typed. The `/` menu filters as letters follow
the slash. The Go code is coloured by syntax. Wrap wraps the long line inside
the panel, takes the scrollbar away and reads "Unwrap"; the second press
brings both back, and neither makes the status line say "Unsaved". The table
is a 3 by 3 grid whose cells take typing. The callout is a tinted panel with
a symbol.
Ctrl+Enter leaves the code block and the table for a new paragraph under
them. While typing, the status line says "Unsaved", and about 2 seconds
after typing stops, "Saved · just now"; `QA test.md` is in the notes
folder.

**F-3. Pictures.** Take a screenshot of only the Kvit Notes window to the
clipboard (Windows: Win+Shift+S, Window mode; macOS: Cmd+Ctrl+Shift+4,
Space, click the window; GNOME: Print Screen, Window, capture). Paste it
with Ctrl+V into an empty paragraph of "QA test". Then drag a picture file
(the same screenshot saved as a file: Windows 11 and GNOME save one in
Pictures\Screenshots; on macOS take it again with Cmd+Shift+4) from the
file manager onto the note. *Expect:* each picture is drawn in the note
where it went. The notes folder has an `assets` folder holding a copy of
each, named after the note and the time, such as
`qa-test-20261203-141503.png`, and the note's Markdown points there.

**F-4. Wiki links.** In "QA test", type `[[Wel`. *Expect:* a list under the
caret offers "Welcome"; Enter puts in `[[Welcome]]`. Ctrl+click the link
(Cmd+click on macOS). *Expect:* the Welcome note opens. Press Ctrl+Shift+B.
*Expect:* the backlinks pane opens and lists "QA test". Click the toolbar's
Back arrow to return to "QA test", type `[[New idea]]` and Ctrl+click it.
*Expect:* a note "New idea" is made and opened.

**F-5. Find, replace, and search across notes.** Open "Welcome". Press
Ctrl+H (on macOS Cmd+Option+F, since Cmd+H hides the app there), find
`seven`, replace with `eight`, press **Replace**. *Expect:* the find bar at
the top right of the note shows a replace row, counts the matches ("1 of
1"), and the word changes. Escape closes the bar. Type `quick` in "Search
all notes".
*Expect:* the note list becomes the results: each note found, with the
lines holding the text and the text in bold. Clicking a line opens that
note with the caret at the place. Clear the field.

**F-6. Math.** In "QA test", on a new line, type `Area $`. *Expect:* `$$`
appears with the caret between the two. Type `\fr`. *Expect:* the math
command menu opens and offers `\frac`. Press Enter, type `a`, Tab, `b`, and
click elsewhere. *Expect:* a typeset fraction a over b, sitting on the
line's baseline. Then on a new line choose **Math** from the `/` menu, type
`\int_0^1 x^2 \, dx = \frac{1}{3}` and press Ctrl+Enter (Cmd+Enter on
macOS). *Expect:* while typing, the equation is typeset in a panel under the
TeX and the hint reads "Ctrl+Enter: new block" ("Cmd+Enter" on macOS);
after leaving, the equation is drawn centred. Formulas shown as TeX source
mean the math library did not load: record it as a fail.

**F-7. Mermaid diagram.** Choose **Mermaid Diagram** from the `/` menu and
press Ctrl+Enter. *Expect:* a drawing: "Start", a diamond "Decision", and
"Done", with "yes" and "no" on the two arrows. Drag the "Done" box to a
clear spot. *Expect:* it follows the pointer on a grid. Click the empty
part of the drawing to show the source. *Expect:* a new last line starting
`%% mermaid-flow:pos` lists each node's place, and Ctrl+Z undoes the move in
one step. Press Ctrl+Enter to leave the block for a new paragraph.

**F-8. Task board and collection query.** Choose **Task Board** from the `/`
menu and press Ctrl+Enter. *Expect:* three columns, "To do", "In progress"
and "Done". Click **+ Add card** under "To do", type `Write the record`,
press Enter, then drag the card into "Done". *Expect:* the card follows the
pointer and lands in "Done". Click the empty paragraph under the board,
choose **Collection Query** from the `/` menu, and press Ctrl+Enter. *Expect:* a table of the vault's notes with the columns title
and modified, the most recently changed first. Clicking a row opens that
note.

**F-9. Menus, settings and templates.** Press Alt+F (on macOS, click
**File** in the menu bar). *Expect:* the File menu opens, from Open File… to Keyboard
shortcuts…. Open **View**, **Theme**, **Dark**. *Expect:* the whole window
turns dark. Open **File**, **Settings…**. *Expect:* the tabs "Appearance",
"Typography", "General" and "This vault". "General" starts with "System
tray" only while the tray icon is shown (on stock GNOME it has none), then
"Auto-save", "Remote content" and "Updates". In "General", set **Auto-save
after** to 60 seconds, for F-12, and close.
Open **File**, **New from template**, **Meeting Notes**. *Expect:* a note
"Meeting Notes" with today's date and time filled in and the tag
`#meeting`; the notes folder has `.kvit/templates` with three templates.

**F-10. Export and import.** In "QA test", **File**, **Export…**, format
**HTML (.html)**, **This note**, **Choose destination…**, and save into
`kvit-qa`. Open the file in a browser. Export again as **PDF (.pdf)** and
open it. *Expect:* the HTML is one file, in the window's colours, with the
headings, the coloured code, the table, the task board and the pictures
(held inside the file). Its math and its diagram are drawn by MathJax and
mermaid.js, which the page loads from `cdn.jsdelivr.net`: with the browser
online they show typeset and drawn, and offline as TeX and diagram source.
The PDF has A4 pages in the light theme, whatever the window's theme, with
text and code that can be selected. Then **File**, **Import…**, **Choose
files**, pick `kvit-qa/Sample.md`, and press **Import**. *Expect:* the
question "Import 1 file into the top level?" before that, and "Sample" in the
note list after it.

**F-11. Earlier versions, trash and lock.** Open "Welcome" and click the
clock button at the top right of the note ("Earlier versions of this
note"). *Expect:* a dialog listing one version from today, whose preview
still says "seven"; close it with Cancel. Right-click "New idea" in the
note list, **Move to trash**, confirm. *Expect:* it leaves the list and
"Trash" counts 1. Click "Trash", right-click the note, **Put back**.
*Expect:* the status line says "Put back as New idea.md" and the note is
listed again. Open `.kvit/vault.lock` in a text editor. *Expect:* one line
naming "Kvit Notes", this computer and a process number.

**F-12. Forced stop, recovery, and settings kept.** In "QA test", type a
new line `Unsaved line`, wait 2 seconds, and end the program by force:
Windows, `Stop-Process -Name kvit-notes -Force` in PowerShell; macOS,
`pkill -9 -x kvit-notes`; Linux, `pkill -9 -x kvit-notes`. Start the
program again as you did first. *Expect:* the same folder and the
dark theme. Above the note list, "Recovered unsaved changes: QA test" with
**Restore**; Restore brings `Unsaved line` back. Set **Auto-save after**
back to 2 seconds.

**F-13. Opening a note file, and one running copy.** With the program
running, open `kvit-qa/Sample.md`:

- Windows installer: in Explorer, right-click `Sample.md`, **Open with**,
  **Kvit Notes**.
- macOS: in Finder, right-click `Sample.md`, **Open With**, **kvit-notes**.
- Linux AppImage: `./Kvit_Notes-<version>-x86_64.AppImage ~/kvit-qa/Sample.md`.

*Expect:* a second window, "Sample.md — Kvit Notes", with the note and its
formula typeset; its toolbar has File but no View (on macOS, no File
either: the menu bar has File and no View), and it has no sidebar or note
list. Type a word and wait. *Expect:* the status line says
"Unsaved", then "Saved" about 2 seconds after the typing began, and the
file has the word. Change a line of `Sample.md` in a text editor (Notepad,
TextEdit, gedit) and save it there, then type a word in Kvit Notes.
*Expect:* about 2 seconds later a notice over the note, "This file was
changed by another program.", the status line "Not saved: …", and the
text editor's change still in the file. Press **Load the other version**.
*Expect:* the note shows the text editor's change. Type another word and
close the window at once. *Expect:* the window closes without asking, and
the file has that word. Then start the program again
from the Start menu, Applications or the AppImage. *Expect:* no second
copy: the open vault window comes to the front (Windows may flash its
taskbar button instead).

**F-14. Tray icon and quick capture.** *Expect:* the Kvit Notes icon in the
notification area (Windows: it may be in the overflow under the ^ arrow),
the menu bar (macOS), or the panel (KDE, and Ubuntu's GNOME, which has the
AppIndicator extension on; stock GNOME has no tray, so write n/a). Hovering
shows "Kvit Notes". Its menu holds **New Note**, **Quick Capture…**, **Show
Kvit** and **Quit**. Choose **Quick Capture…**, type `Captured idea`, press
Ctrl+Enter. *Expect:* the small window closes and a note "Captured idea"
appears in the list. Choose **Quit**. *Expect:* the window closes, the icon
goes, and no `kvit-notes` process is left.

## A Wayland desktop session (Linux, once, about 5 minutes)

Run on a Linux desktop that logs into Wayland, such as Ubuntu 24.04 with
GNOME or a KDE Plasma 6 desktop, with the AppImage, after its feature pass.
The program draws through X11 only (unison's Linux code has no Wayland
part), so under Wayland it runs through XWayland, the desktop's X11 server.
These steps check the places where that shows.

**WL-1. The session.** `echo $XDG_SESSION_TYPE`. *Expect:* `wayland`. Write
the distribution, desktop and their versions in the record.

**WL-2. XWayland.** With the program running:
`xwininfo -root -tree | grep "Kvit Notes"` (from the `x11-utils` package).
*Expect:* the window is listed, which shows it is an X11 window under
XWayland.

**WL-3. Scaling.** In the desktop's display settings, set the scale to 125%
or 150% (fractional scaling), then back. *Expect:* the window keeps its
layout and its text stays readable. Record whether the text looks sharp or
soft: the desktop scales X11 windows itself at fractional scales, and that
can soften text.

**WL-4. Clipboard both ways.** Copy a paragraph from Kvit Notes and paste it
into a program that runs natively under Wayland (GNOME Text Editor, Kate).
Copy a line there and paste it into Kvit Notes. Paste a screenshot taken
with the desktop's tool. *Expect:* the text arrives both ways, and the
screenshot arrives as a picture, as in F-3.

**WL-5. Dragging in.** Drag a picture file from the desktop's file manager
onto a note. *Expect:* it lands as a picture, as in F-3.

**WL-6. File chooser.** **File**, **Open Folder…**, then Cancel. *Expect:*
a folder chooser in front of the window: zenity's in GNOME, kdialog's in
KDE, or with neither installed, one drawn by the program. Cancel returns to
the window with nothing changed.

**WL-7. Dark style.** **View**, **Theme**, **System**; then switch the
desktop between its light and dark style. *Expect:* the window follows the
desktop within a moment.

## A large note (once per platform, about 5 minutes)

**LN-1. Make the note.** Make a folder `kvit-qa-large` in your home folder
and write into it a note of 2,000 sections, 0.9 MB and 12,262 blocks
(headings, paragraphs with inline formulas, lists, code, a table every 10
sections, a display equation every 50 and a Mermaid diagram every 100).
Both commands below write the same bytes: SHA-256 `f43175dc84933fae…`.

On macOS or Linux, in Terminal:

```sh
mkdir -p ~/kvit-qa-large && cd ~/kvit-qa-large && bash <<'EOF'
n=2000
{
printf '# Large note\n\nA note made for the large-note check: %s sections.\n' "$n"
for ((i = 1; i <= n; i++)); do
  printf '\n## Section %d\n\n' "$i"
  printf 'Paragraph %d: the quick brown fox jumps over the lazy dog, with **bold %d**, *italic*, `code %d`, a link to [[Welcome]] and the formula $x_{%d}^2 + y$ in one line of plain prose that wraps across the width of the column, followed by a second sentence so the paragraph runs to two or three lines.\n\n' "$i" "$i" "$i" "$i"
  printf -- '- first item of section %d\n- second item with ==highlight==\n- [ ] task %d\n\n' "$i" "$i"
  printf '```go\nfunc section%d() int { return %d }\n```\n' "$i" "$i"
  if ((i % 10 == 0)); then printf '\n| Name | Value |\n| --- | --- |\n| row %d | %d |\n' "$i" $((i * 2)); fi
  if ((i % 50 == 0)); then printf '\n$$\n\\sum_{k=1}^{%d} k = \\frac{%d \\cdot %d}{2}\n$$\n' "$i" "$i" $((i + 1)); fi
  if ((i % 100 == 0)); then printf '\n```mermaid\nflowchart LR\n  A%d[Start] --> B%d[End]\n```\n' "$i" "$i"; fi
done
} > "Large note.md"
EOF
```

On Windows, in PowerShell:

```powershell
New-Item -ItemType Directory -Force "$HOME\kvit-qa-large" | Out-Null
$n = 2000
$sb = [System.Text.StringBuilder]::new()
[void]$sb.Append("# Large note`n`nA note made for the large-note check: $n sections.`n")
for ($i = 1; $i -le $n; $i++) {
  [void]$sb.Append("`n## Section $i`n`n")
  [void]$sb.Append("Paragraph ${i}: the quick brown fox jumps over the lazy dog, with **bold $i**, *italic*, ``code $i``, a link to [[Welcome]] and the formula `$x_{$i}^2 + y`$ in one line of plain prose that wraps across the width of the column, followed by a second sentence so the paragraph runs to two or three lines.`n`n")
  [void]$sb.Append("- first item of section $i`n- second item with ==highlight==`n- [ ] task $i`n`n")
  [void]$sb.Append("``````go`nfunc section$i() int { return $i }`n```````n")
  if ($i % 10 -eq 0) { [void]$sb.Append("`n| Name | Value |`n| --- | --- |`n| row $i | $($i * 2) |`n") }
  if ($i % 50 -eq 0) { [void]$sb.Append("`n`$`$`n\sum_{k=1}^{$i} k = \frac{$i \cdot $($i + 1)}{2}`n`$`$`n") }
  if ($i % 100 -eq 0) { [void]$sb.Append("`n``````mermaid`nflowchart LR`n  A$i[Start] --> B$i[End]`n```````n") }
}
[IO.File]::WriteAllText("$HOME\kvit-qa-large\Large note.md", $sb.ToString())
```

*Expect:* `kvit-qa-large/Large note.md`, 905,645 bytes.

**LN-2. Time to the first drawing.** Quit Kvit Notes (tray **Quit**). Then
start it on the folder with `--close-after`, which prints how long the
window took to draw first, with the note open, and closes the window after
the time given:

- Windows: `& "$env:LOCALAPPDATA\Programs\Kvit Notes\kvit-notes.exe" --close-after 20s "$HOME\kvit-qa-large" | Out-Host`
- macOS: `/Applications/kvit-notes.app/Contents/MacOS/kvit-notes --close-after 20s ~/kvit-qa-large`
- Linux: `./Kvit_Notes-<version>-x86_64.AppImage --close-after 20s ~/kvit-qa-large`

*Expect:* `first frame after N ms, 1 notes`. Record N, and run the same
command on `Documents/Kvit` to record the time for the small vault. No limit
has been set; the numbers are for comparing runs and platforms. On the
development machine (Linux, a build without the math library, so with
formulas left as TeX) they were 3,690 ms for this note and 1,514 ms for a
new vault.

**LN-3. Scrolling and typing.** Start the program on the folder normally
(the same command without `--close-after 20s`). Scroll with the wheel for a
few seconds; drag the scroll bar to the end and back. Press Ctrl+F, type
`Paragraph 1500:`, press Enter, then Escape, and type a sentence at the
caret. *Expect:* the view follows the wheel and the scroll bar, and the
formulas, tables and diagrams are drawn as they come into view. The find
bar says "1 of 1" and jumps to section 1500. Each typed character appears as it is
typed. "Saved" follows about 2 seconds after the typing stops. Record any
pause you can see, and where.

**LN-4. Memory.** *Expect:* a number to record: the memory the
`kvit-notes` process uses (Windows: Task Manager, Details, Memory; macOS:
Activity Monitor, Memory; Linux: `ps -o rss= -C kvit-notes`, in KB). Then
**File**, **Open Folder…**, choose the `Kvit` folder in Documents again, so
the next start does not open the large note, and delete `kvit-qa-large`.

## Record of a run

Copy this table for each release candidate and fill one column for each
download tried. A cell holds pass, fail and what was seen, scripted and the
workflow run's address, or n/a and why; "—" marks a step that does not
apply to that download. The feature pass and the large note are recorded
in the column of the download they were run with.

| Step | Windows installer | Windows zip | macOS disk image | Linux AppImage | Linux tar.gz |
|---|---|---|---|---|---|
| Download file name | | | | | |
| SHA-256, first 12 characters | | | | | |
| System and version | | | | | |
| Computer | | | | | |
| Who | | | | | |
| Day | | | | | |
| P-1 A clean start | | | | | |
| P-2 Checksum | | | | | |
| P-3 Sample note file | | | | | |
| WI-1 Unsigned warning | | — | — | — | — |
| WI-2 Installer pages | | — | — | — | — |
| WI-3 Files, shortcut, association (scripted) | | — | — | — | — |
| WI-4 First start | | — | — | — | — |
| WI-5 Version | | — | — | — | — |
| WI-6 Math self-test (scripted) | | — | — | — | — |
| WI-7 Uninstall (scripted) | | — | — | — | — |
| WZ-1 Unzip and start (scripted) | — | | — | — | — |
| WZ-2 Unsigned warning | — | | — | — | — |
| WZ-3 Start | — | | — | — | — |
| WZ-4 Version | — | | — | — | — |
| WZ-5 Math self-test (scripted) | — | | — | — | — |
| WZ-6 Tray and quit | — | | — | — | — |
| MD-1 Disk image | — | — | | — | — |
| MD-2 Unsigned warning | — | — | | — | — |
| MD-3 First start | — | — | | — | — |
| MD-4 Menu bar | — | — | | — | — |
| MD-5 Version | — | — | | — | — |
| MD-6 Signature and math self-test (scripted) | — | — | | — | — |
| MD-7 Cmd+Q | — | — | | — | — |
| LA-1 Start | — | — | — | | — |
| LA-2 Image and math self-test (scripted) | — | — | — | | — |
| LA-3 Version | — | — | — | | — |
| LT-1 Unpack, start, math self-test (scripted) | — | — | — | — | |
| LT-2 Start | — | — | — | — | |
| LT-3 Version and quit | — | — | — | — | |
| F-1 The first window | | — | | | — |
| F-2 New note, saving, block types | | — | | | — |
| F-3 Pictures | | — | | | — |
| F-4 Wiki links | | — | | | — |
| F-5 Find, replace, search | | — | | | — |
| F-6 Math | | — | | | — |
| F-7 Mermaid diagram | | — | | | — |
| F-8 Task board and query | | — | | | — |
| F-9 Menus, settings, templates | | — | | | — |
| F-10 Export and import | | — | | | — |
| F-11 Earlier versions, trash, lock | | — | | | — |
| F-12 Forced stop and recovery | | — | | | — |
| F-13 Note file and one running copy | | — | | | — |
| F-14 Tray and quick capture | | — | | | — |
| WL-1 Session (distribution, desktop, versions) | — | — | — | | — |
| WL-2 XWayland | — | — | — | | — |
| WL-3 Scaling | — | — | — | | — |
| WL-4 Clipboard | — | — | — | | — |
| WL-5 Dragging in | — | — | — | | — |
| WL-6 File chooser | — | — | — | | — |
| WL-7 Dark style | — | — | — | | — |
| LN-1 Large note made | | — | | | — |
| LN-2 First drawing, large note and new vault (ms) | | — | | | — |
| LN-3 Scrolling and typing | | — | | | — |
| LN-4 Memory | | — | | | — |
