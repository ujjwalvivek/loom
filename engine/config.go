package engine

import "image"

type Config struct {
	Width     int // size of the screen in units, which are pixels in a window
	Height    int
	Title     string
	TargetFPS int
	Columns   int // terminal only: width in characters, 120 if not set
	GC        GCConfig
	Icon      []image.Image // window only
}

type GCConfig struct {
	GOGC             int   // Go GC percent target
	GoMemLimit       int64 // Hard cap on Go runtime heap in MB
	PauseAnnotations bool  // window only: start with the F3 panel open
}
