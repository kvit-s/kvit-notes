# Request to kvit-ui: a row made empty and filled later should not stack its controls

This request comes from Kvit Notes (`github.com/kvit-s/kvit-notes`), the Markdown block editor built on kvit-ui, which is on kvit-ui commit `4ca0d7d` (`v0.0.0-20261211023439-4ca0d7d868cd`). It asks kvit-ui to make one layout mistake impossible, or at least loud: building a row with `kvitui.Row` and adding its controls afterwards.

## The fault it caused

`Row(ui, gap, children...)` in `layout.go` gives its panel a flex layout with one column per child it is given at that moment (`Columns: max(1, len(children))`). A row made with no children therefore has one column. Every control added to it later goes into that one column, so the controls are placed one below another instead of side by side, and anything below the row's height is cut off.

Kvit Notes had this in two places:

- **The editor's toolbar** (`app/toolbar.go`). Since 28 September 2026 the toolbar has been built as groups that can be shown and hidden: the row was made with `kvitui.Row(ui, kvitui.SizeSpaceSnug)` and filled by a `rebuild` function. In a real window on Windows the toolbar showed only its first button (File); the block type list, the formatting buttons, alignment and Insert were all placed below it, outside the 36-pixel strip. In a headless test the second control's frame was `10,32,50,28`, directly under the first at `10,4,43,28`. Nothing failed and nothing was logged, so the fault went unnoticed for two and a half months.
- **The due-date calendar on task-board cards** (`editor/boardmeta.go`). The weekday names and each week were rows made empty and filled with seven cells, so the days of a week stood in a column.

Kvit Notes now uses `NewRowLayout(ui, gap)` for both, which counts the panel's children each time it lays them out. The fix is in Kvit Notes' `track/menu-bar-functions` work; kvit-ui needs nothing from it.

No other Kvit project calls `Row` with no children: a search of kvit-ui, kvit-works, kvit-hub, kvit-cash and kvit-coder found none.

## Asked for

A guard in kvit-ui so that this mistake either cannot happen or is reported where it is made. The shape is kvit-ui's to choose. Shapes that would work for Kvit Notes, roughly in order of preference:

1. **`Row` counts its children at layout time**, as `NewRowLayout` already does, so a row filled later lays out correctly. A row whose children never change would lay out exactly as now. If there is a reason `Row` fixes its column count when it is made, please say what it is.
2. **A source check in `uitest`**, beside the wording and colour rules that `TestSourceRules` already runs in each app, that flags `Row(ui, gap)` called with no children and points to `NewRowLayout`. This would not catch a row made with some children and given more later.
3. **A warning at run time** (`slog.Warn`, once per panel) when a row's layout finds more children than columns, naming the panel's type or its accessibility name.

## Checking

In kvit-ui, a test that a row made empty and then given several children lays them out left to right on one line (each child's frame to the right of the one before, all vertically centred on the same line), or, for the second and third shapes, that the mistake is reported.

## Reply wanted

The commit on kvit-ui's main branch, which shape was chosen and why, what Kvit Notes should change (for example whether `NewRowLayout` is still the right call for a panel filled later), and anything not done.
