// Package ecs stores entities and their components. Any struct can be a component.
package ecs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
)

type Entity uint32

const NullEntity Entity = 0

type entityRecord struct {
	alive     bool
	archetype *archetype // nil without components
	row       int
}

// World holds the entities. Its methods and functions can be called from several
// goroutines at once, but the components behind the pointers they return are not
// guarded. Systems declare what they read and write for that.
type World struct {
	mu         sync.RWMutex
	entities   []entityRecord // Index is Entity ID
	freeList   []Entity
	archetypes []*archetype // in the order they were first needed, so every run is the same
	byMask     map[mask]*archetype

	// Counts loops and running systems, which must not have entities moved under them
	busy atomic.Int32

	systems []System
	batches [][]System // of systems, rebuilt when one is registered
}

func NewWorld() *World {
	w := &World{}
	w.reset()
	return w
}

func (w *World) reset() {
	w.entities = make([]entityRecord, 1) // Reserve 0 as NullEntity
	w.freeList = nil
	w.archetypes = nil
	w.byMask = make(map[mask]*archetype)
}

// NewEntity makes an entity without components. The ID of a destroyed one is used again.
func (w *World) NewEntity() Entity {
	w.mu.Lock()
	defer w.mu.Unlock()

	if last := len(w.freeList) - 1; last >= 0 {
		id := w.freeList[last]
		w.freeList = w.freeList[:last]
		w.entities[id] = entityRecord{alive: true}
		return id
	}
	w.entities = append(w.entities, entityRecord{alive: true})
	return Entity(len(w.entities) - 1)
}

// Destroy removes an entity and its components. An entity that is already gone is ignored.
func (w *World) Destroy(entity Entity) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.mustBeIdle("Destroy")

	record := w.record(entity)
	if record == nil {
		return
	}
	w.takeOut(record)
	*record = entityRecord{}
	w.freeList = append(w.freeList, entity)
}

// Add gives an entity a component, or replaces the one of that type it has. Pointers
// from Get to any of its components are out of date afterwards.
func Add[T any](w *World, entity Entity, value T) {
	t := TypeOf[T]()
	w.mu.Lock()
	defer w.mu.Unlock()

	record := w.record(entity)
	if record == nil {
		return
	}
	if record.archetype == nil || !record.archetype.mask.has(t) {
		w.mustBeIdle("Add")
		var m mask
		if record.archetype != nil {
			m = record.archetype.mask
		}
		w.moveTo(entity, record, m.with(t))
	}
	record.archetype.column(t).(*columnOf[T]).values[record.row] = value
}

// Remove takes a component away from an entity.
func Remove[T any](w *World, entity Entity) {
	t := TypeOf[T]()
	w.mu.Lock()
	defer w.mu.Unlock()

	record := w.record(entity)
	if record == nil || record.archetype == nil || !record.archetype.mask.has(t) {
		return
	}
	w.mustBeIdle("Remove")
	w.moveTo(entity, record, record.archetype.mask.without(t))
}

// Get returns an entity's component to read or change, or nil if it has none of that
// type. Use the pointer right away: it is out of date once entities are added or removed.
func Get[T any](w *World, entity Entity) *T {
	t := TypeOf[T]()
	w.mu.RLock()
	defer w.mu.RUnlock()

	record := w.record(entity)
	if record == nil || record.archetype == nil {
		return nil
	}
	c, ok := record.archetype.column(t).(*columnOf[T])
	if !ok {
		return nil
	}
	return &c.values[record.row]
}

// Has reports whether an entity has a component of type T.
func Has[T any](w *World, entity Entity) bool {
	return Get[T](w, entity) != nil
}

// Alive reports whether an entity exists.
func (w *World) Alive(entity Entity) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.record(entity) != nil
}

// record returns the entry of a living entity. Call it with mu held.
func (w *World) record(entity Entity) *entityRecord {
	if int(entity) >= len(w.entities) || !w.entities[entity].alive {
		return nil
	}
	return &w.entities[entity]
}

// mustBeIdle stops a change that would move components while something goes through them.
func (w *World) mustBeIdle(change string) {
	if w.busy.Load() > 0 {
		panic("ecs: " + change + " inside a loop over components or a running system, use a CommandBuffer")
	}
}

// moveTo changes which components an entity has, keeping the values of those that stay.
func (w *World) moveTo(entity Entity, record *entityRecord, m mask) {
	moved := entityRecord{alive: true}
	if m != (mask{}) {
		moved.archetype = w.archetypeFor(m)
		moved.row = moved.archetype.add(entity)
		if old := record.archetype; old != nil {
			for i, info := range old.types {
				if c := moved.archetype.column(info.id); c != nil {
					c.copyFrom(old.columns[i], record.row, moved.row)
				}
			}
		}
	}
	w.takeOut(record)
	*record = moved
}

// takeOut removes an entity's row from its archetype.
func (w *World) takeOut(record *entityRecord) {
	if record.archetype == nil {
		return
	}
	if swapped := record.archetype.remove(record.row); swapped != NullEntity {
		w.entities[swapped].row = record.row
	}
}

func (w *World) archetypeFor(m mask) *archetype {
	a, ok := w.byMask[m]
	if !ok {
		a = newArchetype(m)
		w.byMask[m] = a
		w.archetypes = append(w.archetypes, a)
	}
	return a
}

// Serialize saves all entities that have components as JSON. Every component type in
// use has to be registered.
func (w *World) Serialize() ([]byte, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var out bytes.Buffer
	out.WriteByte('[')
	for id := range w.entities {
		record := &w.entities[id]
		if record.archetype == nil {
			continue
		}
		if out.Len() > 1 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, `{"id":%d`, id)
		for i, info := range record.archetype.types {
			if info.name == "" {
				return nil, fmt.Errorf("ecs: component %v needs ecs.Register to be saved", info.goType)
			}
			value, err := json.Marshal(record.archetype.columns[i].at(record.row))
			if err != nil {
				return nil, fmt.Errorf("ecs: saving %q of entity %d: %w", info.name, id, err)
			}
			fmt.Fprintf(&out, `,%q:%s`, info.name, value)
		}
		out.WriteByte('}')
	}
	out.WriteByte(']')
	return out.Bytes(), nil
}

// Deserialize replaces everything in the world with entities saved by Serialize. If it
// returns an error, the world is left as it was.
func (w *World) Deserialize(data []byte) error {
	var list []map[string]json.RawMessage
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}

	loaded := NewWorld()
	for _, saved := range list {
		var id Entity
		if err := json.Unmarshal(saved["id"], &id); err != nil || id == NullEntity {
			return fmt.Errorf("ecs: saved entity has no valid id: %s", saved["id"])
		}
		for int(id) >= len(loaded.entities) {
			loaded.entities = append(loaded.entities, entityRecord{})
		}
		loaded.entities[id].alive = true

		for name, value := range saved {
			if name == "id" {
				continue
			}
			types.mu.Lock()
			info := types.byName[name]
			types.mu.Unlock()
			if info == nil {
				return fmt.Errorf("ecs: saved component %q is not registered", name)
			}
			if err := info.decode(loaded, id, value); err != nil {
				return fmt.Errorf("ecs: loading %q of entity %d: %w", name, id, err)
			}
		}
	}
	for id := len(loaded.entities) - 1; id > 0; id-- {
		if !loaded.entities[id].alive {
			loaded.freeList = append(loaded.freeList, Entity(id))
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	w.mustBeIdle("Deserialize")
	w.entities, w.freeList = loaded.entities, loaded.freeList
	w.archetypes, w.byMask = loaded.archetypes, loaded.byMask
	return nil
}
