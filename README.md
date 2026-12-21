# Loom Engine

Loom is a lightweight, concurrent, custom 2D game engine in Go. Built to explore concurrent game system architectures, custom DSP audio synthesis, and real-time garbage collection tuning in a performance-critical game loop. Third in a series alongside Journey (Rust/WASM) and TinyTS (TypeScript).

Loom is built directly on top of **OpenGL 3.3** for graphics, **GLFW 3.3** for window management and inputs, and **Oto v3** for low-level audio streaming. It's concurrent. It's fast. It's bloat-free. It's minimal by design, you get the core systems and add what you need on top.

> Since the engine uses OpenGL and GLFW, your system needs to support graphics rendering. On Windows, building the graphical example from source requires a C compiler for GLFW (the release workflow uses MinGW). The pre-built binaries do not require a compiler. Make sure you have Go installed (version 1.25 or newer is recommended).

## Philosophy

Loom is built around **systems talking to each other**.

Physics and audio each run in their own goroutine. The main loop handles input, game code, and rendering, and talks to the other two only through channels: commands go out, and physics snapshots come back. The three share no mutable state. GC is tunable, short-pause, and cooperative. `GOGC` and `GOMEMLIMIT` are first-class knobs exposed in engine config. The perf system marks the frames in which a GC cycle finished on the frame time chart. You can watch the GC respond to tuning in real time.

## What Works Today

* **A window or a terminal.** Write a scene once and start it with `window.Run` or `term.Run`. It draws with the same calls in both, and the terminal scales it to its columns.
* **A terminal build with no C in it.** With `CGO_ENABLED=0` it needs only Go to build, on Windows too, and gives one static binary that runs on a bare Linux server, so you can play it over SSH. On Linux that build has no sound.
* **Physics and audio on their own goroutines.** Go's race detector runs in CI.
* **A live look at Go's runtime.** Press `F3` in the window build to see frame times, GC marks, and the heap, and to change `GOGC` and `GOMEMLIMIT` while you play. The engine allocates nothing per frame itself.

```go
func (g *Game) Render(ctx *engine.Context) {
	ctx.Draw.Clear(sky)
	ctx.Draw.Rect(g.pos, size, color)
	ctx.Draw.SetUISpace(true)
	ctx.Draw.Text("SCORE 120", math.Vec2{X: 16, Y: 16}, 14, white)
}

func main() {
	window.Run(&Game{}, engine.Config{Width: 640, Height: 360, Title: "My game"})
	// or, from a program that never imports window: term.Run(&Game{}, ...)
}
```

The Mario demo works this way: `examples/mario/game` holds the level, the rules, the sounds, and a look for each screen, and `examples/mario` and `examples/mario-term` only start it.

Not there yet: sprite sheets and gamepads.

## Engine Architecture & Features

### Concurrency Model

Loom decouples rendering from simulation and audio by giving physics and audio a long-lived goroutine each. Data crosses between them only as channel messages and recycled state snapshots.

```text
Main OS Thread
    ├── GLFW Polling & Window Context
    ├── Render Pipeline (Strict OpenGL 3.3 Core Profile)
    └── Orchestrator
         ├── Scene Update (your game code)
         └── Telemetry & Debug Overlays

Physics Thread (goroutine)
    ← Listens on Command channel (add/remove/velocity)
    → Pushes PhysicsState snapshots, newest only, and reuses the old ones

Audio Thread (goroutine)
    ← Listens on discrete Event channel (play/stop/sequence)
    → Streams Float32 PCM directly to the hardware buffer
```

### State Synchronization

Physics runs at 180 Hz and copies its state into a snapshot after every tick. The channel to the main loop holds one snapshot, and a newer one replaces it, so a frame always draws the latest state. Used snapshots go back to physics to be filled again.

### Subsystems

The engine is broken down into small, focused modules under the root directory:

