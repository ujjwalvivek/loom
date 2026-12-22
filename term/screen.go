package term

import (
	"fmt"
	"math"
	"os"
	"unicode/utf8"

	"github.com/ujjwalvivek/loom/engine"
	loommath "github.com/ujjwalvivek/loom/math"
)

// Cell represents a single character cell in the terminal.
type Cell struct {
	Char   string
	Fg     loommath.Color
	Bg     loommath.Color
	IsText bool
}

// Screen is the canvas of a terminal. Every character cell shows two square pixels, one
// above the other, and the game's units are scaled to fit the number of columns.
type Screen struct {
	Columns, Rows int
	Buffer        []Cell
	PrevBuffer    []Cell

	camera        *engine.Camera
	out           []byte        // reused by Present
	width, height float32       // in units
	fit           float32       // pixels per unit on the screen
	origin        loommath.Vec2 // position at the top left corner
	scale         float32       // pixels per unit in the current space
}

// newScreen makes a canvas without touching the terminal.
func newScreen(config engine.Config, camera *engine.Camera) *Screen {
	columns := config.Columns
	if columns <= 0 {
		columns = 120
	}
	fit := float32(columns) / float32(config.Width)
	rows := int(math.Ceil(float64(float32(config.Height) * fit / 2)))
	return &Screen{
		Columns:    columns,
		Rows:       rows,
		Buffer:     make([]Cell, columns*rows),
		PrevBuffer: make([]Cell, columns*rows),
		camera:     camera,
		width:      float32(config.Width),
		height:     float32(config.Height),
		fit:        fit,
		scale:      fit,
	}
}

// Open switches to the alternate screen buffer and hides the cursor.
func (s *Screen) Open() {
	fmt.Print("\033[?1049h\033[?25l")
}

// Size is the size of the screen in units.
func (s *Screen) Size() (width, height float32) {
	return s.width, s.height
}

// SetUISpace switches between screen units and world units seen through the camera.
func (s *Screen) SetUISpace(uiSpace bool) {
	if uiSpace {
		s.origin, s.scale = loommath.Vec2{}, s.fit
	} else {
		s.origin, s.scale = s.camera.TopLeft(s.width, s.height), s.fit*s.camera.Zoom
	}
}

// pixel converts a position to screen pixels.
func (s *Screen) pixel(pos loommath.Vec2) (x, y float32) {
	return (pos.X - s.origin.X) * s.scale, (pos.Y - s.origin.Y) * s.scale
}

// Shutdown restores the terminal state before exiting.
func (s *Screen) Shutdown() {
	// Restore terminal: Exit alternate screen, Show cursor, Reset formatting
	fmt.Print("\033[?1049l\033[?25h\033[0m")
}

// Clear fills the entire buffer with a background color.
func (s *Screen) Clear(bgColor loommath.Color) {
	for i := range s.Buffer {
		s.Buffer[i] = Cell{
			Char:   " ",
			Fg:     bgColor,
			Bg:     bgColor,
			IsText: false,
		}
	}
}

// SetPixel colors one screen pixel, from 0 to Rows*2 down. A color with alpha below 1
// is mixed with what is there.
func (s *Screen) SetPixel(px, py int, color loommath.Color) {
	if px < 0 || px >= s.Columns || py < 0 || py/2 >= s.Rows || color.A <= 0 {
		return
	}
	cell := &s.Buffer[py/2*s.Columns+px]
	if cell.IsText {
		// The letter makes way for its background
		cell.Fg = cell.Bg
		cell.IsText = false
	}
	half := &cell.Fg // top pixel
	if py%2 == 1 {
		half = &cell.Bg // bottom pixel
	}
	if color.A < 1 {
		color.R = half.R + (color.R-half.R)*color.A
		color.G = half.G + (color.G-half.G)*color.A
		color.B = half.B + (color.B-half.B)*color.A
		color.A = 1
	}
	*half = color
}

