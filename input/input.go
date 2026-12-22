package input

import (
	"sync"

	"github.com/go-gl/glfw/v3.3/glfw"
)

type KeyState byte

const (
	KeyNone     KeyState = 0
	KeyDown     KeyState = 1 // Key is held down (second frame onwards)
	KeyPressed  KeyState = 2 // Key was pressed this frame
	KeyReleased KeyState = 3 // Key was released this frame
)

type InputSystem struct {
	mu           sync.RWMutex
	keys         [512]KeyState
	mouseButtons [8]KeyState
	mouseX       float64
	mouseY       float64
	scrollX      float64
	scrollY      float64

	// Set when a press and its release arrive in the same poll. The release is
	// held back one frame so the press is still seen.
	keyTapped    [512]bool
	buttonTapped [8]bool

	// Action mappings
	actions      map[string][]glfw.Key
	actionStates map[string]KeyState
}

type InputState struct {
	keys         [512]KeyState
	mouseButtons [8]KeyState
	mouseX       float64
	mouseY       float64
	scrollX      float64
	scrollY      float64
	actionStates map[string]KeyState
}

func NewInputSystem() *InputSystem {
	return &InputSystem{
		actions:      make(map[string][]glfw.Key),
		actionStates: make(map[string]KeyState),
	}
}

// RegisterCallbacks links input listener routines to the GLFW window context.
func (is *InputSystem) RegisterCallbacks(window *glfw.Window) {
	window.SetKeyCallback(func(w *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
		if key < 0 || int(key) >= len(is.keys) {
			return
		}
		is.mu.Lock()
		defer is.mu.Unlock()
		applyAction(&is.keys[key], &is.keyTapped[key], action)
	})

	window.SetMouseButtonCallback(func(w *glfw.Window, button glfw.MouseButton, action glfw.Action, mods glfw.ModifierKey) {
		if button < 0 || int(button) >= len(is.mouseButtons) {
			return
		}
		is.mu.Lock()
		defer is.mu.Unlock()
		applyAction(&is.mouseButtons[button], &is.buttonTapped[button], action)
	})

	window.SetCursorPosCallback(func(w *glfw.Window, xpos float64, ypos float64) {
		is.mu.Lock()
		defer is.mu.Unlock()
		is.mouseX = xpos
		is.mouseY = ypos
	})

	window.SetScrollCallback(func(w *glfw.Window, xoff float64, yoff float64) {
		is.mu.Lock()
		defer is.mu.Unlock()
		is.scrollX = xoff
		is.scrollY = yoff
	})
}

// applyAction records a GLFW press or release for one key or button.
func applyAction(state *KeyState, tapped *bool, action glfw.Action) {
	switch action {
	case glfw.Press:
		*state = KeyPressed
		*tapped = false
	case glfw.Release:
		if *state == KeyPressed {
			*tapped = true
		} else {
			*state = KeyReleased
		}
	}
}

// advance moves one key or button on to its state for the next frame.
func advance(state *KeyState, tapped *bool) {
	switch {
	case *tapped:
		*state = KeyReleased
		*tapped = false
	case *state == KeyPressed:
		*state = KeyDown
	case *state == KeyReleased:
		*state = KeyNone
	}
}

// Snapshot returns a copy of the current input state suitable for concurrent read access.
func (is *InputSystem) Snapshot() *InputState {
	is.mu.RLock()
	defer is.mu.RUnlock()

	snap := &InputState{
		mouseX:       is.mouseX,
		mouseY:       is.mouseY,
		scrollX:      is.scrollX,
		scrollY:      is.scrollY,
		actionStates: make(map[string]KeyState),
	}
	copy(snap.keys[:], is.keys[:])
	copy(snap.mouseButtons[:], is.mouseButtons[:])
	for action, state := range is.actionStates {
		snap.actionStates[action] = state
	}
	return snap
}

// PostUpdate resolves key press triggers to active states and cleans temporary deltas.
func (is *InputSystem) PostUpdate() {
	is.mu.Lock()
	defer is.mu.Unlock()

	is.scrollX = 0
	is.scrollY = 0

	for i := range is.keys {
		advance(&is.keys[i], &is.keyTapped[i])
	}

	for i := range is.mouseButtons {
		advance(&is.mouseButtons[i], &is.buttonTapped[i])
	}
}
