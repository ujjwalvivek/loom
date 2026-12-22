package termrenderer

import (
	"sync"
	"time"

	"github.com/ujjwalvivek/loom/input"
	"golang.org/x/term"
)

// TermInput manages non-blocking raw terminal input.
type TermInput struct {
	mu             sync.Mutex
	oldState       *term.State
	lastSeen       map[input.Key]time.Time
	pressed        map[input.Key]bool
	pendingPressed map[input.Key]bool
	held           map[input.Key]bool // tracks keys held down (Windows Console API and kitty keyboard protocol)
	isWindows      bool               // tracks if native windows console events are active
	focused        bool               // tracks console focus state
	kitty          bool               // tracks if the terminal reports key releases (kitty keyboard protocol)
	partial        []byte             // escape sequence cut off at the end of the last read
}

// KeyPressed returns true if the key was freshly pressed this exact frame.
func (ti *TermInput) KeyPressed(key input.Key) bool {
	ti.mu.Lock()
	defer ti.mu.Unlock()
	return ti.pressed[key]
}

// Update swaps the pending inputs to the active pressed state and resets pending.
// Call this at the end of the game loop tick.
func (ti *TermInput) Update() {
	ti.mu.Lock()
	defer ti.mu.Unlock()

	// Reset pressed state
	for k := range ti.pressed {
		ti.pressed[k] = false
	}
	// Copy pending to active pressed state
	for k, v := range ti.pendingPressed {
		if v {
			ti.pressed[k] = true
		}
	}
	// Clear pending pressed map
	ti.pendingPressed = make(map[input.Key]bool)
}
