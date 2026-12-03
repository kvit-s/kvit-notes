# Result of kvit-works-untracked-files-unticked.md

Project kvit-works, track kvit-works-untracked-files-unticked. On its main branch as commit a5e215fe39546a26e63758767943d399bea7bc13, 2026-12-03T18:40:01.457Z.

## Untracked files are now opt-in on the New track form

Changed the New track form so a file git has never tracked is committed to main only when the person ticks it. Changed tracked files stay ticked. Untracked files appear unticked with the word `Untracked` beside the checkbox.

**Changed files**

- `views/ui/work.go`: added `MainUncommittedFiles()` returning path plus untracked flag from `git status`; `MainChangedFiles()` now derives paths from it.
- `views/slices/controller.go`: added `UncommittedFile{Path, Untracked}`.
- `views/slices/hello.go`: `Protocol` 54 → 55, because the `controller.MainChangedFiles` answer changed shape. Client and coordinator must update together.
- `views/publish/controller.go`, `ui/model/controller.go`, `ui/window/actions.go`: carry `[]UncommittedFile` through to the form.
- `ui/dialogs/newtrackform.go`: replaced `MainChangedFiles` with `MainUncommittedFiles`; new files default to ticked when tracked, unticked when untracked; re-reads keep boxes as the person left them; untracked rows use `RefKey: worksNewTrackUntracked`.
- `docs/architecture.md`: documents the new rule.

No reason was found to tick untracked files by default: with nothing ticked, Start makes no commit and starts without those files.

**Tests**

- New `TestStartLeavesAnUntrackedFileOutOfMain` in `ui/window/newtrack_test.go`: edited `README.md` plus new `planning/notes.md`, Start untouched. Main's last commit holds only `README.md`, status stays `?? planning/notes.md`, track copy lacks the notes. Restoring the old tick-everything line makes it fail with both files committed.
- New form tests in `ui/dialogs/newtrackform_test.go`: default ticks and label, hand-ticking commits, re-read preserves ticks, only-untracked starts without a commit.
- Updated `TestTheFormsUncommittedBlockAndRefusals` to tick its new file manually; extended `views/publish/controller_test.go`.
- `./build.sh --quick`: 2,726 pass. `./build.sh --test`: 3,842 with one unrelated timeout in `TestAHillClimbIsSetUpOnItsPage`; it passed alone and all 300 window tests passed on rerun.

**Not changed:** Home's Commit main dialog still ticks every file; the phone Commit page was not checked.
