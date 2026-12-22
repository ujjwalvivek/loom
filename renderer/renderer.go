package renderer

import (
	"log"
	"math"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/font"
	loommath "github.com/ujjwalvivek/loom/math"
)

type SpriteOptions struct {
	U0, V0, U1, V1 float32
	FlipX          bool
	FlipY          bool
	Angle          float32        // radians around the center, clockwise on screen
	Tint           loommath.Color // multiplies the texture. The zero value leaves it as it is
}

// RenderSystem is the canvas of a window.
type RenderSystem struct {
	width       int32
	height      int32
	batcher     *Batcher
	postfx      *PostFX
	Camera      *engine.Camera
	solidTex    *Texture
	radialTex   *Texture
	noiseTex    *Texture
	batchShader *Shader
	proj        [16]float32

	// PostFX is applied to the finished frame and can change at any time.
	// Set it to NoPostFX to show the frame as it was drawn.
	PostFX PostFXSettings
}

// NewRenderSystem needs a current OpenGL context. World positions are seen through camera.
func NewRenderSystem(width, height int32, camera *engine.Camera) *RenderSystem {
	// Create a 1x1 solid white texture for drawing solid colored shapes
	solidTex := GenerateSolidTexture(loommath.Color{R: 1, G: 1, B: 1, A: 1})
	radialTex := GenerateRadialGradient(256)
	noiseTex := GenerateNoiseTexture(256, 12345)

	// Compile batch rendering shaders
	shader, err := NewShader(batchVertexShader, batchFragmentShader)
	if err != nil {
		log.Fatalln("Failed to compile render system batch shader:", err)
	}

	batcher := NewBatcher(8192, solidTex)
	postfx := NewPostFX(width, height)

	return &RenderSystem{
		width:       width,
		height:      height,
		batcher:     batcher,
		postfx:      postfx,
		Camera:      camera,
		solidTex:    solidTex,
		radialTex:   radialTex,
		noiseTex:    noiseTex,
		batchShader: shader,
		PostFX:      DefaultPostFX,
	}
}

func (rs *RenderSystem) Begin() {
	rs.postfx.Begin()
	gl.ClearColor(0.0, 0.0, 0.0, 1.0)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	// Upload camera projection matrix to batch shader
	rs.setProjection(rs.Camera)
}

func (rs *RenderSystem) End(time float32) {
	rs.batcher.Flush()
	rs.postfx.End(time, rs.PostFX)
}

// Size is the size of the screen in pixels.
func (rs *RenderSystem) Size() (width, height float32) {
	return float32(rs.width), float32(rs.height)
}

func (rs *RenderSystem) Clear(color loommath.Color) {
	gl.ClearColor(color.R, color.G, color.B, color.A)
	gl.Clear(gl.COLOR_BUFFER_BIT)
}

func (rs *RenderSystem) Rect(pos, size loommath.Vec2, color loommath.Color) {
	rs.batcher.DrawQuad(Quad{
		X: pos.X, Y: pos.Y, W: size.X, H: size.Y,
		U1: 1, V1: 1,
		Color: color,
	}, rs.solidTex.ID, rs.batchShader)
}

func (rs *RenderSystem) Sprite(pos, size loommath.Vec2, textureID uint32, options SpriteOptions) {
	u0, v0, u1, v1 := options.U0, options.V0, options.U1, options.V1
	if u1 == 0 && v1 == 0 {
		u1, v1 = 1, 1
	}

	if options.FlipX {
		u0, u1 = u1, u0
	}
	if options.FlipY {
		v0, v1 = v1, v0
	}

	// Simple check: if textureID is 0, default to solid texture
	tid := textureID
	if tid == 0 {
		tid = rs.solidTex.ID
	}

	tint := options.Tint
	if tint == (loommath.Color{}) {
		tint = loommath.ColorWhite
	}

	rs.batcher.DrawQuad(Quad{
		X: pos.X, Y: pos.Y, W: size.X, H: size.Y,
		U0: u0, V0: v0, U1: u1, V1: v1,
		Angle: options.Angle,
		Color: tint,
	}, tid, rs.batchShader)
}

