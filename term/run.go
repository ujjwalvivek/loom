// Package term runs a game in a truecolor terminal. It needs no C libraries.
package term

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/input"
)

// Run plays the scene in the terminal until the player presses Esc or Ctrl+C.
// The screen is Config.Columns characters wide.
func Run(scene engine.Scene, config engine.Config) {
	// Wait for the sound device first, so anything it prints comes before the game
	// takes over the screen
	ctx := engine.NewContext()
	select {
	case <-ctx.Audio.Ready():
	case <-time.After(2 * time.Second):
	}

	keys, err := newKeyboard()
	if err != nil {
		log.Fatalln("This game needs an interactive terminal:", err)
	}
	fmt.Print("\033]0;" + config.Title + "\007") // window title
	screen := newScreen(config, ctx.Camera)
	defer keys.Shutdown()
	defer openTerminal(screen, keys)()
	ctx.Draw = screen

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	engine.RunWith(ctx, &frontEnd{screen: screen, keys: keys, quit: quit}, scene, config)
}

// openTerminal takes over the terminal and returns the function that gives it back.
func openTerminal(screen *Screen, keys *keyboard) (closeTerminal func()) {
	screen.Open()
	keys.start()
	return func() {
		keys.stop()
		screen.Shutdown()
	}
}

type frontEnd struct {
	screen *Screen
	keys   *keyboard
	held   heldKeys
	quit   <-chan os.Signal
}

func (f *frontEnd) Poll(is *input.InputSystem) bool {
	select {
	case <-f.quit:
		return false
	default:
	}
	f.keys.Update()
	f.held.pass(f.keys, is)
	return !f.keys.KeyDown(input.KeyEscape)
}

func (f *frontEnd) Begin() {
	f.screen.SetUISpace(false)
}

func (f *frontEnd) Present(*engine.Context) {
	f.screen.Present()
}

// keySource is what heldKeys needs of a keyboard.
type keySource interface {
	KeyDown(key input.Key) bool
	KeyPressed(key input.Key) bool
}

// terminalKeys are the keys a terminal can report.
var terminalKeys = [...]input.Key{
	input.KeyW, input.KeyA, input.KeyS, input.KeyD,
	input.KeyUp, input.KeyDown, input.KeyLeft, input.KeyRight,
	input.KeySpace, input.KeyEnter, input.KeyEscape,
	input.KeyLeftShift, input.KeyRightShift,
}

// heldKeys turns what a terminal says about its keys into presses and releases.
type heldKeys struct {
	down  [len(terminalKeys)]bool
	early [len(terminalKeys)]bool // seen down before its press arrived, which Windows can do
}

func (h *heldKeys) pass(keys keySource, is *input.InputSystem) {
	for i, key := range terminalKeys {
		pressed, down := keys.KeyPressed(key), keys.KeyDown(key)
		switch {
		case pressed && !h.early[i], down && !h.down[i]:
			is.SetKey(key, true)
			h.early[i] = !pressed
			h.down[i] = true
		case pressed:
			h.early[i] = false // the press we already passed on
		case !down && h.down[i]:
			is.SetKey(key, false)
			h.down[i], h.early[i] = false, false
		}
	}
}
