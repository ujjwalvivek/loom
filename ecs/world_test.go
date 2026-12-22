package ecs

import (
	"math/rand"
	"strings"
	"sync/atomic"
	"testing"
)

// health is a component of a game, not of the engine.
type health struct {
	HP    int
	Armor []string
}

type tag struct{}

// system is a System made from its parts.
type system struct {
	reads, writes []ComponentType
	run           func(w *World, cb *CommandBuffer, dt float32)
}

func (s system) Reads() []ComponentType  { return s.reads }
func (s system) Writes() []ComponentType { return s.writes }
func (s system) Execute(w *World, cb *CommandBuffer, dt float32) {
	s.run(w, cb, dt)
}

var move = system{
	reads:  []ComponentType{TypeOf[Velocity]()},
	writes: []ComponentType{TypeOf[Position]()},
	run: func(w *World, _ *CommandBuffer, dt float32) {
		for _, c := range Each2[Position, Velocity](w) {
			c.A.X += c.B.X * dt
			c.A.Y += c.B.Y * dt
		}
	},
}

func TestAnyStructIsAComponent(t *testing.T) {
	w := NewWorld()
	player, rock := w.NewEntity(), w.NewEntity()
	Add(w, player, Position{X: 10, Y: 20})
	Add(w, player, health{HP: 3, Armor: []string{"hat"}})
	Add(w, player, tag{})
	Add(w, rock, Position{X: 1})

	Get[health](w, player).HP--
	if got := Get[health](w, player); got.HP != 2 || got.Armor[0] != "hat" {
		t.Errorf("health is %v", *got)
	}
	Add(w, player, health{HP: 9})
	Remove[tag](w, player)
	if got := *Get[health](w, player); got.HP != 9 || Has[tag](w, player) {
		t.Errorf("health is %v, tag %v, after replacing one and removing the other", got, Has[tag](w, player))
	}
	if got := *Get[Position](w, player); got != (Position{X: 10, Y: 20}) {
		t.Errorf("position changed to %v along the way", got)
	}
	if Get[health](w, rock) != nil || Get[Position](w, 99) != nil || Get[Position](w, NullEntity) != nil {
		t.Error("got a component that is not there")
	}

	w.RegisterSystem(move)
	Add(w, player, Velocity{X: 1, Y: 2})
	w.RunSystems(2)
	if got := *Get[Position](w, player); got != (Position{X: 12, Y: 24}) {
		t.Errorf("moved to %v, want (12, 24)", got)
	}
}

func TestDestroy(t *testing.T) {
	w := NewWorld()
	a, b, c := w.NewEntity(), w.NewEntity(), w.NewEntity()
	for i, e := range []Entity{a, b, c} {
		Add(w, e, health{HP: i})
	}
	w.Destroy(a)
	w.Destroy(a) // twice is harmless
	Add(w, a, health{HP: 7})
	if w.Alive(a) || Has[health](w, a) {
		t.Error("a destroyed entity came back")
	}
	if Get[health](w, b).HP != 1 || Get[health](w, c).HP != 2 {
		t.Error("destroying one entity changed the others")
	}
	if d, e := w.NewEntity(), w.NewEntity(); d == e {
		t.Errorf("two entities got the same ID %d", d)
	}
}

func TestEach(t *testing.T) {
	w := NewWorld()
	for i := 1; i <= 6; i++ {
		e := w.NewEntity()
		Add(w, e, Position{X: float32(i)})
		if i%2 == 0 {
			Add(w, e, Velocity{X: 10})
		}
		if i%3 == 0 {
			Add(w, e, health{HP: i})
		}
	}
	var one, two, three []Entity
	for e, p := range Each[Position](w) {
		one = append(one, e)
		p.X *= 2
	}
	for e, c := range Each2[Position, Velocity](w) {
		two = append(two, e)
		c.B.X = c.A.X
	}
	for e, c := range Each3[Position, Velocity, health](w) {
		three = append(three, e)
		if c.A.X != 12 || c.B.X != 12 || c.C.HP != 6 {
			t.Errorf("entity %d has %v %v %v", e, *c.A, *c.B, *c.C)
		}
	}
	if len(one) != 6 || len(two) != 3 || len(three) != 1 {
		t.Errorf("went through %v, %v and %v", one, two, three)
	}
	for range Each[Position](w) {
		break
	}
	Add(w, w.NewEntity(), Position{}) // fine again after leaving a loop early
}

func TestChangeInsideLoopPanics(t *testing.T) {
	w := NewWorld()
	e := w.NewEntity()
	Add(w, e, Position{})
	for name, change := range map[string]func(){
		"Add":     func() { Add(w, e, Velocity{}) },
		"Remove":  func() { Remove[Position](w, e) },
		"Destroy": func() { w.Destroy(e) },
	} {
		func() {
			defer func() {
				if got, _ := recover().(string); !strings.Contains(got, name) || !strings.Contains(got, "CommandBuffer") {
					t.Errorf("%s inside a loop: panic %q", name, got)
				}
			}()
			for range Each[Position](w) {
				change()
			}
		}()
	}

	cb := NewCommandBuffer()
	for e := range Each[Position](w) {
		Add(w, e, Position{X: 5}) // replacing a value moves nothing
		AddLater(cb, e, health{HP: 1})
		RemoveLater[Position](cb, e)
	}
	cb.Merge(w)
	if Has[Position](w, e) || Get[health](w, e).HP != 1 {
		t.Error("the command buffer did not make its changes")
	}
	cb.Destroy(e)
	cb.Merge(w)
	if w.Alive(e) {
		t.Error("the command buffer did not destroy the entity")
	}
}

