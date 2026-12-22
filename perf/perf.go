package perf

import (
	"runtime/debug"
	"runtime/metrics"
	"slices"
)

type FrameStats struct {
	FPS           float32
	FrameTimeMs   float32
	P50Ms         float32
	P99Ms         float32
	LastPauseMs   float32
	HeapAllocMB   float32
	GOGCPercent   int
	GOMemLimitMB  float32
}

type PerfSystem struct {
	FrameTimes []float32
	idx        int
	count      int
	GCTel      *GCTelemetry
	gcFrames   []bool // Frames of the window in which a GC cycle completed

	// Reused so that measuring adds no garbage of its own
	sorted  []float32
	samples []metrics.Sample
}

const (
	heapObjectsMetric = "/memory/classes/heap/objects:bytes"
	gogcMetric        = "/gc/gogc:percent"
	memlimitMetric    = "/gc/gomemlimit:bytes"
)

func NewPerfSystem() *PerfSystem {
	return &PerfSystem{
		FrameTimes: make([]float32, 120), // Rolling window of 120 frames
		GCTel:      NewGCTelemetry(),
		gcFrames:   make([]bool, 120),
		sorted:     make([]float32, 0, 120),
		samples:    []metrics.Sample{{Name: heapObjectsMetric}, {Name: gogcMetric}, {Name: memlimitMetric}},
	}
}

func (ps *PerfSystem) AddFrame(duration float32) {
	ps.FrameTimes[ps.idx] = duration * 1000.0 // convert to milliseconds
	ps.gcFrames[ps.idx] = ps.GCTel.Update()
	ps.idx = (ps.idx + 1) % len(ps.FrameTimes)
	if ps.count < len(ps.FrameTimes) {
		ps.count++
	}
}

func (ps *PerfSystem) GetStats() FrameStats {
	stats := ps.readRuntimeStats()
	stats.LastPauseMs = float32(ps.GCTel.LastPauseDuration.Seconds()) * 1000.0
	if ps.count == 0 {
		return stats
	}

	// Calculate P50 and P99
	ps.sorted = append(ps.sorted[:0], ps.FrameTimes[:ps.count]...)
	activeFrameTimes := ps.sorted
	slices.Sort(activeFrameTimes)

	p50 := activeFrameTimes[len(activeFrameTimes)/2]
	p99 := activeFrameTimes[int(float32(len(activeFrameTimes))*0.99)]

	var total float32
	for _, t := range activeFrameTimes {
		total += t
	}
	avg := total / float32(ps.count)
	fps := 1000.0 / avg
	if avg == 0 {
		fps = 0
	}

	stats.FPS = fps
	stats.FrameTimeMs = avg
	stats.P50Ms = p50
	stats.P99Ms = p99
	return stats
}

// readRuntimeStats fetches heap and GC parameters using the non-STW metrics API.
func (ps *PerfSystem) readRuntimeStats() FrameStats {
	samples := ps.samples
	metrics.Read(samples)

	var heapAlloc float32
	if samples[0].Value.Kind() == metrics.KindUint64 {
		heapAlloc = float32(samples[0].Value.Uint64()) / (1024 * 1024) // to MB
	}

	var gogc int
	if samples[1].Value.Kind() == metrics.KindUint64 {
		gogc = int(samples[1].Value.Uint64())
	}

	var memlimit float32
	if samples[2].Value.Kind() == metrics.KindUint64 {
		memlimit = float32(samples[2].Value.Uint64()) / (1024 * 1024) // to MB
	}

	return FrameStats{
		HeapAllocMB:  heapAlloc,
		GOGCPercent:  gogc,
		GOMemLimitMB: memlimit,
	}
}

// SetGCTuning applies new GC parameters. A value of 0 or less leaves that parameter unchanged.
func (ps *PerfSystem) SetGCTuning(gogc int, memLimitBytes int64) {
	if gogc > 0 {
		debug.SetGCPercent(gogc)
	}
	if memLimitBytes > 0 {
		debug.SetMemoryLimit(memLimitBytes)
	}
}
