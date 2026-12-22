//go:build !cgo && !windows && !darwin && !js

package audio

import (
	"errors"
	"io"
)

// openDevice has nothing to open: sound on Linux goes through ALSA, a C library.
func openDevice(io.Reader) (io.Closer, error) {
	return nil, errors.New("this binary was built without cgo, which sound needs here")
}
