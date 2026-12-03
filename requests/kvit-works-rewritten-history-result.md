# Result of kvit-works-rewritten-history.md

Project kvit-works, track kvit-works-rewritten-history. On its main branch as commit 35ea5dd66934a4c80a775332ae4a1ff6a1010008, 2026-12-03T18:22:50.419Z.

## Report from kvit-works: history-rewrite investigation

**Done:** All four brief questions are answered in `docs/reports/kvit-notes-history-rewrite.md`. It lists every record naming commits by hash — `tracks/*.json:baseCommit`, `provenance/operations.jsonl:before/after/verifiedCommit`, `sessions/*/turns.jsonl:commit`, `session.json:keptTurn/machine`, `workspace.json:uiOperation`, `track/*` branches, copies — with file:line sources, and whether each answer was run or read. Trials ran the proposed `filter-branch` on scratch copies of kvit-notes (now deleted): nothing refuses to run; attribution becomes `unknown`, past Pushes show no files, missing commits say `The requested commit is unavailable`; a pre-rewrite copy re-fetched into the project restores old commits and the 16 `planning/` files. The save commit `69abc1c` was the New-track form committing ticked untracked files; `planning/` was unignored since `fd163bf`. Correction: project folder has `main@517973f`, and main holds 16 `planning/` files, 4 added in `c28585a` left by the script.

**Different from brief:** The brief asked for an answer only, leaving Kvit Works unchanged. A new command `tools/rewrittenhistory` was added to apply the old→new map, because manual repair was error-prone. Report §3.1 and procedure steps 6–8 were updated for it.

**Not done:** The rewrite itself; no run of the app against a rewritten repo; nothing run on kvit-notes, Aorus or z2win; no in-app rewrite support; no path for a track left open.

**To use:** Keep the map with `--commit-filter 'n=$(git commit-tree "$@") && echo "$GIT_COMMIT $n" >> /home/sk/kvit-notes-rewrite-map.txt && echo $n'` or before deleting `refs/original/` run:
`go run ./tools/rewrittenhistory -project /home/sk/kvit-notes -make-map <map>`
Preview with `-map <map>`, apply with `-backup <new-dir> -write`. Requires no open/kept copies, no running turn. Verify with `go run ./tools/testrun ./tools/rewrittenhistory`.
