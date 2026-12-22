package perf

import (
	"runtime"
	"testing"

	loommath "github.com/ujjwalvivek/loom/math"
)

type rectCounter struct {
	gcMarks []float32 // x of each full height GC marker
}

func (c *rectCounter) Rect(pos, size loommath.Vec2, color loommath.Color) {
	if color == colGC && size.Y == plotH {
		c.gcMarks = append(c.gcMarks, pos.X)
	}
}

func TestGCMarkerFollowsItsFrame(t *testing.T) {
	ps := NewPerfSystem()
	ps.GCTel.Update() // cycles from before the first frame
	mark := func() []float32 {
		c := &rectCounter{}
		RenderOverlay(c, ps, ps.GetStats(), 60, 1280, 720)
		return c.gcMarks
	}

	runtime.GC()
	ps.AddFrame(0.016)
	first := mark()
	if len(first) != 1 {
		t.Fatalf("%d GC markers after one collection, want 1", len(first))
	}
	for i := 0; i < 10; i++ {
		ps.AddFrame(0.016)
	}
	later := mark()
	if len(later) == 0 || later[0] != first[0]-10*barW {
		t.Errorf("marker at %v ten frames after %v, want it %d px to the left", later, first, 10*barW)
	}
}

type discard struct{}

func (discard) Rect(pos, size loommath.Vec2, color loommath.Color) {}

func TestOverlayDoesNotAllocate(t *testing.T) {
	ps := NewPerfSystem()
	ps.AddFrame(0.016)
	stats := ps.GetStats()
	var r OverlayRenderer = discard{}
	if n := testing.AllocsPerRun(100, func() { RenderOverlay(r, ps, stats, 60, 1280, 720) }); n != 0 {
		t.Errorf("drawing the overlay allocates %v times per frame", n)
	}
}

func TestMeasuringDoesNotAllocate(t *testing.T) {
	ps := NewPerfSystem()
	if n := testing.AllocsPerRun(200, func() {
		ps.AddFrame(0.016)
		ps.GetStats()
	}); n != 0 {
		t.Errorf("measuring a frame allocates %v times", n)
	}
}
