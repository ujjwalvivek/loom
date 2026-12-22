//go:build !windows

package term

import (
	"io"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/ujjwalvivek/loom/input"
)

func newTestKeyboard() *keyboard {
	return &keyboard{
		lastSeen:       make(map[input.Key]time.Time),
		pressed:        make(map[input.Key]bool),
		pendingPressed: make(map[input.Key]bool),
		held:           make(map[input.Key]bool),
	}
}

func TestKittyHoldAndRelease(t *testing.T) {
	ti := newTestKeyboard()
	ti.feed([]byte("\033[?11u")) // the terminal's answer
	if !ti.kitty {
		t.Fatal("kitty mode not detected")
	}

	ti.feed([]byte("\033[C\033[57441;2u\033[100;2u"))
	time.Sleep(200 * time.Millisecond) // longer than the fallback's 150ms, before any auto-repeat
	for _, key := range []input.Key{input.KeyRight, input.KeyLeftShift, input.KeyD} {
		if !ti.KeyDown(key) {
			t.Errorf("key %d dropped while held", key)
		}
	}

	ti.Update()
	ti.feed([]byte("\033[1;1:2C")) // auto-repeat
	ti.Update()
	if ti.KeyPressed(input.KeyRight) {
		t.Error("auto-repeat counted as a new press")
	}
	ti.feed([]byte("\033[1;129:3C")) // release, with num lock on
	if ti.KeyDown(input.KeyRight) {
		t.Error("key still down after release")
	}
	ti.feed([]byte("\033[O"))
	if ti.KeyDown(input.KeyD) {
		t.Error("key still down after losing focus")
	}
}

func TestKittyTapBetweenFrames(t *testing.T) {
	ti := newTestKeyboard()
	ti.feed([]byte("\033[?11u"))
	ti.feed([]byte("\033[32u\033[32;1:3u"))
	ti.Update()
	if !ti.KeyPressed(input.KeySpace) || !ti.KeyDown(input.KeySpace) {
		t.Error("tap not seen")
	}
	ti.Update()
	if ti.KeyDown(input.KeySpace) {
		t.Error("key still down after a tap")
	}
}

func TestKittyQuitKeys(t *testing.T) {
	for seq, want := range map[string]bool{
		"\033[27u":     true,  // Esc
		"\033[99;5u":   true,  // Ctrl+C
		"\033[99;133u": true,  // Ctrl+C, num lock on
		"\033[99u":     false, // c
		"\033[99;2u":   false, // Shift+C
	} {
		ti := newTestKeyboard()
		ti.feed([]byte("\033[?11u" + seq))
		if got := ti.KeyDown(input.KeyEscape); got != want {
			t.Errorf("%q: quit %v, want %v", seq, got, want)
		}
	}
}

func TestPlainTerminal(t *testing.T) {
	ti := newTestKeyboard()
	ti.feed([]byte("d \033["))
	ti.feed([]byte("1;2C\033[3~\033[I\033[O")) // Shift+Right split over two reads, Delete, focus in and out
	ti.Update()
	for _, key := range []input.Key{input.KeyD, input.KeySpace, input.KeyRight} {
		if !ti.KeyPressed(key) || !ti.KeyDown(key) {
			t.Errorf("key %d not seen", key)
		}
	}
	if ti.KeyDown(input.KeyEscape) {
		t.Error("an escape sequence was read as the Esc key")
	}
	ti.feed([]byte("\033"))
	if !ti.KeyDown(input.KeyEscape) {
		t.Error("Esc not seen")
	}
}

// Terminals keep the keyboard protocol separately for the main and the alternate screen.
// With it on for the wrong one, releases never arrive and keys stay down.
func TestKeyboardProtocolIsOnTheGameScreen(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	closeTerminal := openTerminal(&Screen{}, newTestKeyboard())
	os.Stdout.WriteString("GAME")
	closeTerminal()
	os.Stdout = stdout
	w.Close()
	out, _ := io.ReadAll(r)

	screen, asked := "main", false
	on := map[string]int{}
	for _, code := range regexp.MustCompile(`\x1b\[[?><]?[0-9]*[a-z]|GAME`).FindAllString(string(out), -1) {
		switch code {
		case "\033[?1049h":
			screen = "alternate"
		case "\033[?1049l":
			screen = "main"
		case "\033[>11u":
			on[screen]++
		case "\033[<u":
			on[screen]--
		case "\033[?u":
			asked = on[screen] == 1
		case "GAME":
			if screen != "alternate" || on["alternate"] != 1 || !asked {
				t.Errorf("game runs on the %s screen with protocol %v, asked %v", screen, on, asked)
			}
		}
	}
	if screen != "main" || on["main"] != 0 || on["alternate"] != 0 {
		t.Errorf("left on the %s screen with protocol %v", screen, on)
	}
}
