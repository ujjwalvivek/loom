package physics

import (
	"math"
	"testing"

	loommath "github.com/ujjwalvivek/loom/math"
)

func TestPhysicsSweptAABB(t *testing.T) {
	// Static body B
	b := loommath.Rect{X: 10, Y: 10, W: 5, H: 10}

	// Moving body A, starting 5 units away from B's left edge
	a := loommath.Rect{X: 0, Y: 10, W: 5, H: 10}

	// Velocity designed to hit B at exactly half duration (TOI = 0.5)
	vel := loommath.Vec2{X: 10, Y: 0}

	toi, normal := Sweep(a, b, vel)
	if toi != 0.5 {
		t.Errorf("Expected TOI 0.5, got %f", toi)
	}
	if normal.X != -1.0 || normal.Y != 0.0 {
		t.Errorf("Expected normal (-1, 0), got (%f, %f)", normal.X, normal.Y)
	}
}

func TestSweepContacts(t *testing.T) {
	b := loommath.Rect{X: 100, Y: 100, W: 40, H: 40}
	left, right := loommath.Vec2{X: -1}, loommath.Vec2{X: 1}
	up, down := loommath.Vec2{Y: -1}, loommath.Vec2{Y: 1}
	miss := loommath.Vec2{}

	tests := []struct {
		name       string
		x, y       float32 // of a 10x10 box
		velX, velY float32
		toi        float32
		normal     loommath.Vec2
	}{
		{"from the left", 80, 115, 20, 0, 0.5, left},
		{"from the right", 150, 115, -20, 0, 0.5, right},
		{"from above", 115, 80, 0, 20, 0.5, up},
		{"from below", 115, 150, 0, -20, 0.5, down},
		{"one pixel of overlap", 80, 91, 20, 0, 0.5, left},
		{"edge to edge", 80, 90, 20, 0, 1, miss},
		{"too slow to reach", 80, 115, 5, 0, 1, miss},
		{"moving away", 80, 115, -20, 0, 1, miss},
		{"side first, then top", 80, 88, 20, 10, 0.5, left},
		{"top first, then side", 88, 80, 10, 20, 0.5, up},
		{"corner to corner", 80, 80, 20, 20, 0.5, up},
		{"passes the corner", 80, 60, 40, 20, 1, miss},
		{"touching, pressed in", 90, 115, 20, 0, 0, left},
		{"touching, sliding along", 90, 115, 0, 20, 1, miss},
		{"touching, moving away", 90, 115, -20, 0, 1, miss},
		{"rounded a little inside", 90.005, 115, 20, 0, 0, left},
		{"already overlapping", 95, 115, 20, 0, 1, miss},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := loommath.Rect{X: tt.x, Y: tt.y, W: 10, H: 10}
			toi, normal := Sweep(a, b, loommath.Vec2{X: tt.velX, Y: tt.velY})
			if toi != tt.toi || normal != tt.normal {
				t.Errorf("got %v at %v, want %v at %v", normal, toi, tt.normal, tt.toi)
			}
		})
	}
}

// testWorld holds static boxes, then a moving one.
func testWorld(moving loommath.Rect, static ...loommath.Rect) (*world, *Body) {
	w := newWorld()
	for i, bounds := range static {
		w.add(&Body{Handle: BodyHandle(i + 1), Bounds: bounds, LayerMask: 1, Active: true})
	}
	body := &Body{Handle: BodyHandle(len(static) + 1), Bounds: moving, LayerMask: 1, Active: true}
	w.add(body)
	return w, body
}

func near(a, b float32) bool {
	return absF(a-b) <= Skin
}

func TestSlidesOverTileSeams(t *testing.T) {
	var tiles []loommath.Rect
	for i := 0; i < 50; i++ {
		tiles = append(tiles, loommath.Rect{X: 5000 + float32(i)*16, Y: 100, W: 16, H: 16})
	}
	for _, speed := range []float32{37, 220, -220, 1900} {
		start := float32(5010)
		if speed < 0 {
			start = 5700
		}
		w, body := testWorld(loommath.Rect{X: start, Y: 83, W: 10, H: 10}, tiles...)
		for i := 0; i < 60; i++ {
			body.Velocity = loommath.Vec2{X: speed, Y: 800} // pressed into the floor
			w.step(1.0 / 180)
		}
		if want := start + speed/3; absF(body.Bounds.X-want) > 0.1 {
			t.Errorf("speed %v: got to x %v, want %v", speed, body.Bounds.X, want)
		}
		if !near(body.Bounds.Y, 90) {
			t.Errorf("speed %v: y %v, want 90", speed, body.Bounds.Y)
		}
	}
}

