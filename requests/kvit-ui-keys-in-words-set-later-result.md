# Result of kvit-ui-keys-in-words-set-later.md

Project kvit-ui, track kvit-ui-keys-in-words-set-later. On its main branch as commit 18c7cc9e5669eecf9fdd8cd79695af0fb83ef6ac, 2026-12-11T08:08:15.661Z.

## Check now reads words set later and explanations

**Done:** `uitest.CheckRules` reads each folder's files together as one package. `uitest/wording.go` plus new `uitest/holders.go` reports a key or `…` typed into a command's words — `MenuItem`/`Command` `Text`/`Name`/`TurnOn`/`TurnOff`, `Button`/`MenuButton`/`ChoiceButton` `Text`, `IconButton` `Label` — whether passed to `NewButton`/`NewMenuButton`/`NewIconButton`/`NewChoiceButton`, written in a literal, or assigned later, e.g. `w.addButton.Label = …`, `w.items[0].Text`, `c.Name = …`. Joined keys (`"Alt+" + string(rune(key))`) are caught. It infers what a name holds from constructors, declared param/var/field types, list elements and `range` variables, looking struct fields up across the package. A new `asking()` in `command.go` centralises kvit-ui's own `…`; drawn words unchanged. New tests `TestTheWordingCheckReadsWordsSetLater`, `TestTheWordingTablesNameKvitUIsWords`; `WRD-4`/`WRD-24` and `SKILL.md` updated.

**Point 2 — yes, it breaks WRD-24:** `Explanation`/`ActionExplanation`/`ActionHint` is the tooltip second line and screen-reader description; a typed key shows one form's way on both. Only keys are flagged there. Fix: access key — write nothing; Windows underlines it while Alt is held (File gets F, View V); macOS has none. Another command's key in a sentence — build with `UI.ShortcutText`, e.g. `ui.ShortcutText(kvitui.StdKeys(kvitui.StdUndo, ui.Form())[0])`, fixed when set.

**Differently:** per the brief's open question, other shown words (`Field`/`SearchField` label, placeholder, error, checks, dialogs, etc.) are now also flagged for typed keys as `a shortcut typed into words a person reads`; `Field.Shortcut` (Windows-only) and values/reader data are excluded.

**Not covered:** keys passed via app helpers/tables, e.g. `editor/formatbar.go:60-68`, `app/shortcuts.go:20-41`, `editor/tableedit.go:669`, `editor/mathblock.go:236` — needs text search; `editor.KeyNames` writes `Cmd+Z`, not `⌘Z`.

**Kvit Notes main `fa86297`:** `app/toolbar.go:78` — `Alt+` explanation; `editor/boardmeta.go:907` — `Ctrl+Z` explanation.
