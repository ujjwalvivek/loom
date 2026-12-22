package input

import (
	"maps"
	"sync"
)

type KeyState byte

const (
	StateNone     KeyState = 0
	StateDown     KeyState = 1 // Key is held down (second frame onwards)
	StatePressed  KeyState = 2 // Key was pressed this frame
	StateReleased KeyState = 3 // Key was released this frame
)

type InputSystem struct {
	mu           sync.Mutex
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
	actions      map[string][]Key
	actionStates map[string]KeyState

	// Snapshots, handed out in turn so that a frame makes no garbage
	snapshots [2]InputState
	next      int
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
		actions:      make(map[string][]Key),
		actionStates: make(map[string]KeyState),
	}
}

// SetKey records a key going down or up. Front ends call it as events arrive.
func (is *InputSystem) SetKey(key Key, down bool) {
	if key < 0 || int(key) >= len(is.keys) {
		return
	}
	is.mu.Lock()
	defer is.mu.Unlock()
	record(&is.keys[key], &is.keyTapped[key], down)
}

// SetMouseButton records a mouse button going down or up.
func (is *InputSystem) SetMouseButton(button MouseButton, down bool) {
	if button < 0 || int(button) >= len(is.mouseButtons) {
		return
	}
	is.mu.Lock()
	defer is.mu.Unlock()
	record(&is.mouseButtons[button], &is.buttonTapped[button], down)
}

// SetMousePos records the cursor position.
func (is *InputSystem) SetMousePos(x, y float64) {
	is.mu.Lock()
	defer is.mu.Unlock()
	is.mouseX = x
	is.mouseY = y
}

// SetScroll records the mouse wheel movement of this frame.
func (is *InputSystem) SetScroll(x, y float64) {
	is.mu.Lock()
	defer is.mu.Unlock()
	is.scrollX = x
	is.scrollY = y
}

// record notes a press or release of one key or button.
func record(state *KeyState, tapped *bool, down bool) {
	if down {
		*state = StatePressed
		*tapped = false
	} else if *state == StatePressed {
		*tapped = true
	} else {
		*state = StateReleased
	}
}

// advance moves one key or button on to its state for the next frame.
func advance(state *KeyState, tapped *bool) {
	switch {
	case *tapped:
		*state = StateReleased
		*tapped = false
	case *state == StatePressed:
		*state = StateDown
	case *state == StateReleased:
		*state = StateNone
	}
}

// Snapshot returns a copy of the current input state suitable for concurrent read access.
// It stays valid through the next frame: the second call after this one reuses it.
func (is *InputSystem) Snapshot() *InputState {
	is.mu.Lock()
	defer is.mu.Unlock()

	snap := &is.snapshots[is.next]
	is.next = (is.next + 1) % len(is.snapshots)

	snap.keys = is.keys
	snap.mouseButtons = is.mouseButtons
	snap.mouseX, snap.mouseY = is.mouseX, is.mouseY
	snap.scrollX, snap.scrollY = is.scrollX, is.scrollY
	if snap.actionStates == nil {
		snap.actionStates = make(map[string]KeyState)
	}
	maps.Copy(snap.actionStates, is.actionStates) // actions are never unbound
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
