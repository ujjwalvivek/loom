package engine

import (
	"math"
	"runtime/debug"
	"testing"

	"github.com/ujjwalvivek/loom/input"
	"github.com/ujjwalvivek/loom/perf"
)

func TestTuneGC(t *testing.T) {
	oldGOGC := debug.SetGCPercent(100)
	oldLimit := debug.SetMemoryLimit(256 << 20)
	defer debug.SetGCPercent(oldGOGC)
	defer debug.SetMemoryLimit(oldLimit)

	ps := perf.NewPerfSystem()
	press := func(key input.Key) {
		tuneGC(ps, func(k input.Key) bool { return k == key }, ps.GetStats())
	}
	check := func(what string, gogc int, limitMB float32) {
		t.Helper()
		if s := ps.GetStats(); s.GOGCPercent != gogc || s.GOMemLimitMB != limitMB {
			t.Errorf("%s: GOGC %d, limit %v MB, want %d and %v MB", what, s.GOGCPercent, s.GOMemLimitMB, gogc, limitMB)
		}
	}

	check("start", 100, 256)
	press(input.KeyF6)
	check("F6", 110, 256)
	press(input.KeyF5)
	press(input.KeyF5)
	check("F5 twice", 90, 256)
	press(input.KeyF8)
	check("F8", 90, 272)
	press(input.KeyF7)
	press(input.KeyF7)
	check("F7 twice", 90, 240)
	press(input.KeyRight)
	check("arrow key", 90, 240)

	debug.SetMemoryLimit(math.MaxInt64)
	press(input.KeyF6)
	if got := debug.SetMemoryLimit(-1); got != math.MaxInt64 {
		t.Errorf("changing GOGC set a memory limit of %d", got)
	}
	press(input.KeyF7)
	check("F7 with no limit set", 100, 512)
}
