package game

import (
	"testing"
	"time"

	"github.com/ujjwalvivek/loom/audio"
	"github.com/ujjwalvivek/loom/ecs"
	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/input"
	loommath "github.com/ujjwalvivek/loom/math"
	"github.com/ujjwalvivek/loom/physics"
)

func TestRestartLeavesNothingBehind(t *testing.T) {
	ctx := &engine.Context{
		Physics: physics.NewPhysicsSystem(),
		Audio:   &audio.AudioSystem{},
		ECS:     ecs.NewWorld(),
	}
	done := make(chan struct{})
	defer close(done)
	go ctx.Physics.Start(180, done)

	bodies := func() int {
		// Let physics apply the queued commands, then take a snapshot made after that
		for until := time.Now().Add(100 * time.Millisecond); time.Now().Before(until); {
			ctx.Physics.UpdateState(<-ctx.Physics.StateChan)
		}
		return len(ctx.Physics.Query(loommath.Rect{X: -1e6, Y: -1e6, W: 2e6, H: 2e6}))
	}

	s := &MarioScene{}
	s.Load(ctx)
	want := bodies()
	entity := s.player.Entity

	for i := 0; i < 3; i++ {
		s.triggerDeath(ctx)
		s.Unload(ctx)
		if got := bodies(); got != 0 {
			t.Fatalf("%d bodies left after unload", got)
		}
		if ecs.Get[ecs.Position](ctx.ECS, entity) != nil {
			t.Fatal("old player still in the ECS")
		}
		s.Load(ctx)
		if got := bodies(); got != want {
			t.Fatalf("restart %d: %d bodies, want %d", i+1, got, want)
		}
		entity = s.player.Entity
	}
}

func TestFastFallStomps(t *testing.T) {
	const dt = 1.0 / 60
	land := func(feetIntoGoomba, fallSpeed float32) (stomped, playerAlive bool) {
		ctx := &engine.Context{Physics: physics.NewPhysicsSystem(), Audio: &audio.AudioSystem{}, ECS: ecs.NewWorld()}
		goomba := SpawnGoomba(ctx, loommath.Vec2{X: 600, Y: 400})
		player := SpawnPlayer(ctx, loommath.Vec2{X: 600, Y: 400 - 38 + feetIntoGoomba})
		player.Velocity.Y = fallSpeed
		UpdateEntities(ctx, &Level{}, player, []*Goomba{goomba}, dt)
		return !goomba.Alive, player.Alive
	}
	for depth := float32(7); depth <= 20; depth++ { // 800 is 13 pixels a frame
		if stomped, alive := land(depth, 800); !stomped || !alive {
			t.Errorf("%v pixels in: stomped %v, player alive %v", depth, stomped, alive)
		}
	}
	if stomped, alive := land(25, 0); stomped || alive {
		t.Errorf("walking into a goomba: stomped %v, player alive %v", stomped, alive)
	}
}

func TestHeldJumpTakesOffOnce(t *testing.T) {
	ctx := &engine.Context{Physics: physics.NewPhysicsSystem(), Audio: &audio.AudioSystem{}, ECS: ecs.NewWorld()}
	done := make(chan struct{})
	defer close(done)
	go ctx.Physics.Start(180, done)

	s := &MarioScene{}
	s.Load(ctx)
	s.state = StatePlaying
	keys := input.NewInputSystem()

	const dt = 1.0 / 60
	jumps, lastJump := 0, -100
	floor, top := float32(0), float32(1e6)
	frames := time.NewTicker(time.Second / 60)
	defer frames.Stop()
	for frame := 0; frame < 150; frame++ {
		if frame == 60 { // on the ground by now
			floor = ecs.Get[ecs.Position](ctx.ECS, s.player.Entity).Y
			keys.SetKey(input.KeySpace, true)
		}
		ctx.Physics.Sync()
		ctx.Input = keys.Snapshot()
		wasGrounded := s.player.IsGrounded
		s.Update(ctx, dt)
		keys.PostUpdate()
		if frame >= 60 && wasGrounded {
			if frame-lastJump < 10 {
				t.Errorf("took off again %d frames after the last jump", frame-lastJump)
			}
			jumps, lastJump = jumps+1, frame
		}
		top = min(top, ecs.Get[ecs.Position](ctx.ECS, s.player.Entity).Y)
		<-frames.C
	}
	if jumps < 2 {
		t.Errorf("%d jumps while holding the key, want at least 2", jumps)
	}
	t.Logf("%d jumps, %.0f pixels high", jumps, floor-top)
}
