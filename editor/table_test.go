package editor

import "testing"

// The rules between a table's rows lie on whole pixels, in the border's own
// colour and one pixel thick, with any size of text and line height and with
// any desktop's fonts.
func TestTableRulesLieOnWholePixels(t *testing.T) {
	s, e := openEditor(t, "Before\n\n| a | b |\n|---|---|\n| one | two |\n| three<br>lines<br>here | four |\n| five | six |\n")
	s.Sync()
	for _, c := range []struct {
		size int
		lh   float64
	}{{14, 1.3}, {15, 1}, {16, 1.55}, {13, 1.7}} {
		s.Do(func() {
			e.ui.Typography.SetBaseSize(c.size)
			e.ui.Typography.SetLineHeight(c.lh)
		})
		s.Sync()
		s.Do(func() {
			defer func() { e.Printing = false }()
			page := e.Paginate(600, 1<<20)[0]
			g, ok := e.tableShowsGrid(1)
			if !ok {
				t.Error("the table is not drawn as its grid")
				return
			}
			img := pageImage(t, e, page)
			o := e.gridOrigin(1)
			x := int(o.X + g.cols[0]/2)
			y := o.Y
			for r := 0; r <= len(g.rowsH); r++ {
				at := int(y)
				if on := img.NRGBAAt(x, at); !isBorder(e, on) {
					t.Errorf("at %d px and %g, the rule above row %d is %v at %g, not the border's colour", c.size, c.lh, r, on, y)
				}
				for _, beside := range []int{at - 1, at + 1} {
					if isBorder(e, img.NRGBAAt(x, beside)) {
						t.Errorf("at %d px and %g, the rule above row %d is thicker than a pixel", c.size, c.lh, r)
					}
				}
				if r < len(g.rowsH) {
					y += g.rowsH[r]
				}
			}
		})
	}
}
