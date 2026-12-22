package engine

import (
	"slices"
	"testing"

	"github.com/ujjwalvivek/loom/audio"
	"github.com/ujjwalvivek/loom/ecs"
	"github.com/ujjwalvivek/loom/input"
	loommath "github.com/ujjwalvivek/loom/math"
	"github.com/ujjwalvivek/loom/perf"
	"github.com/ujjwalvivek/loom/physics"
)

// recorder is a front end and a scene that note what happens to them.
type recorder struct {
	calls  []string
	frames int
	camera loommath.Vec2
	jumped bool
}

func (r *recorder) note(call string) { r.calls = append(r.calls, call) }

func (r *recorder) Poll(is *input.InputSystem) bool {
	r.note("poll")
	is.SetKey(input.KeySpace, r.frames == 1)
	r.frames++
	return r.frames <= 3
}
func (r *recorder) Begin()           { r.note("begin") }
func (r *recorder) Present(*Context) { r.note("present") }

func (r *recorder) Load(ctx *Context) {
	r.note("load")
	r.camera = ctx.Camera.Pos
}
func (r *recorder) Update(ctx *Context, dt float32) {
	r.note("update")
	r.jumped = r.jumped || ctx.Input.KeyPressed(input.KeySpace)
}
func (r *recorder) Render(*Context) { r.note("render") }
func (r *recorder) Unload(*Context) { r.note("unload") }

func testContext() *Context {
	ctx := &Context{
		Camera:  NewCamera(),
		Physics: physics.NewPhysicsSystem(),
		Audio:   &audio.AudioSystem{}, // silent, opens no device
		ECS:     ecs.NewWorld(),
		Perf:    perf.NewPerfSystem(),
	}
	ctx.Scene = NewSceneManager(ctx)
	return ctx
}

func TestRunWith(t *testing.T) {
	r := &recorder{}
	RunWith(testContext(), r, r, Config{Width: 640, Height: 360, TargetFPS: 200})

	frame := []string{"poll", "update", "begin", "render", "present"}
	want := slices.Concat([]string{"load"}, frame, frame, frame, []string{"poll", "unload"})
	if !slices.Equal(r.calls, want) {
		t.Errorf("got %v, want %v", r.calls, want)
	}
	if r.camera != (loommath.Vec2{X: 320, Y: 180}) {
		t.Errorf("camera starts at %v, want the middle of the screen", r.camera)
	}
	if !r.jumped {
		t.Error("the scene did not see the key press")
	}
}

type quitter struct{ recorder }

func (q *quitter) Update(ctx *Context, dt float32) { ctx.Scene.Pop() }
func (q *quitter) Poll(*input.InputSystem) bool    { q.frames++; return q.frames < 100 }

func TestRunWithStopsWithoutScenes(t *testing.T) {
	q := &quitter{}
	RunWith(testContext(), q, q, Config{Width: 640, Height: 360, TargetFPS: 200})
	if q.frames != 2 {
		t.Errorf("ran %d frames after the last scene ended, want it to stop at once", q.frames-1)
	}
}
