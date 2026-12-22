package perf

import (
	"strconv"

	"github.com/ujjwalvivek/loom/font"
	loommath "github.com/ujjwalvivek/loom/math"
)

type OverlayRenderer interface {
	Rect(pos, size loommath.Vec2, color loommath.Color)
}

const (
	panelW, panelH = 456, 424
	panelPad       = 20
	textScale      = 2
	barW           = 3 // one graph bar per frame
	plotH          = 100
	keyW, keyH     = 60, 24

	// Range of the tuning sliders
	GOGCMin, GOGCMax         = 10, 300 // percent
	MemLimitMin, MemLimitMax = 16, 512 // MB
)

// Colors stay below the bloom threshold so the text is not blurred by post-FX.
var (
	colPanel  = loommath.ColorFromRGBA8(12, 14, 24, 240)
	colBorder = loommath.ColorFromRGBA8(62, 68, 98, 255)
	colWell   = loommath.ColorFromRGBA8(24, 28, 44, 255)
	colText   = loommath.ColorFromRGBA8(212, 214, 222, 255)
	colDim    = loommath.ColorFromRGBA8(134, 140, 168, 255)
	colOK     = loommath.ColorFromRGBA8(72, 178, 136, 255)
	colLate   = loommath.ColorFromRGBA8(236, 160, 48, 255)
	colGC     = loommath.ColorFromRGBA8(240, 72, 110, 255)
	colHeap   = loommath.ColorFromRGBA8(84, 152, 232, 255)
)

// RenderOverlay draws the performance panel. It sits a little below the top edge,
// which most games use for their HUD, and does not allocate.
func RenderOverlay(r OverlayRenderer, ps *PerfSystem, stats FrameStats, targetFPS int, windowWidth, windowHeight float32) {
	x0, y0 := float32(16), windowHeight/6
	left, right := x0+panelPad, x0+panelW-panelPad

	rect(r, x0, y0, panelW, panelH, colBorder)
	rect(r, x0+1, y0+1, panelW-2, panelH-2, colPanel)

	var scratch [32]byte
	num := func(v float32, decimals int, unit string) []byte {
		return append(strconv.AppendFloat(scratch[:0], float64(v), 'f', decimals, 32), unit...)
	}
	label := func(s string, y float32) { font.Draw(r, s, left, y, textScale, colDim) }
	value := func(s []byte, y float32) { font.DrawRight(r, s, right, y, textScale, colText) }

	budget := 1000 / float32(targetFPS)

	// Frame rate
	y := y0 + panelPad
	fpsColor := colOK
	if isLate(stats.FrameTimeMs, budget) {
		fpsColor = colLate
	}
	fps := num(stats.FPS, 0, "")
	font.Draw(r, fps, left, y, 6, fpsColor)
	font.Draw(r, "FPS", left+font.TextWidth(len(fps), 6)+12, y+28, textScale, colDim)
	font.Draw(r, "P50", right-150, y, textScale, colDim)
	value(num(stats.P50Ms, 1, " MS"), y)
	font.Draw(r, "P99", right-150, y+28, textScale, colDim)
	value(num(stats.P99Ms, 1, " MS"), y+28)

	// Frame time graph, oldest frame on the left. The dotted line is the target.
	y += 64
	label("FRAME TIME", y)
	value(num(stats.FrameTimeMs, 1, " MS"), y)
	y += 22
	plotW := float32(len(ps.FrameTimes) * barW)
	rect(r, left, y, plotW, plotH, colWell)
	for i := range ps.FrameTimes {
		frame := (ps.idx + i) % len(ps.FrameTimes)
		ms := ps.FrameTimes[frame]
		x := left + float32(i*barW)
		h := min(ms/(2*budget), 1) * plotH
		color := colOK
		if isLate(ms, budget) {
			color = colLate
		}
		rect(r, x, y+plotH-h, barW, h, color)
		if ps.gcFrames[frame] {
			rect(r, x, y, barW, plotH, colGC)
		}
	}
	for x := float32(0); x < plotW; x += 8 {
		rect(r, left+x, y+plotH/2-1, 4, 2, colText)
	}
	font.DrawRight(r, num(2*budget, 1, ""), right, y, textScale, colDim)
	font.DrawRight(r, num(budget, 1, ""), right, y+plotH/2-7, textScale, colText)
	font.DrawRight(r, "0", right, y+plotH-14, textScale, colDim)

	y += plotH + 12
	rect(r, left, y, barW, 14, colGC)
	font.Draw(r, "LAST GC PAUSE", left+12, y, textScale, colDim)
	value(num(stats.LastPauseMs, 2, " MS"), y)

	y += 26
	rect(r, left, y, right-left, 1, colBorder)

	// Heap in use, as a share of the memory limit when there is one
	y += 14
	hasLimit := stats.GOMemLimitMB < 1<<30
	heapMax := float32(MemLimitMax)
	label("HEAP", y)
	heap := num(stats.HeapAllocMB, 1, " MB")
	if hasLimit {
		heapMax = stats.GOMemLimitMB
		heap = num(stats.HeapAllocMB, 1, " / ")
		heap = strconv.AppendFloat(heap, float64(stats.GOMemLimitMB), 'f', 0, 32)
		heap = append(heap, " MB"...)
	}
	value(heap, y)
	rect(r, left, y+20, right-left, 8, colWell)
	rect(r, left, y+20, clamp01(stats.HeapAllocMB/heapMax)*(right-left), 8, colHeap)

	// Tuning sliders, with the keys that move them
	y += 46
	label("GOGC", y)
	if stats.GOGCPercent < 0 {
		value(append(scratch[:0], "OFF"...), y)
	} else {
		value(num(float32(stats.GOGCPercent), 0, "%"), y)
	}
	drawSlider(r, left, right, y+20, "F5 -", "F6 +", float32(stats.GOGCPercent-GOGCMin)/(GOGCMax-GOGCMin))

	y += 60
	label("GOMEMLIMIT", y)
	if hasLimit {
		value(num(stats.GOMemLimitMB, 0, " MB"), y)
	} else {
		value(append(scratch[:0], "NONE"...), y)
	}
	drawSlider(r, left, right, y+20, "F7 -", "F8 +", (stats.GOMemLimitMB-MemLimitMin)/(MemLimitMax-MemLimitMin))
}

func drawSlider(r OverlayRenderer, left, right, y float32, downKey, upKey string, val float32) {
	drawKey(r, left, y, downKey)
	drawKey(r, right-keyW, y, upKey)

	trackL, trackR := left+keyW+14, right-keyW-14
	x := trackL + clamp01(val)*(trackR-trackL)
	rect(r, trackL, y+keyH/2-2, trackR-trackL, 4, colWell)
	rect(r, trackL, y+keyH/2-2, x-trackL, 4, colDim)
	rect(r, x-4, y+2, 8, keyH-4, colText)
}

func drawKey(r OverlayRenderer, x, y float32, key string) {
	rect(r, x, y, keyW, keyH, colBorder)
	rect(r, x+1, y+1, keyW-2, keyH-4, colWell)
	font.Draw(r, key, x+(keyW-font.TextWidth(len(key), textScale))/2, y+4, textScale, colText)
}

// isLate allows for timer jitter, so a steady frame rate does not flicker between colors.
func isLate(ms, budget float32) bool {
	return ms > budget*1.1
}

func clamp01(v float32) float32 {
	return min(max(v, 0), 1)
}

func rect(r OverlayRenderer, x, y, w, h float32, color loommath.Color) {
	r.Rect(loommath.Vec2{X: x, Y: y}, loommath.Vec2{X: w, Y: h}, color)
}
