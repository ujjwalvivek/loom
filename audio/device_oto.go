//go:build cgo || windows || darwin || js

package audio

import (
	"io"
	"time"

	"github.com/ebitengine/oto/v3"
)

// openDevice plays the stream on the default sound device.
func openDevice(stream io.Reader) (io.Closer, error) {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: 2,
		Format:       oto.FormatFloat32LE,
		BufferSize:   time.Millisecond * 20, // Less makes PipeWire run the sound card in tiny, fragile cycles
	})
	if err != nil {
		return nil, err
	}
	<-ready
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	player := ctx.NewPlayer(stream)
	// Constrain internal buffer capacity to 4096 bytes (~11ms at 44.1kHz)
	// to enforce low-latency execution of the SynthStream.
	player.SetBufferSize(4096)
	player.Play()
	return player, nil
}
