package input

// StateDown returns true if the key is currently held down or was pressed this frame.
func (s *InputState) KeyDown(key Key) bool {
	if key < 0 || int(key) >= len(s.keys) {
		return false
	}
	return s.keys[key] == StateDown || s.keys[key] == StatePressed
}

// StatePressed returns true only if the key transition occurred in the current frame.
func (s *InputState) KeyPressed(key Key) bool {
	if key < 0 || int(key) >= len(s.keys) {
		return false
	}
	return s.keys[key] == StatePressed
}

// StateReleased returns true only if the key was released in the current frame.
func (s *InputState) KeyReleased(key Key) bool {
	if key < 0 || int(key) >= len(s.keys) {
		return false
	}
	return s.keys[key] == StateReleased
}
