# Request to Kvit Works: never commit untracked files to main without the person choosing them

This request comes from Kvit Notes (`/home/sk/kvit-notes`,
`github.com/kvit-s/kvit-notes`), a public repository Kvit Works manages
with tracks.

## What happened

On 2026-10-22 the form that starts a new track made commit `69abc1c`
("Save work on main before starting copy-feedback") in kvit-notes. The
project folder had a `planning/` folder of private working notes that git
had never tracked and, by a mistake in kvit-notes' own `.gitignore`, no
longer ignored. The form listed those files under "Uncommitted files",
with "Commit them to main first" selected and every file ticked, and
starting the track committed them to main. They were then pushed to the
public GitHub repository, and removing them now needs a history rewrite.

Kvit Works' report `docs/reports/kvit-notes-history-rewrite.md`, section
4, describes the form's behaviour with the file and line of each part
(`starttrackdialog.go:180-184` and `:461` at commit `92012975`, and still
so at `35ea5dd6`).

## What is asked

Change the New track form so that a file git has never tracked is
committed to main only when the person ticks it:

- list untracked files unticked by default, apart from the changed files
  git already tracks, which stay ticked as now;
- make it clear in the list which files git has never tracked, so a
  person can tell them from changed files;
- keep everything else the form does unchanged.

If the form has a reason to tick untracked files that this would break,
say so in the reply rather than working around it.

Add a test that starts from a project folder with one changed tracked
file and one untracked file and checks that only the tracked file is
committed to main when the person changes nothing in the form.

## Where to answer

Answer in the track's reply: what changed, in which files, and what the
test showed.
