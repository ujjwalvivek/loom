package main

import (
	"github.com/ujjwalvivek/loom/engine"
	"github.com/ujjwalvivek/loom/examples/mario/game"
	"github.com/ujjwalvivek/loom/term"
)

func main() {
	// One unit is one pixel, two to a character: 120 columns by 36 rows
	term.Run(game.New(game.Blocky), engine.Config{
		Width:     120,
		Height:    72,
		Title:     "Loom Mario Terminal",
		TargetFPS: 60,
	})
}
