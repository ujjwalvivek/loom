package engine

import (
	"github.com/ujjwalvivek/loom/audio"
	"github.com/ujjwalvivek/loom/ecs"
	"github.com/ujjwalvivek/loom/input"
	"github.com/ujjwalvivek/loom/perf"
	"github.com/ujjwalvivek/loom/physics"
)

type Context struct {
	Draw    Canvas
	Camera  *Camera
	Physics *physics.PhysicsSystem
	Audio   *audio.AudioSystem
	Input   *input.InputState
	ECS     *ecs.World
	Perf    *perf.PerfSystem
	Scene   *SceneManager
	Time    float64 // seconds since the game started
}

// NewContext sets up everything but Draw, which the front end provides.
func NewContext() *Context {
	ctx := &Context{
		Camera:  NewCamera(),
		Physics: physics.NewPhysicsSystem(),
		Audio:   audio.NewAudioSystem(),
		ECS:     ecs.NewWorld(),
		Perf:    perf.NewPerfSystem(),
	}
	ctx.Scene = NewSceneManager(ctx)
	return ctx
}
