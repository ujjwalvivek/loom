package engine

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/ujjwalvivek/loom/perf"
)

const (
	gogcStep, gogcMin, gogcMax             = 10, 10, 300 // percent
	memLimitStep, memLimitMin, memLimitMax = 16, 16, 512 // MB
)

// tuneGC adjusts GOGC (F5 down, F6 up) and GOMEMLIMIT (F7 down, F8 up).
func tuneGC(ps *perf.PerfSystem, pressed func(glfw.Key) bool, stats perf.FrameStats) {
	gogc := stats.GOGCPercent
	if pressed(glfw.KeyF5) {
		gogc -= gogcStep
	}
	if pressed(glfw.KeyF6) {
		gogc += gogcStep
	}
	if gogc != stats.GOGCPercent {
		ps.SetGCTuning(min(max(gogc, gogcMin), gogcMax), 0)
	}

	limit := stats.GOMemLimitMB
	if pressed(glfw.KeyF7) {
		limit -= memLimitStep
	}
	if pressed(glfw.KeyF8) {
		limit += memLimitStep
	}
	if pressed(glfw.KeyF7) != pressed(glfw.KeyF8) {
		// With no limit set the runtime reports a huge value, which clamps to the top of the range
		limit = min(max(limit, memLimitMin), memLimitMax)
		ps.SetGCTuning(0, int64(limit)*1024*1024)
	}
}
