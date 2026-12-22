package ecs

import (
	"slices"
	"sync"

	loommath "github.com/ujjwalvivek/loom/math"
)

// System is game logic that runs over the world. Systems that don't touch each other's
// components run at the same time, so Reads and Writes have to name every component
// type that Execute uses. Make the lists with TypeOf.
//
// Execute can change components in place and make entities. Anything that adds or
// removes components, or destroys an entity, goes in the command buffer, which is
// merged before the next systems run.
type System interface {
	Reads() []ComponentType
	Writes() []ComponentType
	Execute(world *World, cb *CommandBuffer, dt float32)
}

// RegisterSystem adds a system to those that RunSystems runs.
func (w *World) RegisterSystem(sys System) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.systems = append(w.systems, sys)
	w.batches = BuildSystemBatches(w.systems)
}

// RunSystems runs all systems once. Two systems that share a component, where at least
// one writes it, run in the order they were registered.
func (w *World) RunSystems(dt float32) {
	w.mu.RLock()
	batches := w.batches
	w.mu.RUnlock()

	for _, batch := range batches {
		buffers := make([]CommandBuffer, len(batch))
		w.runBatch(batch, buffers, dt)
		for i := range buffers {
			buffers[i].Merge(w)
		}
	}
}

func (w *World) runBatch(batch []System, buffers []CommandBuffer, dt float32) {
	w.busy.Add(1)
	defer w.busy.Add(-1)

	var wg sync.WaitGroup
	for i, sys := range batch[1:] {
		wg.Go(func() { sys.Execute(w, &buffers[i+1], dt) })
	}
	batch[0].Execute(w, &buffers[0], dt) // one of them can use this goroutine
	wg.Wait()
}

// BuildSystemBatches groups systems that can run at the same time. A system never moves
// ahead of an earlier one that it conflicts with.
func BuildSystemBatches(systems []System) [][]System {
	var batches [][]System
	batchOf := make([]int, len(systems))
	for i, sys := range systems {
		for j, earlier := range systems[:i] {
			if hasConflict(sys, earlier) {
				batchOf[i] = max(batchOf[i], batchOf[j]+1)
			}
		}
		if batchOf[i] == len(batches) {
			batches = append(batches, nil)
		}
		batches[batchOf[i]] = append(batches[batchOf[i]], sys)
	}
	return batches
}

func hasConflict(a, b System) bool {
	return overlap(a.Writes(), b.Writes()) || overlap(a.Writes(), b.Reads()) || overlap(a.Reads(), b.Writes())
}

func overlap(a, b []ComponentType) bool {
	return slices.ContainsFunc(a, func(t ComponentType) bool { return slices.Contains(b, t) })
}

// GetWorldPosition recursively calculates an entity's absolute position by traversing parent chains.
func GetWorldPosition(world *World, entity Entity) loommath.Vec2 {
	pos := Get[Position](world, entity)
	if pos == nil {
		return loommath.Vec2{}
	}
	parent := Get[Parent](world, entity)
	if parent == nil {
		return loommath.Vec2{X: pos.X, Y: pos.Y}
	}
	origin := GetWorldPosition(world, parent.Entity)
	return loommath.Vec2{X: origin.X + pos.X, Y: origin.Y + pos.Y}
}
