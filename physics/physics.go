package physics

import (
	"sync/atomic"
	"time"

	loommath "github.com/ujjwalvivek/loom/math"
)

type CommandType byte

const (
	CmdAddBody    CommandType = 0
	CmdRemoveBody CommandType = 1
	CmdSetVelocity CommandType = 2
	CmdSetPosition CommandType = 3
	CmdStop        CommandType = 4
)

type PhysicsCommand struct {
	Type      CommandType
	Handle    BodyHandle
	Entity    uint32
	Bounds    loommath.Rect
	Velocity  loommath.Vec2
	LayerMask uint32
}

// Contacts are the sides on which a body rests against another one it collides with.
type Contacts struct {
	Left, Right, Above, Below bool
}

type BodyState struct {
	Handle BodyHandle
	Entity uint32
	Pos    loommath.Vec2
	Size   loommath.Vec2

	// Velocity is what is left after the last step: zero into anything it hit.
	Velocity loommath.Vec2
	// Touching is only filled in for bodies that were given a velocity at some point.
	Touching Contacts
}

type PhysicsState struct {
	Bodies []BodyState
}

func (ps *PhysicsState) Reset() {
	ps.Bodies = ps.Bodies[:0]
}

type PhysicsSystem struct {
	Commands    chan PhysicsCommand
	StateChan   chan *PhysicsState // holds only the newest snapshot
	RecycleChan chan *PhysicsState
	
	nextHandle   uint32
	currentState *PhysicsState
}

func NewPhysicsSystem() *PhysicsSystem {
	return &PhysicsSystem{
		Commands:    make(chan PhysicsCommand, 256),
		StateChan:   make(chan *PhysicsState, 1),
		RecycleChan: make(chan *PhysicsState, 2),
	}
}

func (ps *PhysicsSystem) AddBody(entity uint32, bounds loommath.Rect, layerMask uint32) BodyHandle {
	handle := BodyHandle(atomic.AddUint32(&ps.nextHandle, 1))
	ps.Commands <- PhysicsCommand{
		Type:      CmdAddBody,
		Handle:    handle,
		Entity:    entity,
		Bounds:    bounds,
		LayerMask: layerMask,
	}
	return handle
}

func (ps *PhysicsSystem) RemoveBody(handle BodyHandle) {
	ps.Commands <- PhysicsCommand{
		Type:   CmdRemoveBody,
		Handle: handle,
	}
}

func (ps *PhysicsSystem) SetVelocity(handle BodyHandle, velocity loommath.Vec2) {
	ps.Commands <- PhysicsCommand{
		Type:     CmdSetVelocity,
		Handle:   handle,
		Velocity: velocity,
	}
}

func (ps *PhysicsSystem) SetPosition(handle BodyHandle, pos loommath.Vec2) {
	ps.Commands <- PhysicsCommand{
		Type:     CmdSetPosition,
		Handle:   handle,
		Bounds:   loommath.Rect{X: pos.X, Y: pos.Y}, // uses X, Y from Bounds
	}
}

// Sync takes in the newest physics snapshot, if there is one since the last call.
// Call it once per frame before reading positions.
func (ps *PhysicsSystem) Sync() {
	select {
	case state := <-ps.StateChan:
		ps.UpdateState(state)
	default:
	}
}

// UpdateState matches main thread's state updates from physics
func (ps *PhysicsSystem) UpdateState(newState *PhysicsState) {
	if ps.currentState != nil {
		select {
		case ps.RecycleChan <- ps.currentState:
		default:
			// drop if recycle full to prevent blocking
		}
	}
	ps.currentState = newState
}

// Query performs a thread-safe bounding box scan against the latest physics state on the main thread.
func (ps *PhysicsSystem) Query(rect loommath.Rect) []BodyState {
	if ps.currentState == nil {
		return nil
	}
	
	var results []BodyState
	for _, body := range ps.currentState.Bodies {
		bRect := loommath.Rect{X: body.Pos.X, Y: body.Pos.Y, W: body.Size.X, H: body.Size.Y}
		if rect.Intersects(bRect) {
			results = append(results, body)
		}
	}
	return results
}

// Body returns the latest state of one body, and false if there is none yet.
func (ps *PhysicsSystem) Body(handle BodyHandle) (BodyState, bool) {
	if ps.currentState != nil {
		for _, body := range ps.currentState.Bodies {
			if body.Handle == handle {
				return body, true
			}
		}
	}
	return BodyState{}, false
}

func (ps *PhysicsSystem) Start(fps int, closeChan chan struct{}) {
	w := newWorld()

	fixedDt := 1.0 / float32(fps)
	ticker := time.NewTicker(time.Duration(int64(fixedDt * 1e9)))
	defer ticker.Stop()

	for {
		select {
		case <-closeChan:
			return
		case <-ticker.C:
			ps.processCommands(w)
			w.step(fixedDt)
			ps.publish(w)
		}
	}
}

// publish hands the current body positions to the main thread. A snapshot it has
// not picked up yet is replaced, so it always gets the newest one.
func (ps *PhysicsSystem) publish(w *world) {
	var state *PhysicsState
	select {
	case state = <-ps.StateChan:
		state.Reset()
	default:
		select {
		case state = <-ps.RecycleChan:
			state.Reset()
		default:
			state = &PhysicsState{Bodies: make([]BodyState, 0, len(w.bodies))}
		}
	}

	for _, b := range w.bodies {
		state.Bodies = append(state.Bodies, BodyState{
			Handle: b.Handle,
			Entity: b.Entity,
			Pos:    loommath.Vec2{X: b.Bounds.X, Y: b.Bounds.Y},
			Size:   loommath.Vec2{X: b.Bounds.W, Y: b.Bounds.H},

			Velocity: b.Velocity,
			Touching: b.touching,
		})
	}

	// Never blocks: only this goroutine sends, and the slot was emptied above
	ps.StateChan <- state
}

func (ps *PhysicsSystem) processCommands(w *world) {
	for {
		select {
		case cmd := <-ps.Commands:
			switch cmd.Type {
			case CmdAddBody:
				w.add(&Body{
					Handle:    cmd.Handle,
					Entity:    cmd.Entity,
					Bounds:    cmd.Bounds,
					Velocity:  cmd.Velocity,
					LayerMask: cmd.LayerMask,
					Active:    true,
				})
			case CmdRemoveBody:
				w.remove(cmd.Handle)
			case CmdSetVelocity:
				if b, ok := w.byHandle[cmd.Handle]; ok {
					b.Velocity = cmd.Velocity
					b.moves = true
				}
			case CmdSetPosition:
				if b, ok := w.byHandle[cmd.Handle]; ok {
					b.Bounds.X = cmd.Bounds.X
					b.Bounds.Y = cmd.Bounds.Y
				}
			case CmdStop:
				return
			}
		default:
			return
		}
	}
}

// Math helpers
func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func absF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