func TestSlidesDownTiledWall(t *testing.T) {
	var tiles []loommath.Rect
	for i := 0; i < 20; i++ {
		tiles = append(tiles, loommath.Rect{X: 100, Y: float32(i) * 16, W: 16, H: 16})
	}
	w, body := testWorld(loommath.Rect{X: 87, Y: 5, W: 10, H: 10}, tiles...)
	for i := 0; i < 180; i++ {
		body.Velocity = loommath.Vec2{X: 300, Y: 200}
		w.step(1.0 / 180)
	}
	if !near(body.Bounds.X, 90) || absF(body.Bounds.Y-205) > 0.1 {
		t.Errorf("ended at (%v, %v), want (90, 205)", body.Bounds.X, body.Bounds.Y)
	}
}

func TestCornerContactHolds(t *testing.T) {
	// Only two pixels of the box are over the ledge
	w, body := testWorld(loommath.Rect{X: 92, Y: 50, W: 10, H: 10}, loommath.Rect{X: 100, Y: 100, W: 40, H: 40})
	for i := 0; i < 180; i++ {
		body.Velocity = loommath.Vec2{Y: 400}
		w.step(1.0 / 180)
	}
	if body.Bounds.X != 92 || !near(body.Bounds.Y, 90) {
		t.Errorf("ended at (%v, %v), want (92, 90)", body.Bounds.X, body.Bounds.Y)
	}
}

func TestFastBodyDoesNotTunnel(t *testing.T) {
	w, body := testWorld(loommath.Rect{X: 0, Y: 0, W: 4, H: 4}, loommath.Rect{X: 300, Y: -50, W: 2, H: 100})
	body.Velocity = loommath.Vec2{X: 100000}
	w.step(1.0 / 180)
	if !near(body.Bounds.X, 296) {
		t.Errorf("x %v, want 296", body.Bounds.X)
	}
}

func TestPushedOutOfOverlap(t *testing.T) {
	w, body := testWorld(loommath.Rect{X: 110, Y: 95, W: 10, H: 10}, loommath.Rect{X: 100, Y: 100, W: 40, H: 40})
	body.Velocity = loommath.Vec2{X: 1}
	w.step(1.0 / 180)
	if !near(body.Bounds.Y, 90) {
		t.Errorf("y %v, want 90", body.Bounds.Y)
	}
}

func TestSameResultEveryRun(t *testing.T) {
	run := func() []loommath.Rect {
		w := newWorld()
		for i := 0; i < 30; i++ {
			dir := float32(1 - 2*(i%2))
			w.add(&Body{Handle: BodyHandle(i + 1), Bounds: loommath.Rect{X: float32(i * 12), W: 10, H: 10},
				Velocity: loommath.Vec2{X: 90 * dir, Y: 5 * dir}, LayerMask: 1, Active: true})
		}
		var out []loommath.Rect
		for i := 0; i < 60; i++ {
			w.step(1.0 / 180)
		}
		for _, b := range w.bodies {
			out = append(out, b.Bounds)
		}
		return out
	}
	want := run()
	for i := 0; i < 5; i++ {
		for j, got := range run() {
			if got != want[j] {
				t.Fatalf("body %d ended at %v, then at %v", j, want[j], got)
			}
		}
	}
}

func TestRemoveKeepsTheRest(t *testing.T) {
	w, body := testWorld(loommath.Rect{W: 1, H: 1}, loommath.Rect{X: 10, W: 1, H: 1}, loommath.Rect{X: 20, W: 1, H: 1})
	w.remove(1)
	w.remove(1) // twice is harmless
	if len(w.bodies) != 2 || len(w.byHandle) != 2 || w.bodies[0].Handle != 2 || w.bodies[1] != body {
		t.Errorf("wrong bodies left: %v", w.bodies)
	}
}

