package editor

import "testing"

// On macOS a label names Cmd and Option where it says Ctrl and Alt, as the
// keys are there; elsewhere it is as written.
func TestKeyNames(t *testing.T) {
	label := "Quick capture note… (Ctrl+Alt+N) · Ctrl+Enter: new block"
	if got := KeyNames(label); got != label && !macKeyNames {
		t.Errorf("off a Mac the label changed: %q", got)
	}
	was := macKeyNames
	macKeyNames = true
	t.Cleanup(func() { macKeyNames = was })
	if got, want := KeyNames(label), "Quick capture note… (Cmd+Option+N) · Cmd+Enter: new block"; got != want {
		t.Errorf("on a Mac: %q, want %q", got, want)
	}
}
