// Package engine is the part of loom that every game shares, whether it runs in a
// window or a terminal. Start a game with window.Run or term.Run.
package engine

import (
	"runtime/debug"
	"time"

	"github.com/ujjwalvivek/loom/input"
	"github.com/ujjwalvivek/loom/loop"
	loommath "github.com/ujjwalvivek/loom/math"
)

// FrontEnd puts a game in front of a player. Besides these methods it provides the
// context's Canvas.
type FrontEnd interface {
	// Poll passes on the input that arrived since the last frame. It returns false
	// when the player wants to quit.
	Poll(is *input.InputSystem) bool
	// Begin prepares the canvas for a new frame.
	Begin()
	// Present shows the finished frame.
	Present(ctx *Context)
}

// RunWith runs a game on a front end until the player quits or no scene is left.
// Games call window.Run or term.Run instead.
func RunWith(ctx *Context, frontEnd FrontEnd, initialScene Scene, config Config) {
	// Configure initial dynamic GC parameters
	if config.GC.GOGC > 0 {
		debug.SetGCPercent(config.GC.GOGC)
	}
	if config.GC.GoMemLimit > 0 {
		debug.SetMemoryLimit(config.GC.GoMemLimit * 1024 * 1024) // MB to Bytes
	}

	inputSys := input.NewInputSystem()
	ctx.Input = inputSys.Snapshot()
	ctx.Camera.Pos = loommath.Vec2{X: float32(config.Width) / 2, Y: float32(config.Height) / 2}

	// Start physics thread goroutine (180 Hz target rate for low-latency platforming)
	physicsClose := make(chan struct{})
	go ctx.Physics.Start(180, physicsClose)
	defer close(physicsClose)

	// Load initial scene
	ctx.Scene.Push(initialScene)

	frames := loop.New(config.TargetFPS)
	frames.Reset()
	start := time.Now()

	// Main execution loop
	for frontEnd.Poll(inputSys) {
		// Pick up the latest physics snapshot
		ctx.Physics.Sync()

		// Update actions and snapshot input state for the current frame
		inputSys.UpdateActions()
		ctx.Input = inputSys.Snapshot()

		// Advance timer
		_, dt, _ := frames.Tick()
		ctx.Time = time.Since(start).Seconds()
		ctx.Perf.AddFrame(dt)

		// Update active scene
		currentScene := ctx.Scene.Current()
		if currentScene == nil {
			break
		}
		ctx.Camera.Update(dt)
		currentScene.Update(ctx, dt)

		frontEnd.Begin()
		currentScene.Render(ctx)
		frontEnd.Present(ctx)

		// Transition transient input states
		inputSys.PostUpdate()

		// Hold the frame until TargetFPS allows the next one
		frames.Wait()
	}

	// Unload all scenes on shutdown
	for ctx.Scene.Current() != nil {
		ctx.Scene.Pop()
	}
}
