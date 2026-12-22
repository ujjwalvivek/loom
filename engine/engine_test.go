package engine

import (
	"math"
	"runtime/debug"
	"testing"
	"time"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/ujjwalvivek/loom/perf"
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

func TestTuneGC(t *testing.T) {
	oldGOGC := debug.SetGCPercent(100)
	oldLimit := debug.SetMemoryLimit(256 << 20)
	defer debug.SetGCPercent(oldGOGC)
	defer debug.SetMemoryLimit(oldLimit)

	ps := perf.NewPerfSystem()
	press := func(key glfw.Key) {
		tuneGC(ps, func(k glfw.Key) bool { return k == key }, ps.GetStats())
	}
	check := func(what string, gogc int, limitMB float32) {
		t.Helper()
		if s := ps.GetStats(); s.GOGCPercent != gogc || s.GOMemLimitMB != limitMB {
			t.Errorf("%s: GOGC %d, limit %v MB, want %d and %v MB", what, s.GOGCPercent, s.GOMemLimitMB, gogc, limitMB)
		}
	}

	check("start", 100, 256)
	press(glfw.KeyF6)
	check("F6", 110, 256)
	press(glfw.KeyF5)
	press(glfw.KeyF5)
	check("F5 twice", 90, 256)
	press(glfw.KeyF8)
	check("F8", 90, 272)
	press(glfw.KeyF7)
	press(glfw.KeyF7)
	check("F7 twice", 90, 240)
	press(glfw.KeyRight)
	check("arrow key", 90, 240)

	debug.SetMemoryLimit(math.MaxInt64)
	press(glfw.KeyF6)
	if got := debug.SetMemoryLimit(-1); got != math.MaxInt64 {
		t.Errorf("changing GOGC set a memory limit of %d", got)
	}
	press(glfw.KeyF7)
	check("F7 with no limit set", 100, 512)
}
