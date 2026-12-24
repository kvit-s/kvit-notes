package app

// The math command menu's list (package mathcmd, the menu a backslash opens
// in math): one per interface, shared by every editor that types math, so
// the commands used recently in one window lead the menu in all of them. It
// completes from the math engine's commands, and keeps the recently used
// ones in the setting "math.recentCommands".

import (
	"weak"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"

	"github.com/kvit-s/kvit-notes/mathcmd"
	"github.com/kvit-s/kvit-notes/mathtex"
)

// mathCommandLists are the lists made so far, one per interface.
var mathCommandLists perUI[*mathcmd.Model]

// MathCommands is the math command menu's list for ui, to give each editor
// through SetMathCommands. It is made the first time it is asked for: its
// recently used commands are read from the settings, and written back each
// time a command is chosen.
func MathCommands(ui *kvitui.UI) *mathcmd.Model {
	return mathCommandLists.of(ui, func() *mathcmd.Model {
		m := mathcmd.New(mathtex.Commands)
		m.SetRecentCommands(newPrefs(ui).strings("math.recentCommands"))
		// Weakly, since the list must not lead back to its interface.
		// The editor a command is chosen in keeps the interface.
		self := weak.Make(ui)
		m.OnRecentChanged = func() {
			if ui := self.Value(); ui != nil {
				newPrefs(ui).setStrings("math.recentCommands", m.RecentCommands())
			}
		}
		return m
	})
}
