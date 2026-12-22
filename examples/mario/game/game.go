// Package game is the Mario demo: its level, rules and sounds, and a look for each
// kind of screen. It runs in a window or a terminal.
package game

import (
	"math"

	"github.com/ujjwalvivek/loom/ecs"
	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/input"
	loommath "github.com/ujjwalvivek/loom/math"
)

// Look draws the game. The rules are the same whichever one is used.
type Look interface {
	draw(s *MarioScene, ctx *engine.Context)
}

var (
	// Detailed is drawn for a screen of 1280 by 720 pixels.
	Detailed Look = detailed{}
	// Blocky is drawn pixel for pixel for a screen of 120 by 72, small enough for a terminal.
	Blocky Look = blocky{}
)

// New returns the game, ready to run.
func New(look Look) *MarioScene {
	return &MarioScene{look: look}
}

type GameState int

const (
	StateStartScreen GameState = 0
	StatePlaying     GameState = 1
	StateGameOver    GameState = 2
	StateWin         GameState = 3
)

type MarioScene struct {
	look          Look
	lvl           *Level
	player        *Player
	goombas       []*Goomba
	camX          float32
	coinAnimTimer float32
	runAnimTimer  float32
	runAnimFrame  int
	levelTimer    float32
	gameOverDelay float32
	state         GameState
}

func (s *MarioScene) Load(ctx *engine.Context) {
	s.lvl = NewLevel(ctx)

	s.player = SpawnPlayer(ctx, s.lvl.PlayerSpawn)
	s.goombas = make([]*Goomba, 0)
	for _, spawn := range s.lvl.GoombaSpawns {
		s.goombas = append(s.goombas, SpawnGoomba(ctx, spawn))
	}

	s.camX = 0
	s.levelTimer = 400.0
	s.gameOverDelay = 0.0
	s.state = StateStartScreen // Start on the Title Screen

	// Start BGM chiptune immediately on load so it plays on start screen
	SetupMarioAudio(ctx)
}

