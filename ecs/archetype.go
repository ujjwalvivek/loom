package ecs

// archetype holds all entities that have exactly the same kinds of components. Each
// kind is one column, so going through them is fast.
type archetype struct {
	mask     mask
	types    []*typeInfo
	entities []Entity
	columns  []column // in the order of types
	index    [maxTypes]int16
}

func newArchetype(m mask) *archetype {
	a := &archetype{mask: m}
	for id := range maxTypes {
		t := ComponentType(id)
		a.index[t] = -1
		if m.has(t) {
			info := typeByID(t)
			a.index[t] = int16(len(a.columns))
			a.types = append(a.types, info)
			a.columns = append(a.columns, info.newColumn())
		}
	}
	return a
}

// column returns the components of type t, or nil if these entities have none.
func (a *archetype) column(t ComponentType) column {
	if i := a.index[t]; i >= 0 {
		return a.columns[i]
	}
	return nil
}

// add appends an entity with zero components and returns its row.
func (a *archetype) add(entity Entity) int {
	a.entities = append(a.entities, entity)
	for _, c := range a.columns {
		c.grow()
	}
	return len(a.entities) - 1
}

// remove deletes a row by moving the last one into its place. It returns the entity
// that moved, or NullEntity.
func (a *archetype) remove(row int) Entity {
	last := len(a.entities) - 1
	moved := NullEntity
	if row != last {
		moved = a.entities[last]
		a.entities[row] = moved
	}
	a.entities = a.entities[:last]
	for _, c := range a.columns {
		c.remove(row)
	}
	return moved
}

// column is a list of components of one type.
type column interface {
	grow()
	remove(row int)
	copyFrom(from column, fromRow, row int)
	at(row int) any
}

type columnOf[T any] struct {
	values []T
}

func (c *columnOf[T]) grow() {
	var zero T
	c.values = append(c.values, zero)
}

func (c *columnOf[T]) remove(row int) {
	var zero T
	last := len(c.values) - 1
	c.values[row] = c.values[last]
	c.values[last] = zero // let go of anything it points to
	c.values = c.values[:last]
}

func (c *columnOf[T]) copyFrom(from column, fromRow, row int) {
	c.values[row] = from.(*columnOf[T]).values[fromRow]
}

func (c *columnOf[T]) at(row int) any {
	return &c.values[row]
}
