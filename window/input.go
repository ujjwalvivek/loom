package window

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/ujjwalvivek/loom/input"
)

// listen feeds the window's input events to the input system.
func listen(window *glfw.Window, is *input.InputSystem) {
	window.SetKeyCallback(func(_ *glfw.Window, key glfw.Key, _ int, action glfw.Action, _ glfw.ModifierKey) {
		if action != glfw.Repeat {
			is.SetKey(input.Key(key), action == glfw.Press)
		}
	})
	window.SetMouseButtonCallback(func(_ *glfw.Window, button glfw.MouseButton, action glfw.Action, _ glfw.ModifierKey) {
		is.SetMouseButton(input.MouseButton(button), action == glfw.Press)
	})
	window.SetCursorPosCallback(func(_ *glfw.Window, x, y float64) {
		is.SetMousePos(x, y)
	})
	window.SetScrollCallback(func(_ *glfw.Window, x, y float64) {
		is.SetScroll(x, y)
	})
}