func (s *MarioScene) Update(ctx *engine.Context, dt float32) {
	switch s.state {
	case StateStartScreen:
		// Cinematic panning of the camera
		s.camX += dt * 80.0
		if s.camX > float32(GridCols*TileWidth-640) {
			s.camX = 0 // loop back
		}

		// Toggle flashing animation timer
		s.coinAnimTimer += dt
		if s.coinAnimTimer >= 0.4 {
			s.coinAnimTimer = 0.0
		}

		// Press Space or Enter to start the game
		if ctx.Input.KeyPressed(input.KeySpace) || ctx.Input.KeyPressed(input.KeyEnter) {
			s.state = StatePlaying
			s.camX = 0 // reset camera for player
		}
		return

	case StateGameOver:
		s.gameOverDelay -= dt
		if s.gameOverDelay <= 0 {
			s.Unload(ctx)
			s.Load(ctx)
			return
		}
		// Let gravity pull dead player down screen
		s.goombas = UpdateEntities(ctx, s.lvl, s.player, s.goombas, dt)
		return

	case StateWin:
		s.gameOverDelay += dt
		if s.gameOverDelay >= 4.0 {
			if ctx.Input.KeyPressed(input.KeySpace) || ctx.Input.KeyPressed(input.KeyEnter) {
				s.Unload(ctx)
				s.Load(ctx)
				return
			}
		}
		// Hold player static
		s.player.Velocity = loommath.Vec2{}
		ctx.Physics.SetVelocity(s.player.Body, s.player.Velocity)
		return

	case StatePlaying:
		// Decrement game time limit
		s.levelTimer -= dt * 1.5
		if s.levelTimer <= 0 {
			s.levelTimer = 0
			s.triggerDeath(ctx)
			return
		}

		// Read inputs
		leftPressed := ctx.Input.KeyDown(input.KeyA) || ctx.Input.KeyDown(input.KeyLeft)
		rightPressed := ctx.Input.KeyDown(input.KeyD) || ctx.Input.KeyDown(input.KeyRight)
		jumpPressed := ctx.Input.KeyDown(input.KeySpace) || ctx.Input.KeyDown(input.KeyW) || ctx.Input.KeyDown(input.KeyUp)
		shiftPressed := ctx.Input.KeyDown(input.KeyLeftShift) || ctx.Input.KeyDown(input.KeyRightShift)

		// Physics Tuning: Snappy controls
		accel := float32(2200.0)
		friction := float32(2800.0)
		maxSpeed := float32(220.0) // Walk speed

		if shiftPressed {
			maxSpeed = 340.0 // Run speed
			accel = 3200.0
		}

		// Horizontal Movement
		if rightPressed {
			if s.player.Velocity.X < 0 {
				s.player.Velocity.X += accel * 2.5 * dt // Skid turn boost
			} else {
				s.player.Velocity.X += accel * dt
			}
			if s.player.Velocity.X > maxSpeed {
				s.player.Velocity.X = maxSpeed
			}
			s.player.FacingLeft = false
		} else if leftPressed {
			if s.player.Velocity.X > 0 {
				s.player.Velocity.X -= accel * 2.5 * dt // Skid turn boost
			} else {
				s.player.Velocity.X -= accel * dt
			}
			if s.player.Velocity.X < -maxSpeed {
				s.player.Velocity.X = -maxSpeed
			}
			s.player.FacingLeft = true
		} else {
			// Fast friction stop on release
			if s.player.Velocity.X > 0 {
				s.player.Velocity.X -= friction * dt
				if s.player.Velocity.X < 0 {
					s.player.Velocity.X = 0
				}
			} else if s.player.Velocity.X < 0 {
				s.player.Velocity.X += friction * dt
				if s.player.Velocity.X > 0 {
					s.player.Velocity.X = 0
				}
			}
		}

		// Asymmetric Gravity: Fall faster than rising for snappy game feel
		gravity := float32(2800.0) // Rising gravity
		if s.player.Velocity.Y > 0 {
			gravity = 3800.0 // Snappy heavy falls
		}
		s.player.Velocity.Y += gravity * dt
		if s.player.Velocity.Y > 800.0 {
			s.player.Velocity.Y = 800.0 // terminal velocity
		}

		// Jump height variable holding acceleration
		if jumpPressed && s.player.IsGrounded {
			s.player.Velocity.Y = -760.0
			s.player.Jumping = true
			s.player.JumpHold = 0.0
			ctx.Audio.PlaySound(JumpPatch)
		} else if jumpPressed && s.player.Jumping {
			s.player.JumpHold += dt
			if s.player.JumpHold < 0.22 {
				// Counteract gravity to jump higher while holding
				s.player.Velocity.Y -= 900.0 * dt
			} else {
				s.player.Jumping = false
			}
		} else {
			s.player.Jumping = false
		}

		// Query latest coordinates from physics thread
		activeBodies := ctx.Physics.Query(loommath.Rect{X: s.camX - 300, Y: -1000, W: 1500, H: 2500})
		for _, b := range activeBodies {
			if b.Handle == s.player.Body {
				posVal := ctx.ECS.Get(s.player.Entity, ecs.TypePosition)
				if posVal != nil {
					p := posVal.(*ecs.Position)
					p.X = b.Pos.X
					p.Y = b.Pos.Y
				}
			}
			for _, g := range s.goombas {
				if b.Handle == g.Body && g.Alive {
					gPosVal := ctx.ECS.Get(g.Entity, ecs.TypePosition)
					if gPosVal != nil {
						gp := gPosVal.(*ecs.Position)
						gp.X = b.Pos.X
						gp.Y = b.Pos.Y
					}
				}
			}
		}

		// Tick entity loops
		s.goombas = UpdateEntities(ctx, s.lvl, s.player, s.goombas, dt)

		// Tick visual tile bounces
		s.lvl.Update(dt)

		// Check coin collections
		playerPosVal := ctx.ECS.Get(s.player.Entity, ecs.TypePosition)
		if playerPosVal != nil {
			p := playerPosVal.(*ecs.Position)
			px := int((p.X + 16) / TileWidth)
			py := int((p.Y + 19) / TileHeight)
			if px >= 0 && px < GridCols && py >= 0 && py < GridRows {
				tile := s.lvl.Grid[py][px]
				if tile.Type == TileCoin {
					tile.Type = TileAir
					s.player.Coins++
					s.player.Score += 200
					ctx.Audio.PlaySound(CoinPatch)
				}
			}

			// Falling into pit death
			if p.Y > 730.0 {
				s.triggerDeath(ctx)
				return
			}
		}

		// State check for death or win transition
		if !s.player.Alive {
			s.state = StateGameOver
			s.gameOverDelay = 3.0
			return
		}
		if s.player.Win {
			s.state = StateWin
			s.gameOverDelay = 0.0
			return
		}

		// Horizontal Camera scroll clamped to grid margins
		if playerPosVal != nil {
			p := playerPosVal.(*ecs.Position)
			targetCamX := p.X - 640.0/2.0
			if targetCamX < 0 {
				targetCamX = 0
			}
			maxCamX := float32(GridCols*TileWidth - 640)
			if targetCamX > maxCamX {
				targetCamX = maxCamX
			}
			s.camX += (targetCamX - s.camX) * 10.0 * dt
		}

		// Update animation cycles
		s.coinAnimTimer += dt
		if s.coinAnimTimer >= 0.4 {
			s.coinAnimTimer = 0.0
		}

		if float32(math.Abs(float64(s.player.Velocity.X))) > 10.0 && s.player.IsGrounded {
			s.runAnimTimer += dt
			if s.runAnimTimer >= 0.08 {
				s.runAnimTimer = 0.0
				s.runAnimFrame = (s.runAnimFrame + 1) % 2
			}
		} else {
			s.runAnimFrame = 0
		}
	}
}

func (s *MarioScene) triggerDeath(ctx *engine.Context) {
	s.player.Alive = false
	s.player.DeathTimer = 3.0
	s.player.Velocity = loommath.Vec2{X: 0, Y: -350.0}
	ctx.Physics.RemoveBody(s.player.Body)
	ctx.Audio.StopMusic()
	ctx.Audio.PlaySound(BumpPatch)
	s.state = StateGameOver
	s.gameOverDelay = 3.0
}

func (s *MarioScene) Unload(ctx *engine.Context) {
	ctx.Audio.StopMusic()

	// Load builds everything again, so take out all it added to physics and the ECS
	s.lvl.Unload(ctx)
	ctx.Physics.RemoveBody(s.player.Body)
	ctx.ECS.Destroy(s.player.Entity)
	for _, g := range s.goombas {
		ctx.Physics.RemoveBody(g.Body)
		ctx.ECS.Destroy(g.Entity)
	}
}

func (s *MarioScene) Render(ctx *engine.Context) {
	s.look.draw(s, ctx)
}