func (rs *RenderSystem) Circle(pos loommath.Vec2, radius float32, color loommath.Color) {
	// Draw using pre-generated radial texture
	rs.batcher.DrawQuad(Quad{
		X: pos.X - radius, Y: pos.Y - radius, W: radius * 2, H: radius * 2,
		U1: 1, V1: 1,
		Color: color,
	}, rs.radialTex.ID, rs.batchShader)
}

func (rs *RenderSystem) Line(a, b loommath.Vec2, color loommath.Color, thickness float32) {
	if a == b {
		return
	}
	rs.batcher.DrawQuad(lineQuad(a, b, color, thickness), rs.solidTex.ID, rs.batchShader)
}

// Text draws one line in the built-in pixel font. Size is the height of the letters.
func (rs *RenderSystem) Text(text string, pos loommath.Vec2, size float32, color loommath.Color) {
	font.Draw(rs, text, pos.X, pos.Y, size/font.Height, color)
}

// TextWidth measures text drawn at a size.
func (rs *RenderSystem) TextWidth(text string, size float32) float32 {
	return font.TextWidth(len(text), size/font.Height)
}

// lineQuad is a thin rectangle from a to b, turned to point from one to the other.
func lineQuad(a, b loommath.Vec2, color loommath.Color, thickness float32) Quad {
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	length := float32(math.Hypot(dx, dy))
	return Quad{
		X: (a.X + b.X - length) / 2, Y: (a.Y + b.Y - thickness) / 2, W: length, H: thickness,
		U1: 1, V1: 1,
		Angle: float32(math.Atan2(dy, dx)),
		Color: color,
	}
}

func (rs *RenderSystem) GetSolidTexture() *Texture {
	return rs.solidTex
}

func (rs *RenderSystem) GetRadialTexture() *Texture {
	return rs.radialTex
}

func (rs *RenderSystem) GetNoiseTexture() *Texture {
	return rs.noiseTex
}

func (rs *RenderSystem) SetUISpace(uiSpace bool) {
	// Flush current batch to push world quads before we change projection
	rs.batcher.Flush()

	if uiSpace {
		// Centered camera representing static screen coordinates (0 to width, 0 to height)
		rs.setProjection(&engine.Camera{
			Pos:  loommath.Vec2{X: float32(rs.width) / 2.0, Y: float32(rs.height) / 2.0},
			Zoom: 1.0,
		})
	} else {
		rs.setProjection(rs.Camera)
	}
}

func (rs *RenderSystem) setProjection(camera *engine.Camera) {
	rs.proj = camera.GetProjectionMatrix(float32(rs.width), float32(rs.height))
	rs.batchShader.Use()
	rs.batchShader.SetUniformMat4("u_Proj", &rs.proj)
}

func (rs *RenderSystem) Delete() {
	rs.batcher.Delete()
	rs.postfx.Delete()
	rs.solidTex.Delete()
	rs.radialTex.Delete()
	rs.noiseTex.Delete()
	rs.batchShader.Delete()
}

// Shader definitions
const batchVertexShader = `
#version 330 core
layout (location = 0) in vec2 aPos;
layout (location = 1) in vec2 aTexCoords;
layout (location = 2) in vec4 aColor;

out vec2 TexCoords;
out vec4 Color;

uniform mat4 u_Proj;

void main() {
    TexCoords = aTexCoords;
    Color = aColor;
    gl_Position = u_Proj * vec4(aPos, 0.0, 1.0);
}
` + "\x00"

const batchFragmentShader = `
#version 330 core
out vec4 FragColor;

in vec2 TexCoords;
in vec4 Color;

uniform sampler2D u_Texture;

void main() {
    FragColor = texture(u_Texture, TexCoords) * Color;
}
` + "\x00"
