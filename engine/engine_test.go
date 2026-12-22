package engine

import (
	"testing"
	"time"
)

func TestLoopWaitHoldsTargetFPS(t *testing.T) {
	loop := NewLoop(100)
	loop.Reset()
	loop.Wait() // sets the first deadline

	start := time.Now()
	for i := 0; i < 30; i++ {
		time.Sleep(2 * time.Millisecond) // frame work
		loop.Wait()
	}
	// Only the lower bound is exact, a busy machine can always be slower
	if got := time.Since(start); got < 295*time.Millisecond || got > 600*time.Millisecond {
		t.Errorf("30 frames at 100 FPS took %v, want about 300ms", got)
	}
}

func TestLoopWaitDoesNotRushAfterStall(t *testing.T) {
	loop := NewLoop(100)
	loop.Wait()
	time.Sleep(100 * time.Millisecond)
	loop.Wait() // late, starts over

	start := time.Now()
	loop.Wait()
	if got := time.Since(start); got < 8*time.Millisecond {
		t.Errorf("frame after a stall took %v, want about 10ms", got)
	}
}
