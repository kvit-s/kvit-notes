# Kvit Notes

Kvit Notes, a Markdown block editor for the desktop, built on the unison
toolkit and kvit-ui, the Kvit component library. Kvit Notes opens a vault, a
folder of Markdown notes, in a window with a sidebar, a note list and the
editor.

> **PLACEHOLDER: recording.** A short recording of Kvit Notes in use goes
> here.

## Download 2.0.0-rc1

2.0.0-rc1 is a release candidate, a test version of Kvit Notes 2.0. Every
file is on the
[release page](https://github.com/kvit-s/kvit-notes/releases/tag/v2.0.0-rc1),
where `SHA256SUMS.txt` lists the SHA-256 checksum of each one.

| System | Download | What it is | Tried on |
|---|---|---|---|
| Windows 10 or 11, 64-bit | [Kvit_Notes-2.0.0-rc1-setup.exe](https://github.com/kvit-s/kvit-notes/releases/download/v2.0.0-rc1/Kvit_Notes-2.0.0-rc1-setup.exe) | Installer. Installs for your user only, without administrator rights, and can set Kvit Notes to open `.md` files | Pending: Windows Server 2022 (GitHub) |
| Windows 10 or 11, 64-bit | [Kvit_Notes-2.0.0-rc1-windows-x64.zip](https://github.com/kvit-s/kvit-notes/releases/download/v2.0.0-rc1/Kvit_Notes-2.0.0-rc1-windows-x64.zip) | Portable zip. Unzip it anywhere and run `kvit-notes.exe` | Pending: Windows Server 2022 (GitHub) |
| macOS 13 Ventura or later, Apple silicon or Intel | [Kvit_Notes-2.0.0-rc1-macos-universal.dmg](https://github.com/kvit-s/kvit-notes/releases/download/v2.0.0-rc1/Kvit_Notes-2.0.0-rc1-macos-universal.dmg) | Disk image. Open it and drag the app to Applications | Pending: macOS 15, Apple silicon (GitHub) |
| Linux, x86-64 | [Kvit_Notes-2.0.0-rc1-x86_64.AppImage](https://github.com/kvit-s/kvit-notes/releases/download/v2.0.0-rc1/Kvit_Notes-2.0.0-rc1-x86_64.AppImage) | One file. Make it executable (`chmod +x`) and run it | Pending: Ubuntu 24.04 (GitHub) |
| Linux, x86-64 | [Kvit_Notes-2.0.0-rc1-linux-x86_64.tar.gz](https://github.com/kvit-s/kvit-notes/releases/download/v2.0.0-rc1/Kvit_Notes-2.0.0-rc1-linux-x86_64.tar.gz) | A folder. Unpack it anywhere and run `bin/kvit-notes` | Pending: Ubuntu 24.04 (GitHub) |

> **PLACEHOLDER: "Tried on".** The column names the machine on which the
> release workflow (`.github/workflows/release.yml`) will start each
> download, run its math self-test and, for the installer, install and
> uninstall it. Replace each "Pending" with the result of its first run,
> and add any computer the downloads were tried on by hand. A release is
> done only after a person has tried every download as
> [docs/qa-checklist.md](docs/qa-checklist.md) describes and recorded the
> result in the table at its end.

The Linux downloads need glibc 2.28 or later, libX11 and libGL, which every
desktop Linux has.

### Opening an unsigned build

The 2.0.0-rc1 programs are not signed with a publisher's certificate, so
Windows and macOS warn about them the first time they are opened.

**Windows.** When you start the installer, or `kvit-notes.exe` from the zip,
Windows may show "Windows protected your PC": click **More info**, then
**Run anyway**, and Windows remembers the choice for that file. If Smart App
Control is on, Windows blocks unsigned programs without offering
**Run anyway**.

**macOS 15 Sequoia and later.**

1. Open the disk image and drag `kvit-notes` to Applications.
2. Open it from Applications. macOS says it could not verify that
   "kvit-notes" is free of malware; click **Done**.
3. Open **System Settings → Privacy & Security**. Under **Security** it says
   "kvit-notes" was blocked; click **Open Anyway**, and confirm with
   **Open Anyway** and your password when macOS asks.

**macOS 13 Ventura and 14 Sonoma.** In Applications, Control-click
`kvit-notes`, choose **Open**, then click **Open** in the dialog.

On any macOS version, if it says the app is damaged, remove the download
mark macOS put on it, in Terminal:

```sh
xattr -dr com.apple.quarantine /Applications/kvit-notes.app
```

## How the code was written

> **PLACEHOLDER: how the code was written.**

## What it does

Each note is an ordinary `.md` file, shown rendered, with the Markdown of a
span revealed while the caret is in it; the vault's lock, backups, recovery
journal and trash are kept in its `.kvit` folder. The app follows and
completes wiki links, finds and replaces, searches across notes, and draws
code in colour, pictures, callouts, tables, task boards, collection queries,
Mermaid diagrams (which can also be edited on the drawing) and typeset math,
with a command menu for typing it. It has menus, settings, templates, export
and import, a tray icon and file associations, and packages for Windows,
macOS and Linux (`packaging/README.md` says which of them have been tried).

## Building

It builds with cgo off and cross-compiles to Windows, macOS and Linux.
Building needs Go 1.27.3; with an older Go installed, the `go` line in
`go.mod` makes Go fetch 1.27.3 by itself. Go fetches the kvit-ui repository
from GitHub at the commit `go.mod` names, as it fetches every module. It
needs zig (https://ziglang.org/download/) on the PATH: math is typeset
by MicroTeX, a C++ engine that zig builds as a shared library the program
loads at run time.

```sh
./build.sh --test        # build, check formatting, vet, run the headless tests
./build.sh --win         # start kvit-notes on the Windows desktop (from WSL)
./build.sh --help        # every option
packaging/build-all.sh   # the Windows, macOS and Linux downloads, into dist/
build/kvit-notes folder  # open a folder of notes as a vault
build/kvit-notes note.md # edit one note on its own
```

**Licence:** MPL-2.0.
