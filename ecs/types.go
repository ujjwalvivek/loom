package ecs

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

// ComponentType identifies a kind of component. Get it with TypeOf.
type ComponentType uint8

// maxTypes is how many kinds of component one program can use.
const maxTypes = 256

// typeInfo is what the world has to know about a component type it can't name.
type typeInfo struct {
	id        ComponentType
	goType    reflect.Type
	name      string // set by Register
	newColumn func() column
	decode    func(w *World, entity Entity, data []byte) error
}

// The types are shared by all worlds. Each one gets the next number when it is first used.
var types struct {
	mu     sync.Mutex
	byType sync.Map // reflect.Type to *typeInfo
	byID   [maxTypes]*typeInfo
	byName map[string]*typeInfo
	count  int
}

// TypeOf returns the type of component T, for a system to say what it reads and writes.
func TypeOf[T any]() ComponentType {
	return infoOf[T]().id
}

func infoOf[T any]() *typeInfo {
	goType := reflect.TypeFor[T]()
	if info, ok := types.byType.Load(goType); ok {
		return info.(*typeInfo)
	}

	types.mu.Lock()
	defer types.mu.Unlock()
	if info, ok := types.byType.Load(goType); ok {
		return info.(*typeInfo) // another goroutine was faster
	}
	if types.count == maxTypes {
		panic(fmt.Sprintf("ecs: %v is one component type too many, the limit is %d", goType, maxTypes))
	}
	info := &typeInfo{
		id:        ComponentType(types.count),
		goType:    goType,
		newColumn: func() column { return &columnOf[T]{} },
		decode: func(w *World, entity Entity, data []byte) error {
			var value T
			if err := json.Unmarshal(data, &value); err != nil {
				return err
			}
			Add(w, entity, value)
			return nil
		},
	}
	types.byID[info.id] = info
	types.count++
	types.byType.Store(goType, info)
	return info
}

func typeByID(id ComponentType) *typeInfo {
	types.mu.Lock()
	defer types.mu.Unlock()
	return types.byID[id]
}

// Register gives component T a name in saved worlds. Serialize and Deserialize only
// know registered components, so call it for each of your own at start-up.
func Register[T any](name string) {
	info := infoOf[T]()

	types.mu.Lock()
	defer types.mu.Unlock()
	if name == "" || name == "id" {
		panic(fmt.Sprintf("ecs: component %v can't be named %q", info.goType, name))
	}
	if other, taken := types.byName[name]; taken && other != info {
		panic(fmt.Sprintf("ecs: component name %q is used by both %v and %v", name, other.goType, info.goType))
	}
	if types.byName == nil {
		types.byName = make(map[string]*typeInfo)
	}
	delete(types.byName, info.name)
	info.name = name
	types.byName[name] = info
}

// mask is a set of component types.
type mask [maxTypes / 64]uint64

func (m mask) has(t ComponentType) bool {
	return m[t/64]&(1<<(t%64)) != 0
}

func (m mask) with(t ComponentType) mask {
	m[t/64] |= 1 << (t % 64)
	return m
}

func (m mask) without(t ComponentType) mask {
	m[t/64] &^= 1 << (t % 64)
	return m
}

func (m mask) hasAll(other mask) bool {
	for i := range m {
		if m[i]&other[i] != other[i] {
			return false
		}
	}
	return true
}
