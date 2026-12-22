package physics

import (
	"slices"

	loommath "github.com/ujjwalvivek/loom/math"
)

// world is the simulation state owned by the physics goroutine.
type world struct {
	bodies   []*Body // in the order they were added, so every run resolves them the same way
	byHandle map[BodyHandle]*Body
	grid     *SpatialGrid
	nearby   []BodyHandle // reused by every broadphase query
}

func newWorld() *world {
	return &world{
		byHandle: make(map[BodyHandle]*Body),
		grid:     NewSpatialGrid(128.0),
		nearby:   make([]BodyHandle, 0, 64),
	}
}

func (w *world) add(b *Body) {
	w.bodies = append(w.bodies, b)
	w.byHandle[b.Handle] = b
}

func (w *world) remove(handle BodyHandle) {
	b, ok := w.byHandle[handle]
	if !ok {
		return
	}
	delete(w.byHandle, handle)
	i := slices.Index(w.bodies, b)
	w.bodies = slices.Delete(w.bodies, i, i+1)
}

// step advances every moving body by dt.
func (w *world) step(dt float32) {
	w.grid.Clear()
	for _, body := range w.bodies {
		w.grid.Insert(body)
	}

	for _, body := range w.bodies {
		if body.Velocity.X == 0 && body.Velocity.Y == 0 {
			continue
		}
		w.move(body, dt)
		w.depenetrate(body)
	}
}

// move sweeps a body through dt, sliding it along whatever it hits.
func (w *world) move(body *Body, dt float32) {
	for bump := 0; bump < 4 && dt > 0; bump++ {
		motion := body.Velocity.MulScalar(dt)
		if motion.X == 0 && motion.Y == 0 {
			return
		}

		// Broadphase: bodies near the whole path
		w.nearby = w.grid.Query(loommath.Rect{
			X: body.Bounds.X + minF(0, motion.X),
			Y: body.Bounds.Y + minF(0, motion.Y),
			W: body.Bounds.W + absF(motion.X),
			H: body.Bounds.H + absF(motion.Y),
		}, w.nearby)

		// Narrowphase: the first contact. When two boxes are met at the same moment, the
		// one with more surface against the body wins, not the one it meets at a corner.
		toi := float32(1.0)
		var normal loommath.Vec2
		var length float32
		for _, handle := range w.nearby {
			other := w.byHandle[handle]
			if !collides(body, other) {
				continue
			}
			t, n := Sweep(body.Bounds, other.Bounds, motion)
			if t > toi || n == (loommath.Vec2{}) {
				continue
			}
			l := contactLength(body.Bounds, other.Bounds, motion.MulScalar(t), n)
			if t < toi || l > length {
				toi, normal, length = t, n, l
			}
		}

		body.Bounds.X += motion.X * toi
		body.Bounds.Y += motion.Y * toi
		dt *= 1.0 - toi

		into := body.Velocity.X*normal.X + body.Velocity.Y*normal.Y
		body.Velocity.X -= into * normal.X
		body.Velocity.Y -= into * normal.Y
	}
}

// depenetrate pushes a body out of anything it still overlaps, such as a box that
// was added or moved on top of it.
func (w *world) depenetrate(body *Body) {
	w.nearby = w.grid.Query(body.Bounds, w.nearby)
	for _, handle := range w.nearby {
		other := w.byHandle[handle]
		if !collides(body, other) {
			continue
		}
		overlapping, normal, depth := Overlap(body.Bounds, other.Bounds)
		if !overlapping || depth <= Skin {
			continue
		}
		body.Bounds.X += normal.X * depth
		body.Bounds.Y += normal.Y * depth

		if into := body.Velocity.X*normal.X + body.Velocity.Y*normal.Y; into < 0 {
			body.Velocity.X -= into * normal.X
			body.Velocity.Y -= into * normal.Y
		}
	}
}

// collides reports whether two bodies share a collision layer.
func collides(a, b *Body) bool {
	return a != b && a.LayerMask&b.LayerMask != 0
}
