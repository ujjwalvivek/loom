//go:build !windows

package term

import (
	"bytes"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ujjwalvivek/loom/input"
	"golang.org/x/term"
)

const (
	// Ask for the kitty keyboard protocol, which reports key releases: push flags
	// 1 (escape codes), 2 (event types) and 8 (all keys), then query what is active.
	// Terminals without it ignore this and never answer. Focus reports let us drop
	// held keys when the window loses focus and their release goes elsewhere.
	keyboardOn  = "\033[>11u\033[?u\033[?1004h"
	keyboardOff = "\033[?1004l\033[<u"

	kittyEventTypes = 2
	kittyRelease    = 3
	kittyModCtrl    = 4
)

// newKeyboard sets the terminal to raw mode. Call start to read keys.
func newKeyboard() (*keyboard, error) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, err
	}

	ti := &keyboard{
		oldState:       oldState,
		lastSeen:       make(map[input.Key]time.Time),
		pressed:        make(map[input.Key]bool),
		pendingPressed: make(map[input.Key]bool),
		held:           make(map[input.Key]bool),
		isWindows:      false,
		focused:        true,
	}

	return ti, nil
}

// start asks for key releases and begins reading. Terminals keep the keyboard protocol
// separately for each screen, so call it on the screen the game is played on.
func (ti *keyboard) start() {
	os.Stdout.WriteString(keyboardOn)
	go ti.poll()
}

// stop undoes start. Call it before leaving that screen.
func (ti *keyboard) stop() {
	os.Stdout.WriteString(keyboardOff)
}

// Shutdown restores the terminal state.
func (ti *keyboard) Shutdown() {
	term.Restore(int(os.Stdin.Fd()), ti.oldState)
}

func (ti *keyboard) poll() {
	buf := make([]byte, 32)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			time.Sleep(1 * time.Millisecond)
			continue
		}

		ti.mu.Lock()
		ti.feed(buf[:n])
		ti.mu.Unlock()
	}
}

// feed decodes raw terminal input. Call it with mu held.
func (ti *keyboard) feed(data []byte) {
	if len(ti.partial) > 0 {
		data = append(ti.partial, data...)
		ti.partial = nil
	}

	for len(data) > 0 {
		if !bytes.HasPrefix(data, []byte("\033[")) {
			ti.seen(legacyKey(data[0]))
			data = data[1:]
			continue
		}

		// Escape sequence: parameters, then one final byte
		end := bytes.IndexFunc(data[2:], func(r rune) bool { return r >= '@' && r <= '~' })
		if end < 0 {
			if len(data) < 64 {
				ti.partial = append([]byte(nil), data...)
			}
			return
		}
		ti.sequence(string(data[2:2+end]), data[2+end])
		data = data[2+end+1:]
	}
}

// sequence handles one complete escape sequence, ignoring those that are not keys.
func (ti *keyboard) sequence(params string, final byte) {
	switch final {
	case 'O': // Focus lost
		clear(ti.held)
		return
	case 'u':
		if flags, ok := strings.CutPrefix(params, "?"); ok {
			// Answer to our query
			n, _ := strconv.Atoi(flags)
			ti.kitty = n&kittyEventTypes != 0
			return
		}
	}

	// key[:alternates];modifiers[:event]
	code, rest, _ := strings.Cut(params, ";")
	mods, _, _ := strings.Cut(rest, ";")
	mods, event, _ := strings.Cut(mods, ":")

	var key input.Key
	switch final {
	case 'A':
		key = input.KeyUp
	case 'B':
		key = input.KeyDown
	case 'C':
		key = input.KeyRight
	case 'D':
		key = input.KeyLeft
	case 'u':
		code, _, _ = strings.Cut(code, ":")
		n, _ := strconv.Atoi(code)
		mod, _ := strconv.Atoi(mods)
		if n == 'c' && mod > 0 && (mod-1)&kittyModCtrl != 0 {
			// Ctrl+C no longer arrives as a plain byte
			n = 27
		}
		key = kittyKey(n)
	}
	if key == 0 {
		return
	}

	if !ti.kitty {
		ti.seen(key)
	} else if event == strconv.Itoa(kittyRelease) {
		ti.held[key] = false
	} else {
		if !ti.held[key] {
			ti.pendingPressed[key] = true
		}
		ti.held[key] = true
	}
}

// seen registers a key on a terminal that only reports presses and auto-repeat.
func (ti *keyboard) seen(key input.Key) {
	if key == 0 {
		return
	}
	if time.Since(ti.lastSeen[key]) > 150*time.Millisecond {
		ti.pendingPressed[key] = true
	}
	ti.lastSeen[key] = time.Now()
}

func legacyKey(b byte) input.Key {
	switch b {
	case 'w', 'W':
		return input.KeyW
	case 'a', 'A':
		return input.KeyA
	case 's', 'S':
		return input.KeyS
	case 'd', 'D':
		return input.KeyD
	case ' ':
		return input.KeySpace
	case '\r', '\n':
		return input.KeyEnter
	case 3, 27: // Ctrl+C, ESC
		return input.KeyEscape
	}
	return 0
}

func kittyKey(code int) input.Key {
	switch code {
	case 57441:
		return input.KeyLeftShift
	case 57447:
		return input.KeyRightShift
	}
	if code > 0 && code < 128 {
		return legacyKey(byte(code))
	}
	return 0
}

// KeyDown returns true if the key is currently held down.
func (ti *keyboard) KeyDown(key input.Key) bool {
	ti.mu.Lock()
	defer ti.mu.Unlock()
	if ti.kitty {
		// pressed covers a tap that went down and up between two frames
		return ti.held[key] || ti.pressed[key]
	}
	return time.Since(ti.lastSeen[key]) < 150*time.Millisecond
}
