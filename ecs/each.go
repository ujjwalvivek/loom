package ecs

import "iter"

// Pair holds two components of one entity, to read or change.
type Pair[A, B any] struct {
	A *A
	B *B
}

// Triple holds three components of one entity, to read or change.
type Triple[A, B, C any] struct {
	A *A
	B *B
	C *C
}

// Each goes through all entities that have component A. To add or remove entities or
// components meanwhile, record it in a CommandBuffer and merge that after the loop.
func Each[A any](w *World) iter.Seq2[Entity, *A] {
	a := TypeOf[A]()
	return func(yield func(Entity, *A) bool) {
		w.busy.Add(1)
		defer w.busy.Add(-1)
		for _, arch := range w.matching(mask{}.with(a)) {
			as := valuesOf[A](arch, a)
			for row, entity := range arch.entities {
				if !yield(entity, &as[row]) {
					return
				}
			}
		}
	}
}

// Each2 goes through all entities that have both components, like Each.
func Each2[A, B any](w *World) iter.Seq2[Entity, Pair[A, B]] {
	a, b := TypeOf[A](), TypeOf[B]()
	return func(yield func(Entity, Pair[A, B]) bool) {
		w.busy.Add(1)
		defer w.busy.Add(-1)
		for _, arch := range w.matching(mask{}.with(a).with(b)) {
			as, bs := valuesOf[A](arch, a), valuesOf[B](arch, b)
			for row, entity := range arch.entities {
				if !yield(entity, Pair[A, B]{&as[row], &bs[row]}) {
					return
				}
			}
		}
	}
}

// Each3 goes through all entities that have all three components, like Each.
func Each3[A, B, C any](w *World) iter.Seq2[Entity, Triple[A, B, C]] {
	a, b, c := TypeOf[A](), TypeOf[B](), TypeOf[C]()
	return func(yield func(Entity, Triple[A, B, C]) bool) {
		w.busy.Add(1)
		defer w.busy.Add(-1)
		for _, arch := range w.matching(mask{}.with(a).with(b).with(c)) {
			as, bs, cs := valuesOf[A](arch, a), valuesOf[B](arch, b), valuesOf[C](arch, c)
			for row, entity := range arch.entities {
				if !yield(entity, Triple[A, B, C]{&as[row], &bs[row], &cs[row]}) {
					return
				}
			}
		}
	}
}

// matching returns the archetypes with at least these components. Call it while busy, so
// that no component can move until the caller is done.
func (w *World) matching(m mask) []*archetype {
	w.mu.RLock()
	defer w.mu.RUnlock()
	var found []*archetype
	for _, arch := range w.archetypes {
		if arch.mask.hasAll(m) && len(arch.entities) > 0 {
			found = append(found, arch)
		}
	}
	return found
}

func valuesOf[T any](arch *archetype, t ComponentType) []T {
	return arch.column(t).(*columnOf[T]).values
}
