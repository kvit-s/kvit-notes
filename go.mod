module github.com/kvit-s/kvit-notes

go 1.27.3

require (
	github.com/ebitengine/purego v0.11.3
	github.com/fsnotify/fsnotify v1.10.1
	github.com/go-text/typesetting v0.3.5
	github.com/kvit-s/kvit-ui v0.0.0-20261224210334-453873666ef4
	github.com/richardwilkes/canvas v0.3.2
	github.com/richardwilkes/toolbox/v2 v2.22.0
	github.com/richardwilkes/unison v0.126.0
	golang.org/x/image v0.48.0
	golang.org/x/sys v0.50.0
)

require (
	github.com/HugoSmits86/nativewebp v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/yuin/goldmark v1.8.7 // indirect
	github.com/zeebo/xxh3 v1.1.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	rsc.io/qr v0.2.0 // indirect
)

// canvas 0.3.2 plus three commits: one frees the graphics-card textures of
// dashed and curved lines, rounded clips and pictures, which 0.3.2 never frees;
// one puts only the characters a PDF uses into it, where 0.3.2 puts whole fonts;
// and one draws the emoji of fonts that hold pictures into a PDF, where 0.3.2
// leaves a gap. It names v0.3.2 alone, so it stops applying once unison asks for
// a newer canvas; CLAUDE.md says when to remove it.
replace github.com/richardwilkes/canvas v0.3.2 => github.com/kvit-s/canvas v0.3.2-kvit.3
