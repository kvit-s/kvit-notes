// Package screenrules holds kvit-notes' screens to kvit-ui's interface rules
// (docs/ui-guidelines/rules.md in kvit-ui) in the tests. uitest.Labels reads
// one window in one form; this package gathers what it finds over many
// screens, so a problem that several of them show, as the toolbar's are, is
// reported and listed once. The vault window's screens are in app's tests, and
// those of a note file on its own in the command's.
package screenrules

import (
	"slices"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
)

// Forms are the forms each screen is read in: the Windows form, which Linux
// also takes, and the macOS form. A window is laid out and worded in the form
// it is built in, so a screen is opened afresh in each.
var Forms = []kvitui.Form{kvitui.FormWindows, kvitui.FormMac}

// Readings are the problems found on the screens read so far, in the order
// first found.
type Readings struct {
	found []*finding
}

// finding is one problem and where it was found.
type finding struct {
	problem uitest.Problem // as first found, without its form
	// printed is the problem as each form has it: kvit-ui writes commands in
	// title case on the macOS form.
	printed map[string]string
	screens []string
}

// Read reads a window as it is shown now, in the form it has. screen says
// which one it is, in what Report prints. Call it on the interface's thread.
func (r *Readings) Read(screen string, w *kvitui.Window) {
	for _, p := range uitest.Labels(w) {
		form := p.Form
		p.Form = ""
		f := r.known(p.String(), form)
		if f == nil {
			f = &finding{problem: p, printed: map[string]string{}}
			r.found = append(r.found, f)
		}
		f.printed[form] = p.String()
		f.screens = addNew(f.screens, screen)
	}
}

// known is the finding a problem read in a form belongs to: the one with the
// same words, or else one read only in the other form whose words differ in
// nothing but case.
func (r *Readings) known(problem, form string) *finding {
	var other *finding
	for _, f := range r.found {
		words, read := f.printed[form]
		switch {
		case read && words == problem, !read && f.problem.String() == problem:
			return f
		case !read && other == nil && strings.EqualFold(f.problem.String(), problem):
			other = f
		}
	}
	return other
}

// addNew adds s to a list that does not have it.
func addNew(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// Report fails the test for each problem known does not list, saying which
// screens show it, and for each entry of known that no problem matches any
// more, as uitest.Report does. An entry is the start of a problem as printed:
// `WRD-2: button "Load the other version":` for one both forms have, in the
// Windows form's words, and `WRD-2 (macOS form): button ...` for one that a
// single form has.
func (r *Readings) Report(t testing.TB, known ...string) {
	t.Helper()
	problems := make([]uitest.Problem, 0, len(r.found))
	for _, f := range r.found {
		p := f.problem
		if len(f.printed) == 1 {
			for form := range f.printed {
				p.Form = form
			}
		}
		p.What += " [on: " + strings.Join(f.screens, "; ") + "]"
		problems = append(problems, p)
	}
	uitest.Report(t, problems, known...)
}

// Each is an entry of a list of known problems for each of some words: Each(
// "WRD-1: button", "B", "I") is `WRD-1: button "B":` and `WRD-1: button "I":`.
func Each(start string, words ...string) []string {
	entries := make([]string, len(words))
	for i, w := range words {
		entries[i] = start + ` "` + w + `":`
	}
	return entries
}

// Shared are the known problems of what both the vault window and a note
// file's window show: the toolbar and the editor's block menu. Both packages'
// lists start with it.
var Shared = slices.Concat(
	// The toolbar's formatting buttons have a letter or a sign for a name, and
	// their command's name is only in the tooltip.
	Each("CMD-22: button", toolbarLetters...),
	Each("WRD-1: button", toolbarLetters...),
	Each("WRD-3: button", "A"),
	Each("KEY-15 (Windows form): control", "<>"),
	Each("WRD-1: symbol button", "Align left", "Align center", "Align right"),
	Each("WRD-1 (Windows form): button", "File"),
	// The block menu.
	Each(`CMD-12: menu "Block", line`, "Turn into"),
	Each(`CMD-13: menu "Block", line`, "Turn into"),
	Each(`WRD-6 (Windows form): menu "Block", line "Turn into", line`, "Bulleted List", "Numbered List"),
	Each(`WRD-1: menu "Block", line`, "Indent", "Outdent"),
	Each(`WRD-1: menu "Block", line "Align", line`, "Left", "Center", "Right"),
	Each(`WRD-1: menu "Block", line "Drop cap", line`, "None", "2 lines", "3 lines", "5 lines"),
)

var toolbarLetters = []string{"B", "I", "U", "S", "<>", "H", "x²", "x₂", "A"}
