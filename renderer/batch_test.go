package renderer

import (
	"math"
	"testing"

	"github.com/ujjwalvivek/loom/engine"
	loommath "github.com/ujjwalvivek/loom/math"
)

// corners returns where a quad's vertices end up, from the top-left clockwise.
func corners(q Quad) [4]loommath.Vec2 {
	var v [32]float32
	q.write(v[:])
	var out [4]loommath.Vec2
	for i := range out {
		out[i] = loommath.Vec2{X: v[i*8], Y: v[i*8+1]}
	}
	return out
}

func checkCorners(t *testing.T, name string, q Quad, want [4]loommath.Vec2) {
	t.Helper()
	got := corners(q)
	for i := range want {
		if math.Hypot(float64(got[i].X-want[i].X), float64(got[i].Y-want[i].Y)) > 0.001 {
			t.Errorf("%s: corners %v, want %v", name, got, want)
			return
		}
	}
}

func TestQuadAngle(t *testing.T) {
	q := Quad{X: 10, Y: 20, W: 40, H: 20}
	checkCorners(t, "straight", q, [4]loommath.Vec2{{X: 10, Y: 20}, {X: 50, Y: 20}, {X: 50, Y: 40}, {X: 10, Y: 40}})
	q.Angle = math.Pi / 2 // the top-left corner goes to the top-right
	checkCorners(t, "quarter turn", q, [4]loommath.Vec2{{X: 40, Y: 10}, {X: 40, Y: 50}, {X: 20, Y: 50}, {X: 20, Y: 10}})
}

func TestLineRunsFromAToB(t *testing.T) {
	a := loommath.Vec2{X: 100, Y: 100}
	for _, b := range []loommath.Vec2{{X: 150, Y: 100}, {X: 100, Y: 150}, {X: 130, Y: 60}, {X: 20, Y: 100}, {X: 70, Y: 160}} {
		c := corners(lineQuad(a, b, loommath.ColorWhite, 4))
		start := loommath.Vec2{X: (c[0].X + c[3].X) / 2, Y: (c[0].Y + c[3].Y) / 2}
		end := loommath.Vec2{X: (c[1].X + c[2].X) / 2, Y: (c[1].Y + c[2].Y) / 2}
		if math.Hypot(float64(start.X-a.X), float64(start.Y-a.Y)) > 0.001 || math.Hypot(float64(end.X-b.X), float64(end.Y-b.Y)) > 0.001 {
			t.Errorf("line to %v goes from %v to %v", b, start, end)
		}
		if width := math.Hypot(float64(c[0].X-c[3].X), float64(c[0].Y-c[3].Y)); math.Abs(width-4) > 0.001 {
			t.Errorf("line to %v is %v thick, want 4", b, width)
		}
	}
}

var _ engine.Canvas = (*RenderSystem)(nil)
