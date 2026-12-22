package term

import (
	"strings"
	"testing"

	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/input"
	loommath "github.com/ujjwalvivek/loom/math"
)

var _ engine.Canvas = (*Screen)(nil)

// picture shows the pixels that are not black as #, and letters as themselves.
func picture(s *Screen) string {
	var b strings.Builder
	for y := 0; y < s.Rows*2; y++ {
		for x := 0; x < s.Columns; x++ {
			cell := s.Buffer[y/2*s.Columns+x]
			color := cell.Fg
			if y%2 == 1 || cell.IsText {
				color = cell.Bg
			}
			switch {
			case cell.IsText && y%2 == 0:
				b.WriteString(cell.Char)
			case color.R > 0:
				b.WriteByte('#')
			default:
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func check(t *testing.T, s *Screen, want string) {
	t.Helper()
	want = strings.ReplaceAll(strings.TrimPrefix(want, "\n"), "\t", "")
	if got := picture(s); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

func vec(x, y float32) loommath.Vec2 { return loommath.Vec2{X: x, Y: y} }

func testScreen(width, height, columns int) *Screen {
	s := newScreen(engine.Config{Width: width, Height: height, Columns: columns}, engine.NewCamera())
	s.Clear(loommath.ColorBlack)
	return s
}

func TestScreenScalesToColumns(t *testing.T) {
	s := testScreen(80, 60, 8) // ten units to a pixel
	s.Rect(vec(20, 10), vec(30, 20), loommath.ColorWhite)
	s.Rect(vec(70, 50), vec(500, 500), loommath.ColorWhite) // past the edge
	check(t, s, `
	........
	..###...
	..###...
	........
	........
	.......#
	`)
}

func TestScreenCamera(t *testing.T) {
	s := testScreen(8, 6, 8)
	s.camera.Pos, s.camera.Zoom = vec(102, 51.5), 2
	s.SetUISpace(false)
	s.Rect(vec(101, 51), vec(2, 1), loommath.ColorWhite)
	s.SetUISpace(true)
	s.Rect(vec(0, 0), vec(1, 1), loommath.ColorWhite)
	check(t, s, `
	#.......
	........
	..####..
	..####..
	........
	........
	`)
}

func TestScreenAboveTheTop(t *testing.T) {
	s := testScreen(4, 4, 4)
	s.SetPixel(0, -1, loommath.ColorWhite)
	s.Rect(vec(2, -3), vec(1, 4), loommath.ColorWhite)
	check(t, s, `
	..#.
	....
	....
	....
	`)
}

func TestScreenLines(t *testing.T) {
	s := testScreen(8, 6, 8)
	s.Line(vec(0, 0), vec(5, 5), loommath.ColorWhite, 0.1)
	s.Line(vec(7.5, 1), vec(7.5, 5), loommath.ColorWhite, 1)
	check(t, s, `
	#.......
	.#.....#
	..#....#
	...#...#
	....#..#
	........
	`)
}

func TestScreenTextAndBlend(t *testing.T) {
	s := testScreen(8, 6, 8)
	s.Rect(vec(1, 2), vec(4, 2), loommath.ColorWhite)
	s.Text("Go 1", vec(2, 2), 2, loommath.ColorRed)
	check(t, s, `
	........
	........
	.#Go#1..
	.####...
	........
	........
	`)
	if w := s.TextWidth("Go 1", 2); w != 4 {
		t.Errorf("text is %v wide, want 4", w)
	}

	half := loommath.Color{R: 0, G: 0, B: 0, A: 0.5}
	s.Rect(vec(1, 2), vec(1, 1), half)
	if got := s.Buffer[1*8+1].Fg; got != (loommath.Color{R: 0.5, G: 0.5, B: 0.5, A: 1}) {
		t.Errorf("half black on white is %v", got)
	}
}

// fakeKeys plays back what a terminal reports, frame by frame.
type fakeKeys struct{ pressed, down bool }

func (f fakeKeys) KeyPressed(key input.Key) bool { return key == input.KeySpace && f.pressed }
func (f fakeKeys) KeyDown(key input.Key) bool    { return key == input.KeySpace && f.down }

func TestHeldKeys(t *testing.T) {
	press, hold, none := fakeKeys{true, true}, fakeKeys{false, true}, fakeKeys{}
	tests := []struct {
		name   string
		frames []fakeKeys
		want   string // P pressed, D down, R released, - up
	}{
		{"hold", []fakeKeys{press, hold, hold, none, none}, "PDDR-"},
		{"tap", []fakeKeys{press, none, none}, "PR-"},
		{"two taps", []fakeKeys{press, press, none}, "PPR"},
		{"down before the press arrives", []fakeKeys{hold, press, hold, none}, "PDDR"},
		{"and pressed again after", []fakeKeys{hold, press, none, press, none}, "PDRPR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is, got := input.NewInputSystem(), ""
			var held heldKeys
			for _, keys := range tt.frames {
				held.pass(keys, is)
				snap := is.Snapshot()
				switch {
				case snap.KeyPressed(input.KeySpace):
					got += "P"
				case snap.KeyDown(input.KeySpace):
					got += "D"
				case snap.KeyReleased(input.KeySpace):
					got += "R"
				default:
					got += "-"
				}
				is.PostUpdate()
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