// Rect draws a filled rectangle.
func (s *Screen) Rect(pos, size loommath.Vec2, color loommath.Color) {
	x, y := s.pixel(pos)
	startX, startY := round(x), round(y)
	endX, endY := round(x+size.X*s.scale), round(y+size.Y*s.scale)
	if s.scale == 1 {
		// Drawn pixel for pixel, so keep the size steady while it moves
		endX, endY = startX+round(size.X), startY+round(size.Y)
	}

	for py := max(startY, 0); py < min(endY, s.Rows*2); py++ {
		for px := max(startX, 0); px < min(endX, s.Columns); px++ {
			s.SetPixel(px, py, color)
		}
	}
}

// Circle draws a disc that fades out towards its edge, like the window does.
func (s *Screen) Circle(pos loommath.Vec2, radius float32, color loommath.Color) {
	x, y := s.pixel(pos)
	r := radius * s.scale
	for py := max(int(y-r), 0); py < min(int(y+r)+1, s.Rows*2); py++ {
		for px := max(int(x-r), 0); px < min(int(x+r)+1, s.Columns); px++ {
			dist := math.Hypot(float64(px)+0.5-float64(x), float64(py)+0.5-float64(y))
			fade := 1 - float32(dist)/r
			if fade <= 0 {
				continue
			}
			faded := color
			faded.A *= fade * fade
			s.SetPixel(px, py, faded)
		}
	}
}

// Line draws a line from a to b, at least one pixel thick.
func (s *Screen) Line(a, b loommath.Vec2, color loommath.Color, thickness float32) {
	ax, ay := s.pixel(a)
	bx, by := s.pixel(b)
	dx, dy := bx-ax, by-ay
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length == 0 {
		return
	}
	dx, dy = dx/length, dy/length
	half := max(thickness*s.scale, 1) / 2

	// Color the pixels whose center is close enough to the line
	for py := max(int(min(ay, by)-half), 0); py < min(int(max(ay, by)+half)+1, s.Rows*2); py++ {
		for px := max(int(min(ax, bx)-half), 0); px < min(int(max(ax, bx)+half)+1, s.Columns); px++ {
			cx, cy := float32(px)+0.5-ax, float32(py)+0.5-ay
			along, across := cx*dx+cy*dy, cx*dy-cy*dx
			if along >= 0 && along <= length && across >= -half && across < half {
				s.SetPixel(px, py, color)
			}
		}
	}
}

// Text draws one line in the terminal's own letters, on whatever is behind them.
func (s *Screen) Text(text string, pos loommath.Vec2, size float32, color loommath.Color) {
	x, y := s.pixel(pos)
	row := int(math.Floor(float64(y+size*s.scale/2) / 2)) // the row the middle of the letters is in
	if row < 0 || row >= s.Rows {
		return
	}
	column := round(x)
	for _, char := range text {
		if column >= 0 && column < s.Columns {
			cell := &s.Buffer[row*s.Columns+column]
			if !cell.IsText {
				// A cell with a letter has one background, so mix its two pixels
				cell.Bg = mix(cell.Fg, cell.Bg)
			}
			if char == ' ' {
				cell.Fg = cell.Bg
			} else {
				cell.Fg = color
				cell.Char = string(char)
				cell.IsText = true
			}
		}
		column++
	}
}

// TextWidth measures text, one column per letter.
func (s *Screen) TextWidth(text string, size float32) float32 {
	return float32(utf8.RuneCountInString(text)) / s.scale
}

func round(v float32) int {
	return int(math.Round(float64(v)))
}

func mix(a, b loommath.Color) loommath.Color {
	return loommath.Color{R: (a.R + b.R) / 2, G: (a.G + b.G) / 2, B: (a.B + b.B) / 2, A: 1}
}

