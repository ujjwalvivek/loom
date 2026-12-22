package physics

import (
	"math"

	loommath "github.com/ujjwalvivek/loom/math"
)

type BodyHandle uint32

type Body struct {
	Handle    BodyHandle
	Entity    uint32
	Bounds    loommath.Rect
	Velocity  loommath.Vec2
	LayerMask uint32
	Active    bool

	moves    bool // was ever given a velocity, unlike the level around it
	touching Contacts
}

// Skin is how far two boxes can overlap and still count as only touching. It
// absorbs float rounding, so a body sliding over a row of tiles does not catch
// on the edges between them.
const Skin = 0.01

// Sweep checks collision between a moving box A and a static box B.
// Returns time of collision (0.0 to 1.0) and normal vector. A miss returns 1.0
// and a zero normal, and so do boxes that already overlap (see Overlap).
func Sweep(a, b loommath.Rect, vel loommath.Vec2) (float32, loommath.Vec2) {
	xEntry, xExit := sweepAxis(a.X, a.X+a.W, b.X, b.X+b.W, vel.X)
	yEntry, yExit := sweepAxis(a.Y, a.Y+a.H, b.Y, b.Y+b.H, vel.Y)

	entry := maxF(xEntry, yEntry)
	if entry < 0 || entry > 1 || entry >= minF(xExit, yExit) {
		return 1.0, loommath.Vec2{}
	}

	if xEntry > yEntry {
		if vel.X < 0 {
			return entry, loommath.Vec2{X: 1, Y: 0}
		}
		return entry, loommath.Vec2{X: -1, Y: 0}
	}
	if vel.Y < 0 {
		return entry, loommath.Vec2{X: 0, Y: 1}
	}
	return entry, loommath.Vec2{X: 0, Y: -1}
}

// sweepAxis returns the times at which A starts and stops overlapping B on one axis.
func sweepAxis(aMin, aMax, bMin, bMax, vel float32) (entry, exit float32) {
	inf := float32(math.Inf(1))

	toEntry, toExit := bMin-aMax, bMax-aMin
	if vel < 0 {
		toEntry, toExit = aMin-bMax, aMax-bMin
		vel = -vel
	}
	if toExit <= Skin {
		return inf, -inf // B is already behind A
	}
	if vel == 0 {
		if toEntry >= -Skin {
			return inf, -inf // never meets
		}
		return -inf, inf
	}
	if toEntry < 0 && toEntry >= -Skin {
		toEntry = 0 // touching
	}
	return toEntry / vel, toExit / vel
}

// contactLength is how much of A's side is against B once A has moved to the contact.
func contactLength(a, b loommath.Rect, move, normal loommath.Vec2) float32 {
	if normal.X != 0 {
		return minF(a.Y+a.H, b.Y+b.H-move.Y) - maxF(a.Y, b.Y-move.Y)
	}
	return minF(a.X+a.W, b.X+b.W-move.X) - maxF(a.X, b.X-move.X)
}

// Overlap computes minimal depenetration normal & depth.
func Overlap(a, b loommath.Rect) (bool, loommath.Vec2, float32) {
	if !a.Intersects(b) {
		return false, loommath.Vec2{}, 0
	}

	overlapX := float32(0.0)
	var normalX loommath.Vec2
	if a.X < b.X {
		overlapX = (a.X + a.W) - b.X
		normalX = loommath.Vec2{X: -1, Y: 0}
	} else {
		overlapX = (b.X + b.W) - a.X
		normalX = loommath.Vec2{X: 1, Y: 0}
	}

	overlapY := float32(0.0)
	var normalY loommath.Vec2
	if a.Y < b.Y {
		overlapY = (a.Y + a.H) - b.Y
		normalY = loommath.Vec2{X: 0, Y: -1}
	} else {
		overlapY = (b.Y + b.H) - a.Y
		normalY = loommath.Vec2{X: 0, Y: 1}
	}

	if overlapX < overlapY {
		return true, normalX, overlapX
	}
	return true, normalY, overlapY
}