// Systems that don't conflict run at the same time. Run with -race.
func TestSystemsInParallel(t *testing.T) {
	w := NewWorld()
	for i := 0; i < 200; i++ {
		e := w.NewEntity()
		Add(w, e, Position{})
		Add(w, e, Velocity{X: 1})
		Add(w, e, health{HP: 5})
	}
	var spawned atomic.Int32
	w.RegisterSystem(move)
	w.RegisterSystem(system{
		writes: []ComponentType{TypeOf[health]()},
		run: func(w *World, cb *CommandBuffer, _ float32) {
			for e, h := range Each[health](w) {
				if h.HP--; h.HP == 0 {
					cb.Destroy(e)
					AddLater(cb, w.NewEntity(), tag{})
					spawned.Add(1)
				}
			}
		},
	})
	for i := 0; i < 5; i++ {
		w.RunSystems(1)
	}
	left, tags := 0, 0
	for range Each[Position](w) {
		left++
	}
	for range Each[tag](w) {
		tags++
	}
	if left != 0 || tags != 200 || spawned.Load() != 200 {
		t.Errorf("%d entities left and %d made, want 0 and 200", left, tags)
	}
}

func TestBatchesKeepOrder(t *testing.T) {
	pos, vel, hp := TypeOf[Position](), TypeOf[Velocity](), TypeOf[health]()
	a := system{writes: []ComponentType{pos}}
	b := system{reads: []ComponentType{pos}, writes: []ComponentType{vel}}
	c := system{reads: []ComponentType{vel}}
	d := system{writes: []ComponentType{hp}}
	var sizes []int
	batches := BuildSystemBatches([]System{a, b, c, d})
	for _, batch := range batches {
		sizes = append(sizes, len(batch))
	}
	// c reads what b writes, so it can't join a even though those two don't conflict
	if len(sizes) != 3 || sizes[0] != 2 || sizes[1] != 1 || sizes[2] != 1 {
		t.Errorf("batches of %v systems, want 2, 1 and 1", sizes)
	}
}

func TestSerialize(t *testing.T) {
	w := NewWorld()
	w.Destroy(w.NewEntity())
	first, gone, second := w.NewEntity(), w.NewEntity(), w.NewEntity()
	Add(w, first, Position{X: 11, Y: 22})
	Add(w, second, Children{List: []Entity{first}})
	w.Destroy(gone)

	const want = `[{"id":1,"position":{"X":11,"Y":22}},{"id":3,"children":{"List":[1]}}]`
	data, err := w.Serialize()
	if err != nil || string(data) != want {
		t.Fatalf("saved %s, %v, want %s", data, err, want)
	}

	Add(w, first, tag{})
	if _, err := w.Serialize(); err == nil || !strings.Contains(err.Error(), "ecs.tag") {
		t.Errorf("saving an unregistered component gave error %v", err)
	}
	Remove[tag](w, first)
	Add(w, first, health{HP: 4})
	Register[health]("health")
	if data, err = w.Serialize(); err != nil {
		t.Fatal(err)
	}

	loaded := NewWorld()
	if err := loaded.Deserialize(data); err != nil {
		t.Fatal(err)
	}
	if Get[Position](loaded, first).X != 11 || Get[health](loaded, first).HP != 4 || Get[Children](loaded, second).List[0] != first {
		t.Error("the loaded world is different")
	}
	if e := loaded.NewEntity(); e != gone {
		t.Errorf("new entity got ID %d, want the free %d", e, gone)
	}

	for _, bad := range []string{`{`, `[{"position":{}}]`, `[{"id":1,"wings":{}}]`, `[{"id":1,"position":3}]`} {
		if err := loaded.Deserialize([]byte(bad)); err == nil {
			t.Errorf("loading %s gave no error", bad)
		}
	}
	if Get[Position](loaded, first) == nil {
		t.Error("a failed load changed the world")
	}
}

// Random changes, checked against plain maps.
func TestAgainstMaps(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	w := NewWorld()
	alive := map[Entity]bool{}
	positions, healths := map[Entity]Position{}, map[Entity]int{}
	pick := func() Entity {
		for e := range alive {
			return e
		}
		return NullEntity
	}
	for step := 0; step < 20000; step++ {
		e := pick()
		switch rng.Intn(7) {
		case 0, 1:
			alive[w.NewEntity()] = true
		case 2:
			w.Destroy(e)
			delete(alive, e)
			delete(positions, e)
			delete(healths, e)
		case 3:
			Remove[Position](w, e)
			delete(positions, e)
		case 4:
			Remove[health](w, e)
			delete(healths, e)
		case 5:
			if e != NullEntity {
				positions[e] = Position{X: float32(step)}
				Add(w, e, positions[e])
			}
		case 6:
			if e != NullEntity {
				healths[e] = step
				Add(w, e, health{HP: step})
			}
		}
	}
	count := 0
	for e, p := range Each[Position](w) {
		count++
		if want, ok := positions[e]; !ok || *p != want {
			t.Fatalf("entity %d is at %v, want %v", e, *p, want)
		}
	}
	for e, hp := range healths {
		if got := Get[health](w, e); got == nil || got.HP != hp {
			t.Fatalf("entity %d has health %v, want %d", e, got, hp)
		}
	}
	if count != len(positions) {
		t.Errorf("%d entities have a position, want %d", count, len(positions))
	}
}

func TestGetDoesNotAllocate(t *testing.T) {
	w := NewWorld()
	e := w.NewEntity()
	Add(w, e, Position{})
	if n := testing.AllocsPerRun(100, func() { Get[Position](w, e).X++ }); n != 0 {
		t.Errorf("reading a component allocates %v times", n)
	}
}
