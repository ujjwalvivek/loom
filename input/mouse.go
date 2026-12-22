package input

// MouseDown returns true if the specified button is held down.
func (s *InputState) MouseDown(button MouseButton) bool {
	if button < 0 || int(button) >= len(s.mouseButtons) {
		return false
	}
	return s.mouseButtons[button] == StateDown || s.mouseButtons[button] == StatePressed
}

// MousePressed returns true if the button transition occurred in the current frame.
func (s *InputState) MousePressed(button MouseButton) bool {
	if button < 0 || int(button) >= len(s.mouseButtons) {
		return false
	}
	return s.mouseButtons[button] == StatePressed
}

// MouseReleased returns true if the button was released in the current frame.
func (s *InputState) MouseReleased(button MouseButton) bool {
	if button < 0 || int(button) >= len(s.mouseButtons) {
		return false
	}
	return s.mouseButtons[button] == StateReleased
}

// MousePos returns the cursor coordinates.
func (s *InputState) MousePos() (float32, float32) {
	return float32(s.mouseX), float32(s.mouseY)
}

// ScrollDelta returns the mouse wheel scroll offsets.
func (s *InputState) ScrollDelta() (float32, float32) {
	return float32(s.scrollX), float32(s.scrollY)
}
