package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/examples/mario/game"
	"github.com/ujjwalvivek/loom/window"
)

func main() {
	window.Run(game.New(game.Detailed), engine.Config{
		Width:     1280,
		Height:    720,
		Title:     "loom Mario",
		TargetFPS: 60, // 60 FPS standard retro pacing
		GC: engine.GCConfig{
			GOGC:             100,
			GoMemLimit:       256,
			PauseAnnotations: false,
		},
		Icon: loadIcon(),
	})
}

//go:embed icon.png
var iconBytes []byte

// iconBase64 is a fallback for embedding an icon as base64 text.
// To use it: drop a base64-encoded image file as "icon.txt" in this directory
// and uncomment the line below:
// //go:embed icon.txt
var iconBase64 string

func loadIcon() []image.Image {
	// Prefer a direct binary PNG, smaller and faster to decode.
	if len(iconBytes) > 0 {
		img, _, err := image.Decode(bytes.NewReader(iconBytes))
		if err == nil {
			return []image.Image{img}
		}
		fmt.Println("Warning: Failed to decode embedded icon.png, trying base64 fallback:", err)
	}

	// Fallback: base64-encoded image from icon.txt (useful for formats that
	// don't survive binary embedding, or for quick asset swapping without re-encoding).
	data := strings.Join(strings.Fields(iconBase64), "")
	if data == "" {
		fmt.Println("Warning: No window icon set (icon.png missing or corrupt, icon.txt empty)")
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		fmt.Println("Warning: Failed to decode embedded icon.txt (invalid base64):", err)
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(decoded))
	if err != nil {
		fmt.Println("Warning: Failed to decode image from icon.txt:", err)
		return nil
	}
	return []image.Image{img}
}
