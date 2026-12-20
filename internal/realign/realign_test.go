package realign

import (
	"slices"
	"testing"
)

func TestFitKeepsWhatIsKnownAtBothEnds(t *testing.T) {
	for _, c := range []struct{ kept, now, want string }{
		{"abcd", "abcd", "abcd"},
		{"abcd", "abxcd", "ab\x00cd"},
		{"abcd", "xabcd", "\x00abcd"},
		{"abcd", "abcdxy", "abcd\x00\x00"},
		{"abcd", "acd", "acd"},
		{"abcd", "bcd", "bcd"},
		{"abcd", "abc", "abc"},
		{"abcd", "", ""},
		{"", "ab", "\x00\x00"},
		{"aa", "aaa", "aa\x00"},
		{"aaa", "aa", "aa"},
		{"abcd", "axyd", "abcd"}, // as long as it was: left as it is
		{"abcd", "axd", "acd"},   // x has what is known of c
	} {
		got := Fit([]byte(c.kept), len(c.now), func(i, j int) bool { return c.kept[i] == c.now[j] })
		if !slices.Equal(got, []byte(c.want)) {
			t.Errorf("%q fitted to %q is %q, want %q", c.kept, c.now, got, c.want)
		}
	}
}
