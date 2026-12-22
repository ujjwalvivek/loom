package engine

import loommath "github.com/ujjwalvivek/loom/math"

// Canvas is what a scene draws on. The window and the terminal both provide one, so
// the same calls work in either.
//
// Positions are in world units, seen through the context's camera, until SetUISpace
// switches to screen units. The screen is Config.Width by Config.Height units.
type Canvas interface {
	// Size is the size of the screen in units.
	Size() (width, height float32)
	// Clear fills the whole screen.
	Clear(color loommath.Color)
	Rect(pos, size loommath.Vec2, color loommath.Color)
	// Circle draws a disc that fades out towards its edge.
	Circle(pos loommath.Vec2, radius float32, color loommath.Color)
	Line(a, b loommath.Vec2, color loommath.Color, thickness float32)
	// Text draws one line with its top left corner at pos. Size is the height of the
	// letters. A terminal uses its own letters, whatever the size.
	Text(text string, pos loommath.Vec2, size float32, color loommath.Color)
	// TextWidth measures text drawn at a size, to center or right-align it.
	TextWidth(text string, size float32) float32
	// SetUISpace switches between screen units, for menus and scores, and world units.
	// Call it with false after moving the camera, to draw from the new place.
	SetUISpace(uiSpace bool)
}
