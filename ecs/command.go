package ecs

import "sync"

// CommandBuffer records changes to make later, when nothing goes through the world.
type CommandBuffer struct {
	mu       sync.Mutex
	commands []func(*World)
}

func NewCommandBuffer() *CommandBuffer {
	return &CommandBuffer{}
}

func (cb *CommandBuffer) record(command func(*World)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.commands = append(cb.commands, command)
}

// AddLater schedules a component addition.
func AddLater[T any](cb *CommandBuffer, entity Entity, value T) {
	cb.record(func(w *World) { Add(w, entity, value) })
}

// RemoveLater schedules a component removal.
func RemoveLater[T any](cb *CommandBuffer, entity Entity) {
	cb.record(func(w *World) { Remove[T](w, entity) })
}

// Destroy schedules an entity destruction.
func (cb *CommandBuffer) Destroy(entity Entity) {
	cb.record(func(w *World) { w.Destroy(entity) })
}

// Merge makes all recorded changes, in order, and empties the buffer.
func (cb *CommandBuffer) Merge(world *World) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	for i, command := range cb.commands {
		command(world)
		cb.commands[i] = nil
	}
	cb.commands = cb.commands[:0]
}
