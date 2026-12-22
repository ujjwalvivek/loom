package audio

import (
	"testing"
)

func TestAudioSystemSampleGeneration(t *testing.T) {
	as := newSynth()

	// Define a test patch
	testPatch := SynthPatch{
		Wave:   WaveTriangle,
		Freq:   440.0,
		Volume: 0.5,
		Env: ADSR{
			Attack:  0.01,
			Decay:   0.02,
			Sustain: 0.5,
			Release: 0.05,
		},
	}

	// Trigger the test sound
	as.PlaySound(testPatch)

	// Manually process commands
	as.processCommands()

	// Verify a voice is active
	activeVoices := 0
	for _, v := range as.voicePool.Voices {
		if v.Active {
			activeVoices++
		}
	}
	if activeVoices == 0 {
		t.Fatal("Expected at least one active voice after triggering PlaySound")
	}

	// Read samples
	buf := make([]byte, 800)
	stream := &SynthStream{sys: as}
	n, err := stream.Read(buf)
	if err != nil {
		t.Fatalf("Stream Read failed: %v", err)
	}
	if n != 800 {
		t.Fatalf("Expected to read 800 bytes, got %d", n)
	}

	// Verify samples are non-zero
	hasNonZero := false
	for i := 0; i < len(buf); i++ {
		if buf[i] != 0 {
			hasNonZero = true
			break
		}
	}
	if !hasNonZero {
		t.Error("Generated audio buffer is completely silent (all zeros)")
	} else {
		t.Log("Audio generation test passed: buffer contains sound data")
	}
}

func TestPlayMusicAfterStop(t *testing.T) {
	as := newSynth()
	pattern := []StepEvent{{Step: 0, Patch: SynthPatch{Wave: WaveSquare, Freq: 440.0, Volume: 0.5}}}
	as.PlayMusic(pattern, 16, 150.0)

	// A restart stops the old music and starts it again before the audio thread runs
	as.StopMusic()
	as.PlayMusic(pattern, 16, 150.0)
	pattern[0].Step = 5 // the caller's slice is its own again

	as.processCommands()
	if !as.Sequencer.Playing {
		t.Error("Expected the music to play after a stop and restart")
	}
	if as.Sequencer.Pattern[0].Step != 0 {
		t.Error("Expected the sequencer to keep its own copy of the pattern")
	}
}
