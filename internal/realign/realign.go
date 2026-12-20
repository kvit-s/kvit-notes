// Package realign fits what is kept for each block of a note to the note after
// blocks were put in or taken out. The editor keeps the rows' heights and the
// counts that way, and the find bar what it found, so that a key in a long note
// works out again only what is known of the block it changed.
package realign

import "slices"

// Ends is how many items at the start and at the end of two lists are the
// same, given the lists' lengths and whether item i of the first is item j of
// the second. No item is in both ends.
func Ends(was, now int, same func(i, j int) bool) (head, tail int) {
	least := min(was, now)
	for head < least && same(head, head) {
		head++
	}
	for tail < least-head && same(was-1-tail, now-1-tail) {
		tail++
	}
	return head, tail
}

// Respan makes the part of s that starts at at longer or shorter: by zero
// values put before it, which stand for items nothing is known of, or by
// taking away its first values.
func Respan[T any](s []T, at, before, after int) []T {
	if after > before {
		return slices.Insert(s, at, make([]T, after-before)...)
	}
	return slices.Delete(s, at, at+before-after)
}

// Fit makes kept as long as a list of n items, where same reports whether
// kept[i] is known of item j. The items between the ends that are the same have
// values known of others, or zero values, so the caller looks at each item's.
func Fit[T any](kept []T, n int, same func(i, j int) bool) []T {
	if len(kept) == n {
		return kept
	}
	head, tail := Ends(len(kept), n, same)
	return Respan(kept, head, len(kept)-head-tail, n-head-tail)
}