* **`engine/`**: What every game shares: scenes, the context, the camera, the main loop, and the `Canvas` that scenes draw on. It has no C dependencies.
* **`window/`**: Runs a game in a GLFW window, with the `F3` panel.
* **`term/`**: Runs a game in a truecolor terminal. Half-block cells give two pixels per character, and only the cells that changed are written.
* **`renderer/`**: An OpenGL 3.3 batch renderer, the canvas of a window. It batches sprites, textured shapes, and solids into a single draw call where possible. Textures, sprites, and post effects only exist here, so reach them with `window.Renderer(ctx)`. Bloom, vignette, film grain, and color grading are settings on its `PostFX`, and `renderer.NoPostFX` turns them off.
* **`physics/`**: An AABB swept-collision physics system. It uses a **multi-pass sliding solver** (up to 4 passes per tick). When a player jumps or runs into a wall, it slides their velocity vector smoothly along the surface rather than stopping them dead in their tracks, making it ideal for snappy platformer movement. Snapshots carry each body's speed and the sides it touches, so a game can ask whether it stands on something. Gravity is up to the game.
* **`audio/`**: A retro-themed procedural audio system. It features a chiptune synthesizer supporting square, triangle, sawtooth, sine, and noise generators. Sound effects utilize custom ADSR envelopes, and background music is driven by a programmable step sequencer. Without a sound device, games run in silence.
* **`ecs/`**: A lightweight Entity Component System (ECS). Any Go struct can be a component, and a few common ones, like positions and velocities, come built in. It can run systems in parallel batches (`World.RunSystems`), but the main loop does not call it for you.
* **`input/`**: Keyboard and mouse state, with its own key names, to poll held keys or catch discrete keypresses. It does not depend on GLFW, so the terminal build uses the same keys.
* **`loop/`**: Frame timing and pacing, shared by both builds.
* **`math/`**: Standard 2D vector and rectangle math structures, plus a linear feedback shift register (LFSR) for retro noise generation.
* **`perf/`**: Frame and GC measurements, and the `F3` panel that shows them.
* **`font/`**: The 5x7 pixel font behind `Text` and the `F3` panel.

### Garbage Collection Telemetry

Go's GC is treated as a tunable engine feature.

* **Non-STW Polling:** GC cycles and pause times are read with `runtime/metrics` and `debug.ReadGCStats`, avoiding the Stop-The-World penalty of `runtime.ReadMemStats`.
* **Live Tuning:** The debug overlay plots frame times and marks each frame in which a GC cycle finished in red. `debug.SetGCPercent` and `debug.SetMemoryLimit` are wired to keys, with a slider showing each value, so you can balance memory use against pauses while the game runs. Press `F3` to open the overlay, then `F5`/`F6` to lower or raise `GOGC` and `F7`/`F8` to lower or raise `GOMEMLIMIT`.

## Current Roadmap

The core systems work, and the following features are pending implementation:

1. **Texture and Sprites Atlases (`renderer/sprite.go`)**:
   * UV transform slicing for parsing `.png` sprite sheets, allowing the migration from procedural geometry to standard pixel-art assets.
2. **Dedicated Scene State (`scene/`)**:
   * Extracting scene management into an isolated package with visual transition buffers (e.g., crossfades, push/pop cut effects).
3. **Gamepad Polling (`input/gamepad.go`)**:
   * Implementing joystick axis deadzones and mapping.
4. **File Cleanup**:
   * Some planned independent files were skipped and their logic was just shoved into the main package files to save time:
     * audio/mixer.go: Doesn't exist. The volume groups and distance-attenuation panning logic are currently just baked directly into synth.go and audio.go.
     * physics/layers.go: Doesn't exist. The 32-bit collision layer mask checks are just a small helper in world.go.

## Install Examples

### Quick Install (any platform)

Pre-built binaries for all platforms are available on the [GitHub Releases](https://github.com/ujjwalvivek/loom/releases) and [Downloads Page](https://loom.ujjwalvivek.com).

**Unix** (Linux, macOS, WSL):

```sh
curl -sS https://raw.githubusercontent.com/ujjwalvivek/loom/main/examples/scripts/install.sh | sh
loom-mario-term
```

**Windows** (PowerShell):

```powershell
irm https://raw.githubusercontent.com/ujjwalvivek/loom/main/examples/scripts/install.ps1 | iex
loom-mario-term
```

**Go Install** (Requires Go 1.25+):

```sh
go install github.com/ujjwalvivek/loom/examples/mario-term@latest
mario-term

# Or install and run the graphical example:
go install github.com/ujjwalvivek/loom/examples/mario@latest
mario
```

`go install` names the binaries after their package directories (`mario-term` and `mario`; `.exe` on Windows). The installers above use the `loom-mario-term` release name.

**Install From Source**:

```sh
git clone https://github.com/ujjwalvivek/loom.git && cd loom

# Build terminal version (with sound, needs the ALSA headers on Linux):
go build -o loom-mario-term ./examples/mario-term
./loom-mario-term

# Or build it with no C dependencies (static, no sound on Linux):
CGO_ENABLED=0 go build -o loom-mario-term ./examples/mario-term

# Build GUI version (needs GLFW and OpenGL3.3 deps):
go build -o loom-mario ./examples/mario
./loom-mario
```

The Linux release binaries with sound, and the window build, need glibc 2.34 or newer (Debian 12, Ubuntu 22.04). `loom-mario-term-static` runs on anything older, and the install script picks it when it has to.

To play over SSH, copy the static build to the server and run `ssh -t your-server ./loom-mario-term`. It needs a truecolor terminal of at least 120 by 36.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE).
