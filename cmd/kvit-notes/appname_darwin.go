package main

import "github.com/richardwilkes/toolbox/v2/xos"

// On macOS the system's app menu names the app in its lines, "Hide Kvit
// Notes" and "About Kvit Notes", from xos.AppName, which is otherwise the
// program's file name, kvit-notes. Only macOS gets the change: on Linux the
// same name is the window's class, which the launcher's StartupWMClass
// (packaging/linux/kvit-notes.desktop) matches.
func init() { xos.AppName = "Kvit Notes" }