func TestGridHashInRange(t *testing.T) {
	g := NewSpatialGrid(128)
	cells := []int32{math.MinInt32, math.MinInt32 + 1, -1, 0, 1, math.MaxInt32}
	for i := int32(-300); i < 300; i++ {
		cells = append(cells, i*7919)
	}
	for _, x := range cells {
		for _, y := range cells {
			if h := g.hash(x, y); h < 0 || h >= len(g.buckets) {
				t.Fatalf("hash(%d, %d) = %d", x, y, h)
			}
		}
	}
}

func TestSyncTakesNewestSnapshot(t *testing.T) {
	ps := NewPhysicsSystem()
	w, body := testWorld(loommath.Rect{W: 1, H: 1})
	position := func() float32 {
		ps.Sync()
		return ps.Query(loommath.Rect{X: -1000, Y: -1000, W: 2000, H: 2000})[0].Pos.X
	}

	for i := 1; i <= 5; i++ { // physics gets ahead of the main thread
		body.Bounds.X = float32(i)
		ps.publish(w)
	}
	if got := position(); got != 5 {
		t.Errorf("read snapshot %v, want the newest, 5", got)
	}
	if got := position(); got != 5 {
		t.Errorf("with nothing new the position became %v, want 5", got)
	}

	// Snapshots are reused once both sides are done with them
	cycle := func() {
		ps.publish(w)
		ps.publish(w)
		ps.Sync()
	}
	cycle()
	cycle()
	if n := testing.AllocsPerRun(100, cycle); n != 0 {
		t.Errorf("handing over a snapshot allocates %v times", n)
	}
}

func TestContacts(t *testing.T) {
	box := loommath.Rect{X: 5000, Y: 100, W: 40, H: 40}
	tests := []struct {
		name string
		x, y float32 // of a 10x10 body
		push loommath.Vec2
		want Contacts
	}{
		{"on top", 5010, 85, loommath.Vec2{Y: 400}, Contacts{Below: true}},
		{"head against it", 5010, 145, loommath.Vec2{Y: -400}, Contacts{Above: true}},
		{"wall on the right", 4985, 115, loommath.Vec2{X: 400}, Contacts{Right: true}},
		{"wall on the left", 5045, 115, loommath.Vec2{X: -400}, Contacts{Left: true}},
		{"nothing near", 4900, 85, loommath.Vec2{X: 1}, Contacts{}},
		{"half a pixel above", 5010, 89.5, loommath.Vec2{X: 1}, Contacts{}},
		{"corner to corner", 4990, 90, loommath.Vec2{X: 0, Y: -0.001}, Contacts{}},
	}
	for _, tt := range tests {
		ps := NewPhysicsSystem()
		w, body := testWorld(loommath.Rect{X: tt.x, Y: tt.y, W: 10, H: 10}, box)
		state := func() BodyState {
			ps.processCommands(w)
			w.step(1.0 / 180)
			ps.publish(w)
			ps.Sync()
			b, ok := ps.Body(body.Handle)
			if !ok {
				t.Fatal("no such body")
			}
			return b
		}
		for i := 0; i < 10; i++ {
			ps.SetVelocity(body.Handle, tt.push)
			state()
		}
		if got := state(); got.Touching != tt.want {
			t.Errorf("%s: touching %+v, want %+v", tt.name, got.Touching, tt.want)
		} else if tt.want != (Contacts{}) && got.Velocity != (loommath.Vec2{}) {
			t.Errorf("%s: velocity %v, want it stopped", tt.name, got.Velocity)
		}

		// A body that stands still keeps its contacts until what it touches is gone
		w.remove(1)
		if got := state(); got.Touching != (Contacts{}) {
			t.Errorf("%s: still touching %+v after the box is gone", tt.name, got.Touching)
		}
	}
}

// A floor is not a wall, however many tiles it is made of.
func TestFloorIsNoWall(t *testing.T) {
	var tiles []loommath.Rect
	for i := 0; i < 50; i++ {
		tiles = append(tiles, loommath.Rect{X: 5000 + float32(i)*16, Y: 100, W: 16, H: 16})
	}
	w, body := testWorld(loommath.Rect{X: 5010, Y: 83, W: 10, H: 10}, tiles...)
	body.moves = true
	for i := 0; i < 400; i++ {
		body.Velocity = loommath.Vec2{X: 220, Y: 800}
		w.step(1.0 / 180)
		if i > 10 && body.touching != (Contacts{Below: true}) {
			t.Fatalf("step %d: touching %+v, want only below", i, body.touching)
		}
	}
}
