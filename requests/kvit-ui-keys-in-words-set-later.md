# Request to kvit-ui: keys typed into words the source check does not read

This request comes from Kvit Notes (`github.com/kvit-s/kvit-notes`), the
Markdown block editor built on kvit-ui. It follows kvit-ui's request to Kvit
Notes about keys typed into six icon buttons' labels (kvit-ui's
`briefs/kvit-notes-keys-typed-into-button-labels.md`, done on Kvit Notes'
track `keys-in-button-labels`). While doing that work, Kvit Notes found two
kinds of place where a key is typed into words a person reads, which kvit-ui's
source check does not look at.

## The check now

Kvit Notes runs kvit-ui's source check over all of its own code in
`TestSourceRules` (`cmd/kvit-notes/scenarios_test.go`), through
`uitest.CheckRules`. Its wording part, `uitest.WordingViolations` in
`uitest/wording.go` (kvit-ui `cead0f4`), reports a shortcut typed into a
command's words (rule WRD-24 in `docs/ui-guidelines/rules.md`) and a typed
"…" (WRD-4). It reads a command's words in two places only:

- the argument of a constructor listed in `labelCalls`: the second of
  `NewButton` and `NewMenuButton`, the third of `NewIconButton`;
- the fields listed in `labelFields` of a `MenuItem` or `Command` literal:
  `Text`, `Name`, `TurnOn` and `TurnOff`.

## Words assigned after the control is made

Kvit Notes' note list has an icon button that changes with the list: it
makes a new note, and while the trash is shown it empties the trash. Before
the track `keys-in-button-labels` it was made with

```go
w.addButton = kvitui.NewIconButton(ui, "plus", editor.KeyNames("New note (Ctrl+N)"))
```

and given its words again each time the list was rebuilt, in
`refreshList` in `app/window.go`:

```go
w.addButton.Symbol, w.addButton.Label = "plus", editor.KeyNames("New note (Ctrl+N)")
```

The check reported the first line and not the second. The second has the
same words and the same problems: a screen reader announces the key as part
of the button's name, and on the macOS form the tooltip shows the key the
Windows way. The track replaced both with two commands, New note with the
shortcut Ctrl+N and Empty the trash with none, switched on the button. Once
that track is in Kvit Notes' main (this request waits for it), nothing in
Kvit Notes assigns an icon button's `Label`.

Reading every assignment to a field named `Label` would be too broad, since
`WordingViolations` reads the syntax tree without types and many kvit-ui
types have a `Label`: `Field` (Kvit Notes' `app/find.go` has
`f.query.Label = "Find"`), `Cell`, `Card`, `Breadcrumb` and others. A key
typed into any of those labels is also read out by a screen reader, so the
rule may apply to all of them. Whether it does, and how the check tells them
apart, is kvit-ui's decision.

## Keys typed into an Explanation

`Explanation` is a control's or a command's second tooltip line and the
description a screen reader is told. The check does not read it. Kvit Notes
had three with a key typed in. The track `keys-in-button-labels` made one of
them, the toolbar's Link button with the explanation "Link (Ctrl+K)", a
command with the shortcut Ctrl+K, so kvit-ui writes its tooltip. Two remain:

| Where | Words | What the key is |
|---|---|---|
| `app/toolbar.go:75` | `b.Explanation = "Alt+" + string(rune(key))`, on the File and View buttons, left out when `runtime.GOOS` is `darwin` | the access key that opens the button's menu |
| `editor/boardmeta.go:907` | `del.Explanation = KeyNames("Remove this card (Ctrl+Z undoes it)")`, on a task card's Delete card button | another command's key, named in a sentence |

Kvit Notes' `editor.KeyNames` turns "Ctrl+" into "Cmd+" and "Alt+" into
"Option+" only when the program runs on macOS. It does not follow kvit-ui's
form, so on the macOS form on Windows or Linux the second reads the Windows
way, and on a Mac it reads "Cmd+Z" where WRD-24 has "⌘Z". The first uses
the system, not the form, to leave the access key out on a Mac.

## Asked for

1. Have the check find a key or "…" typed into a command's words assigned
   after the control is made, as in the `w.addButton.Label = …` line above
   (and the like for a menu line's `Text` or a command's `Name`), without
   reporting words that are not a command's.
2. Decide whether a key typed into an `Explanation` breaks WRD-24. If it
   does, have the check report it, and say how an app should write a key
   into an explanation instead: an access key (the first row of the table),
   and a key named in a sentence (the second), where `UI.ShortcutText` may
   already be the way.
3. Run the new check over Kvit Notes' main and list what it reports there,
   so that Kvit Notes can fix them in one track.

## Reply wanted

What the check reads now, the answer to the second point, and the list of
findings in Kvit Notes.
