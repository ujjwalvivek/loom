package renderer

import (
	"math"

	"github.com/go-gl/gl/v3.3-core/gl"
	loommath "github.com/ujjwalvivek/loom/math"
)

type Batcher struct {
	vao           uint32
	vbo           uint32
	ebo           uint32
	vertices      []float32
	maxQuads      int
	quadsCount    int
	activeTexture uint32
	activeShader  *Shader
	solidTex      *Texture
}

func NewBatcher(maxQuads int, solidTex *Texture) *Batcher {
	b := &Batcher{
		maxQuads:      maxQuads,
		vertices:      make([]float32, maxQuads*4*8), // 4 vertices, 8 floats per vertex [x, y, u, v, r, g, b, a]
		solidTex:      solidTex,
		activeTexture: solidTex.ID,
	}

	gl.GenVertexArrays(1, &b.vao)
	gl.GenBuffers(1, &b.vbo)
	gl.GenBuffers(1, &b.ebo)

	gl.BindVertexArray(b.vao)

	gl.BindBuffer(gl.ARRAY_BUFFER, b.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(b.vertices)*4, gl.Ptr(b.vertices), gl.DYNAMIC_DRAW)

	indices := make([]uint32, maxQuads*6)
	for i := 0; i < maxQuads; i++ {
		offset := uint32(i * 4)
		indices[i*6+0] = offset + 0
		indices[i*6+1] = offset + 1
		indices[i*6+2] = offset + 2
		indices[i*6+3] = offset + 2
		indices[i*6+4] = offset + 3
		indices[i*6+5] = offset + 0
	}
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, b.ebo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*4, gl.Ptr(indices), gl.STATIC_DRAW)

	// Layout Stride: 8 floats * 4 bytes = 32 bytes
	stride := int32(8 * 4)

	// Position (Location 0, Vec2)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, stride, 0)
	gl.EnableVertexAttribArray(0)

	// UV (Location 1, Vec2)
	gl.VertexAttribPointerWithOffset(1, 2, gl.FLOAT, false, stride, 2*4)
	gl.EnableVertexAttribArray(1)

	// Color (Location 2, Vec4)
	gl.VertexAttribPointerWithOffset(2, 4, gl.FLOAT, false, stride, 4*4)
	gl.EnableVertexAttribArray(2)

	gl.BindVertexArray(0)

	return b
}

// Quad is one textured rectangle. Angle turns it around its center, in radians,
// clockwise on screen.
type Quad struct {
	X, Y, W, H     float32
	U0, V0, U1, V1 float32
	Angle          float32
	Color          loommath.Color
}

func (b *Batcher) DrawQuad(q Quad, textureID uint32, shader *Shader) {
	if b.quadsCount >= b.maxQuads || textureID != b.activeTexture || b.activeShader == nil || shader.ID != b.activeShader.ID {
		b.Flush()
	}

	b.activeTexture = textureID
	b.activeShader = shader

	start := b.quadsCount * 32
	q.write(b.vertices[start : start+32])
	b.quadsCount++
}

// write fills in the 4 vertices, 8 floats each: x, y, u, v, r, g, b, a.
func (q Quad) write(v []float32) {
	// Top-left, top-right, bottom-right, bottom-left
	xs := [4]float32{q.X, q.X + q.W, q.X + q.W, q.X}
	ys := [4]float32{q.Y, q.Y, q.Y + q.H, q.Y + q.H}
	us := [4]float32{q.U0, q.U1, q.U1, q.U0}
	vs := [4]float32{q.V0, q.V0, q.V1, q.V1}

	if q.Angle != 0 {
		s, c := math.Sincos(float64(q.Angle))
		sin, cos := float32(s), float32(c)
		cx, cy := q.X+q.W/2, q.Y+q.H/2
		for i := range xs {
			dx, dy := xs[i]-cx, ys[i]-cy
			xs[i] = cx + dx*cos - dy*sin
			ys[i] = cy + dx*sin + dy*cos
		}
	}

	for i := range xs {
		vertex := v[i*8 : i*8+8]
		vertex[0], vertex[1] = xs[i], ys[i]
		vertex[2], vertex[3] = us[i], vs[i]
		vertex[4], vertex[5], vertex[6], vertex[7] = q.Color.R, q.Color.G, q.Color.B, q.Color.A
	}
}

func (b *Batcher) Flush() {
	if b.quadsCount == 0 {
		return
	}

	b.activeShader.Use()
	gl.ActiveTexture(gl.TEXTURE0)
	gl.BindTexture(gl.TEXTURE_2D, b.activeTexture)
	b.activeShader.SetUniform1i("u_Texture", 0)

	gl.BindBuffer(gl.ARRAY_BUFFER, b.vbo)
	// BufferSubData ensures we only send the written chunk of vertices to GPU
	gl.BufferSubData(gl.ARRAY_BUFFER, 0, b.quadsCount*32*4, gl.Ptr(&b.vertices[0]))

	gl.BindVertexArray(b.vao)
	gl.DrawElementsWithOffset(gl.TRIANGLES, int32(b.quadsCount*6), gl.UNSIGNED_INT, 0)
	gl.BindVertexArray(0)

	b.quadsCount = 0
}

func (b *Batcher) Delete() {
	gl.DeleteVertexArrays(1, &b.vao)
	gl.DeleteBuffers(1, &b.vbo)
	gl.DeleteBuffers(1, &b.ebo)
}
