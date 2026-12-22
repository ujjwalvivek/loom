package window

import (
	"github.com/ujjwalvivek/loom/input"
	"github.com/ujjwalvivek/loom/perf"
)

const (
	gogcStep     = 10 // percent
	memLimitStep = 16 // MB
)

// tuneGC adjusts GOGC (F5 down, F6 up) and GOMEMLIMIT (F7 down, F8 up).
func tuneGC(ps *perf.PerfSystem, pressed func(input.Key) bool, stats perf.FrameStats) {
	gogc := stats.GOGCPercent
	if pressed(input.KeyF5) {
		gogc -= gogcStep
	}
	if pressed(input.KeyF6) {
		gogc += gogcStep
	}
	if gogc != stats.GOGCPercent {
		ps.SetGCTuning(min(max(gogc, perf.GOGCMin), perf.GOGCMax), 0)
	}

	limit := stats.GOMemLimitMB
	if pressed(input.KeyF7) {
		limit -= memLimitStep
	}
	if pressed(input.KeyF8) {
		limit += memLimitStep
	}
	if pressed(input.KeyF7) != pressed(input.KeyF8) {
		// With no limit set the runtime reports a huge value, which clamps to the top of the range
		limit = min(max(limit, perf.MemLimitMin), perf.MemLimitMax)
		ps.SetGCTuning(0, int64(limit)*1024*1024)
	}
}
