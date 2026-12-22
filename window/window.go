// Package window runs a game in a desktop window, drawn with OpenGL.
package window

import (
	"log"
	"runtime"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/input"
	"github.com/ujjwalvivek/loom/perf"
	"github.com/ujjwalvivek/loom/renderer"
)

// Run opens a window and plays the scene in it until the window closes.
// F3 shows the performance panel.
func Run(scene engine.Scene, config engine.Config) {
	// Lock main thread for GLFW and OpenGL context (mandatory)
	runtime.LockOSThread()

	// Initialize GLFW
	if err := glfw.Init(); err != nil {
		log.Fatalln("Failed to initialize GLFW:", err)
	}
	defer glfw.Terminate()

	// Window Hints (OpenGL 3.3 Core Profile)
	glfw.WindowHint(glfw.Resizable, glfw.False)
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	// Create GLFW Window
	window, err := glfw.CreateWindow(config.Width, config.Height, config.Title, nil, nil)
	if err != nil {
		log.Fatalln("Failed to create GLFW window:", err)
	}
	defer window.Destroy()

	if len(config.Icon) > 0 {
		window.SetIcon(config.Icon)
	}

	window.MakeContextCurrent()

	// Initialize OpenGL bindings
	if err := gl.Init(); err != nil {
		log.Fatalln("Failed to initialize OpenGL bindings:", err)
	}

	// Enable alpha blending for transparent sprites
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

	// Disable VSync, frames are paced to TargetFPS by the main loop
	glfw.SwapInterval(0)

	if config.TargetFPS <= 0 {
		config.TargetFPS = 60
	}
	ctx := engine.NewContext()
	draw := renderer.NewRenderSystem(int32(config.Width), int32(config.Height), ctx.Camera)
	ctx.Draw = draw

	engine.RunWith(ctx, &frontEnd{
		window:    window,
		draw:      draw,
		targetFPS: config.TargetFPS,
		showPanel: config.GC.PauseAnnotations,
	}, scene, config)
}

// Renderer returns the OpenGL renderer behind ctx.Draw, for what only a window can do:
// textures, sprites and post effects. It is nil when the game runs somewhere else.
func Renderer(ctx *engine.Context) *renderer.RenderSystem {
	draw, _ := ctx.Draw.(*renderer.RenderSystem)
	return draw
}

type frontEnd struct {
	window    *glfw.Window
	draw      *renderer.RenderSystem
	listening bool
	targetFPS int
	showPanel bool
}

func (f *frontEnd) Poll(is *input.InputSystem) bool {
	if !f.listening {
		listen(f.window, is)
		f.listening = true
	}
	// Poll window events (must occur on the main thread)
	glfw.PollEvents()
	return !f.window.ShouldClose()
}

func (f *frontEnd) Begin() {
	f.draw.Begin()
}

func (f *frontEnd) Present(ctx *engine.Context) {
	if ctx.Input.KeyPressed(input.KeyF3) {
		f.showPanel = !f.showPanel
	}
	if f.showPanel {
		// Dynamic GC parameter tuning, only while the panel is on screen
		stats := ctx.Perf.GetStats()
		tuneGC(ctx.Perf, ctx.Input.KeyPressed, stats)

		f.draw.SetUISpace(true)
		width, height := f.draw.Size()
		perf.RenderOverlay(f.draw, ctx.Perf, stats, f.targetFPS, width, height)
	}
	f.draw.End(float32(glfw.GetTime()))
	f.window.SwapBuffers()
}
