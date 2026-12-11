# Request to kvit-ui: the wording check should read menu lines written inside a list

This request comes from Kvit Notes (`github.com/kvit-s/kvit-notes`), the Markdown block editor built on kvit-ui, which is on kvit-ui commit `adbb52a` (`v0.0.0-20261211031915-adbb52a2acfe`). It asks for the source check that keeps typed ellipses out of command words to also read menu lines and commands written inside a list, where it currently does not look.

## The check today

kvit-ui's `uitest.WordingViolations` (`uitest/wording.go`), which each app runs over its own source in `TestSourceRules`, flags an ellipsis typed at the end of a command's words: the interface rules (WRD-4) say a line that asks for more before acting sets `Asks`, and kvit-ui adds the "…" in the form's way. It finds command words through `labelFields`: the `Text` of a `MenuItem` and the `Name`, `TurnOn` and `TurnOff` of a `Command`. It recognises those by the type written on the composite literal (`literalTypeNames(v.Type)`).

A literal written as an element of a list has no type of its own in the source: in

```go
lines := []kvitui.MenuItem{
	{Text: "&Open File…", OnSelect: w.openFileDialog},
}
```

the inner `{Text: …}` is an `*ast.CompositeLit` whose `Type` is nil, because Go takes its type from the list. The check therefore skips it. Only a line written out in full, `kvitui.MenuItem{Text: "Settings…"}`, is flagged. The same applies to `[]*kvitui.Command{{Name: "…"}}` and to the `KeyBinding` check beside it, when a key binding is written as an element of a list.

## What it missed in Kvit Notes

Kvit Notes builds nearly every menu as a `[]kvitui.MenuItem{…}` list, and 17 of its lines had a typed "…" that the check never reported: Open File, Open Folder, Open Folder in New Window, Save As, Manage templates, Import and Export in the File menu (`app/menus.go`, and three of them again in `cmd/kvit-notes/window.go`); Rename, New subfolder and Delete in the note, folder and tag menus (`app/actions.go`); Labels and due date in the task-card menu (`editor/board.go`). One more, "Quick capture note… (Ctrl+Alt+N)", had the "…" in the middle of its words with its key typed after it; a check of the end of the words would not catch that even inside a list, and the key it named is wrong on a Mac, where it is Cmd+Option+N. Kvit Notes asks nothing about that case.

The check found them only when two of the lines were moved out of a list into `append(lines, kvitui.MenuItem{…})`. All of them now use `Asks` on Kvit Notes' `track/menu-bar-functions` work, so Kvit Notes' source passes a stricter check once that track is pushed.

## Asked for

`WordingViolations` should read the elements of a composite literal whose type is a slice, array or map of `MenuItem` or `Command`, or of pointers to them, and apply `labelFields` (and the `KeyBinding` check) to each element as if its type were written on it. That covers `[]kvitui.MenuItem{{…}}`, `[]*kvitui.Command{{…}}`, a list nested in a `MenuItem`'s `Items`, and the `&{…}` form Go allows for pointer elements.

Other Kvit apps run this check too, so a stricter check may report lines in kvit-works, kvit-hub or kvit-cash the next time they move to kvit-ui's main. Please say which of them it would report, so their owners can be told before they move.

## Checking

In kvit-ui, a test that the check flags a typed "…" on a `MenuItem` written inside `[]MenuItem{…}`, inside a line's `Items`, and on a `Command` inside `[]*Command{{…}}`, and that it still passes a line with `Asks` set.

## Reply wanted

The commit on kvit-ui's main branch, what the check now reads, which Kvit apps' source it would report and where, and anything not done.
