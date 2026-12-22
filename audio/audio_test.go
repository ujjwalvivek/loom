package audio

import (
	"math"
	"sync"
	"testing"

	loommath "github.com/ujjwalvivek/loom/math"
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
	if !as.sequencer.Playing {
		t.Error("Expected the music to play after a stop and restart")
	}
	if as.sequencer.Pattern[0].Step != 0 {
		t.Error("Expected the sequencer to keep its own copy of the pattern")
	}
}

// The game thread calls everything while the audio thread streams. Run with -race.
func TestCommandsWhileStreaming(t *testing.T) {
	as := newSynth()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		stream := &SynthStream{sys: as}
		buf := make([]byte, 512)
		for i := 0; i < 300; i++ {
			stream.Read(buf)
		}
	}()

	patch := SynthPatch{Wave: WaveSquare, Freq: 440, Volume: 0.2, Env: ADSR{Sustain: 1}}
	for i := 0; i < 1000; i++ {
		pos := loommath.Vec2{X: float32(i)}
		as.SetListenerPos(pos)
		as.SetVolume("sfx", 0.5)
		id := as.PlaySoundAt(patch, pos, 10, 100)
		as.PlaySound(patch)
		as.PlayMusic([]StepEvent{{Patch: patch}}, 4, 150)
		as.EditSequencer(func(s *Sequencer) {
			s.SetupEuclideanMelody(3, 8, patch)
			s.MarkovOn = true
		})
		as.StopSound(id)
		as.StopMusic()
	}
	wg.Wait()
}

func TestStopSoundEndsOnlyThatSound(t *testing.T) {
	as := newSynth()
	held := SynthPatch{Wave: WaveSquare, Freq: 440, Volume: 0.5, Env: ADSR{Sustain: 1, Release: 0.01}}
	first, second := as.PlaySound(held), as.PlaySound(held)
	playing := func() map[SoundID]bool {
		stream := &SynthStream{sys: as}
		stream.Read(make([]byte, 8*sampleRate/20)) // 50 ms
		active := map[SoundID]bool{}
		for _, v := range as.voicePool.Voices {
			if v.Active {
				active[v.Sound] = true
			}
		}
		return active
	}

	if got := playing(); !got[first] || !got[second] {
		t.Fatalf("playing %v, want both sounds", got)
	}
	as.StopSound(first)
	if got := playing(); got[first] || !got[second] {
		t.Errorf("playing %v after stopping sound %d", got, first)
	}
	third := as.PlaySound(held) // takes over the free voice
	as.StopSound(first)
	if got := playing(); !got[third] {
		t.Error("stopping an old sound cut off the one that reused its voice")
	}
}

func TestReleaseStartsFromCurrentLevel(t *testing.T) {
	vp := NewVoicePool()
	i := vp.Trigger(SynthPatch{Env: ADSR{Attack: 1, Sustain: 0.5, Release: 1}}, false, loommath.Vec2{}, 0, 0)
	v := &vp.Voices[i]
	v.Time = 0.25 // a quarter of the way up
	vp.Stop(i)
	if got := calculateADSR(v); got != 0.25 {
		t.Errorf("level jumped to %v on release, want 0.25", got)
	}
	v.Time = 0.75
	if got := calculateADSR(v); got != 0.125 {
		t.Errorf("level %v halfway through the release, want 0.125", got)
	}
}

func TestPanKeepsPower(t *testing.T) {
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-6 }
	for _, pan := range []float32{-3, -1, -0.5, 0, 0.3, 1, 3} {
		if l, r := panGains(pan); !near(l*l+r*r, 1) {
			t.Errorf("pan %v: power %v, want 1", pan, l*l+r*r)
		}
	}
	if l, r := panGains(-1); !near(l, 1) || !near(r, 0) {
		t.Errorf("full left is %v, %v", l, r)
	}
	if l, r := panGains(0); !near(l, r) {
		t.Errorf("center is %v, %v", l, r)
	}
}

func TestSequencerWithoutSteps(t *testing.T) {
	as := newSynth()
	as.PlayMusic(nil, 0, 150)
	as.processCommands()
	stream := &SynthStream{sys: as}
	stream.Read(make([]byte, 8*sampleRate/5)) // must not divide by zero steps
	if as.sequencer.Playing {
		t.Error("playing a pattern with no steps")
	}
}
