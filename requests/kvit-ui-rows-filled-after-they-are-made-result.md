# Result of kvit-ui-rows-filled-after-they-are-made.md

Project kvit-ui, track rows-filled-later. On its main branch as commit adbb52a2acfe2184802030027874c626d37fa7f3, 2026-12-11T03:19:30.995Z.

## Report: `Row` made empty no longer stacks controls

**Done — shape 1 from the brief.** `Row(ui, gap, children...)` in `layout.go` no longer fixes `Columns: max(1, len(children))` when made; it sets `NewRowLayout(ui, gap)`, which counts children on every size and layout pass. A row made empty and filled later now places controls side by side, centred on one line, identical to a row made with them.

**Test and docs:**
- `layouts_test.go`: new `TestARowFilledLaterKeepsItsChildrenOnOneLine` — row made with 0 and row made with 1 child, both filled to 3, plus middle-child removal; checks exact frames, one-gap spacing, and common centre line.
- `cmd/kvit-ui-gallery/catalog.go` and `agent/skills/kvit-ui/catalog.md`: `KvitLine` description now says `Row` counts children each layout; `NewRowLayout` is its layout for a panel `Row` does not make.
- Checks reported: new test fails on old `Row` with the brief's fault; `./build.sh --test` passes; 1,363 gallery screenshots byte-identical except `KvitLine` text; unchanged Kvit Notes toolbar measured at 22 controls on one line versus second control at `10,32` before.

**Differently:** child removal also fixed — it no longer leaves an empty column and trailing gap. Reason given: nothing relied on a fixed count; `NewRowLayout` already counted.

**Not done:** shapes 2 and 3 — no `uitest` source rule, no run-time `slog.Warn`. No other column-fixing guard added. No main-branch commit hash supplied — change left on track `rows-filled-later-6ae44e` pending push. Kvit Notes full suite not run against it.

**Use:** no change needed. `NewRowLayout(ui, gap)` stays valid on old and new kvit-ui. After moving to the commit with this change, `kvitui.Row(ui, gap)` filled later gives the same layout. Keep `NewRowLayout` only for panels `Row` does not make, e.g. types embedding `unison.Panel`. No new function, command, or setting.
