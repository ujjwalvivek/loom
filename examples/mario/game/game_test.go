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
