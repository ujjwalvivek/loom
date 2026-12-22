package ecs

import "github.com/ujjwalvivek/loom/physics"

// Components that come with loom. Any other struct works the same way, without
// registering it, unless the world is saved with Serialize.

type Position struct {
	X, Y float32
}

type Velocity struct {
	X, Y float32
}

type Sprite struct {
	TextureID      uint32
	U0, V0, U1, V1 float32
	FlipX, FlipY   bool
	Angle          float32
}

type PhysicsBody struct {
	Handle physics.BodyHandle
}

type Parent struct {
	Entity Entity
}

type Children struct {
	List []Entity
}

func init() {
	Register[Position]("position")
	Register[Velocity]("velocity")
	Register[Sprite]("sprite")
	Register[PhysicsBody]("physics")
	Register[Parent]("parent")
	Register[Children]("children")
}
