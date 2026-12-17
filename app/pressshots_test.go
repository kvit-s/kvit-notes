package app

// The screenshots software centres show (packaging/flatpak/screenshots,
// named by packaging/flatpak/org.kvit.Notes.metainfo.xml): a sample vault in
// a 1280 by 720 window drawn at 1.5 times, so 1920 by 1080 pixels, in the
// light theme. Run only when KVIT_PRESS_SHOTS names the folder to write:
//
//	KVIT_PRESS_SHOTS=$PWD/packaging/flatpak/screenshots go test ./app -run TestPressShots

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kvit-s/kvit-notes/vault"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// pressVault is the sample vault the screenshots show.
var pressVault = notes{
	"Projects/Garden plan.md": `---
tags: [garden, planning]
favorite: true
---
# Garden plan

The beds get **six hours of sun** from May, so the tomatoes go along the south fence, $\lfloor 2.4 / 0.45 \rfloor = 5$ to a row. See [[Seed order]] for what is coming.

## Watering

A dry week needs 25 mm of water on the new bed, $2.4 \times 1.2$ m:

$$V = A\,d = 2.88\,\mathrm{m}^2 \times 0.025\,\mathrm{m} = 0.072\,\mathrm{m}^3 = 72\,\mathrm{L}$$

The water butt holds $\pi r^2 h = \pi \times 0.3^2 \times 0.9 \approx 0.25\,\mathrm{m}^3$, enough for $\frac{250}{72} \approx 3$ dry weeks.

## Spacing

| Plant | Between plants | Between rows |
|---|---|---|
| Tomato | 45 cm | 60 cm |
| Basil | 20 cm | 30 cm |
| Lettuce | 25 cm | 30 cm |

> [!TIP]
> Water in the morning, so the leaves dry before evening.
`,
	"Projects/Seed order.md":  "---\ntags: [garden]\n---\n# Seed order\n\nTomato, basil, lettuce and beans.\n",
	"Projects/Shed repair.md": "# Shed repair\n\nNew felt for the roof before the autumn.\n",
	"Journal/2026-12-10.md":   "# 10 December\n\nFrost on the beds this morning.\n",
	"Journal/2026-12-12.md":   "# 12 December\n\nCleared the leaves from the path.\n",
	"Reading/Soil biology.md": "---\ntags: [reading]\n---\n# Soil biology\n\nNotes on chapter three.\n",
	"Ideas/Rain garden.md":    "---\ntags: [garden, ideas]\n---\n# Rain garden\n\nA hollow by the downpipe.\n",
	"Recipes/Tomato sauce.md": "---\ntags: [cooking]\n---\n# Tomato sauce\n\nRoast, then pass through a sieve.\n",
	"Watering schedule.md":    "# Watering schedule\n\nHow the beds decide whether to water. The rule runs each morning at six.\n\n```mermaid\nflowchart TD\n    A[Morning check] --> B{Soil dry at 5 cm?}\n    B -->|Yes| W[Water the beds]\n    B -->|No| S[Skip watering]\n    W --> L[Log the amount]\n    S --> L\n```\n\nThe log goes to [[Garden plan]] at the end of each week.\n",
	".kvit/collection.json":   `{"folders":{"Projects":{"color":"#4a90d9","expanded":true},"Journal":{"color":"#e0a03c","expanded":true}},"tagColors":{"garden":"#5aa469"}}`,
}

// openPress opens a vault folder in a 1280 by 720 window drawn at 1.5 times.
func openPress(t *testing.T, root string) *session {
	t.Helper()
	v, err := vault.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.SetForm(kvitui.FormWindows)
	ui.Theme.SetReducedMotion(true)
	s := &session{t: t, root: root}
	var openErr error
	s.screen, err = unison.StartHeadless(unison.HeadlessConfig{Width: 1280, Height: 720, Scale: 1.5},
		unison.StartupFinishedCallback(func() {
			if s.w, openErr = Open(ui, v); openErr != nil {
				return
			}
			s.w.Win.SetContentRect(geom.NewRect(0, 0, 1280, 720))
			s.w.Win.ToFront()
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.screen.Stop()
		v.Close()
	})
	if openErr != nil {
		t.Fatal(openErr)
	}
	s.screen.Sync()
	return s
}

// openNamed opens the note with a title by pressing its row in the list.
func (s *session) openNamed(title string) {
	s.t.Helper()
	for i, got := range s.listed() {
		if got == title {
			s.clickRow(i)
			s.waitFor("the note "+title, func() bool { return s.w.open != nil && s.w.open.Title == title })
			return
		}
	}
	s.t.Fatalf("no note %q in %q", title, s.listed())
}

// pressShot saves the window as name in KVIT_PRESS_SHOTS.
func (s *session) pressShot(name string) {
	s.t.Helper()
	// Let pictures, formulas and diagrams finish off the interface thread.
	for i := 0; i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		s.screen.Sync()
	}
	dir := os.Getenv("KVIT_PRESS_SHOTS")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		s.t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, s.screen.CaptureWindow(s.w.Win.Window)); err != nil {
		s.t.Fatal(err)
	}
}

func TestPressShots(t *testing.T) {
	if os.Getenv("KVIT_PRESS_SHOTS") == "" {
		t.Skip("KVIT_PRESS_SHOTS names no folder")
	}
	root := t.TempDir()
	writeNotes(t, root, pressVault)
	// Modified at different times, newest first in the list.
	at := time.Date(2026, 12, 12, 18, 20, 0, 0, time.Local)
	for i, rel := range []string{"Projects/Garden plan.md", "Watering schedule.md", "Journal/2026-12-12.md",
		"Projects/Seed order.md", "Ideas/Rain garden.md", "Journal/2026-12-10.md", "Reading/Soil biology.md",
		"Projects/Shed repair.md", "Recipes/Tomato sauce.md"} {
		mt := at.Add(-time.Duration(i) * 19 * time.Hour)
		if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(rel)), mt, mt); err != nil {
			t.Fatal(err)
		}
	}
	s := openPress(t, root)

	s.openNamed("Garden plan")
	// The caret in the first paragraph's bold words, so their markers show.
	s.do(func() { s.w.Editor.FocusBlock(1, 22) })
	s.pressShot("vault-window.png")

	s.openNamed("Watering schedule")
	s.do(func() { s.w.Editor.FocusBlock(1, 10) })
	s.pressShot("mermaid-flowchart.png")
}
