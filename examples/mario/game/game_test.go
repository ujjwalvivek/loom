package game

import (
	"testing"
	"time"

	"github.com/ujjwalvivek/loom/audio"
	"github.com/ujjwalvivek/loom/ecs"
	"github.com/ujjwalvivek/loom/engine"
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