// Present compiles the 2D buffer into a single string of ANSI escapes and writes it to stdout.
// Optimized as a differential renderer: it only writes characters and ANSI escapes for cells that changed.
func (s *Screen) Present() {
	buf := s.out[:0]

	var lastFg, lastBg loommath.Color
	colorInit := false

	// Track the virtual cursor position
	cursorX := -1
	cursorY := -1

	// Fast allocation-free integer to ASCII append helper
	appendInt := func(val int) {
		if val == 0 {
			buf = append(buf, '0')
			return
		}
		var temp [10]byte
		i := len(temp)
		for val > 0 {
			i--
			temp[i] = byte('0' + val%10)
			val /= 10
		}
		buf = append(buf, temp[i:]...)
	}

	for y := 0; y < s.Rows; y++ {
		for x := 0; x < s.Columns; x++ {
			idx := y*s.Columns + x
			cell := s.Buffer[idx]
			prev := s.PrevBuffer[idx]

			// If cell is identical to previous frame, skip writing
			if cell.Char == prev.Char && cell.Fg == prev.Fg && cell.Bg == prev.Bg && cell.IsText == prev.IsText {
				continue
			}

			// We need to write this cell. Position cursor at (x, y) if not already there
			if cursorX != x || cursorY != y {
				// ANSI coordinates are 1-based: \033[row;colH
				buf = append(buf, "\033["...)
				appendInt(y + 1)
				buf = append(buf, ';')
				appendInt(x + 1)
				buf = append(buf, 'H')
				cursorX = x
				cursorY = y
			}

			var char string
			var fg, bg loommath.Color

			if cell.IsText {
				char = cell.Char
				fg = cell.Fg
				bg = cell.Bg
			} else {
				if cell.Fg == cell.Bg {
					char = " "
					fg = cell.Fg
					bg = cell.Bg
				} else {
					char = "▄"
					fg = cell.Bg // Foreground is bottom pixel color
					bg = cell.Fg // Background is top pixel color
				}
			}

			// Emit ANSI color codes only if they changed
			if !colorInit || fg != lastFg || bg != lastBg {
				fgR, fgG, fgB := int(fg.R*255), int(fg.G*255), int(fg.B*255)
				bgR, bgG, bgB := int(bg.R*255), int(bg.G*255), int(bg.B*255)

				// Clamp channels to 0-255
				if fgR < 0 {
					fgR = 0
				} else if fgR > 255 {
					fgR = 255
				}
				if fgG < 0 {
					fgG = 0
				} else if fgG > 255 {
					fgG = 255
				}
				if fgB < 0 {
					fgB = 0
				} else if fgB > 255 {
					fgB = 255
				}
				if bgR < 0 {
					bgR = 0
				} else if bgR > 255 {
					bgR = 255
				}
				if bgG < 0 {
					bgG = 0
				} else if bgG > 255 {
					bgG = 255
				}
				if bgB < 0 {
					bgB = 0
				} else if bgB > 255 {
					bgB = 255
				}

				// ANSI Truecolor format: \033[38;2;R;G;Bm\033[48;2;R;G;Bm
				buf = append(buf, "\033[38;2;"...)
				appendInt(fgR)
				buf = append(buf, ';')
				appendInt(fgG)
				buf = append(buf, ';')
				appendInt(fgB)
				buf = append(buf, 'm')

				buf = append(buf, "\033[48;2;"...)
				appendInt(bgR)
				buf = append(buf, ';')
				appendInt(bgG)
				buf = append(buf, ';')
				appendInt(bgB)
				buf = append(buf, 'm')

				lastFg = fg
				lastBg = bg
				colorInit = true
			}

			buf = append(buf, char...)
			cursorX++
		}
	}

	s.out = buf

	// Single flush of changed cells to stdout
	if len(buf) > 0 {
		os.Stdout.Write(buf)
	}

	// Copy current buffer to prev buffer for the next frame
	copy(s.PrevBuffer, s.Buffer)
}
