package audio

import (
	"encoding/binary"
	"io"
	"log"
	"math"
	"sync/atomic"

	loommath "github.com/ujjwalvivek/loom/math"
)

type AudioCommandType byte

const (
	AudioPlaySound      AudioCommandType = 0
	AudioPlaySoundAt    AudioCommandType = 1
	AudioStopSound      AudioCommandType = 2
	AudioSetVolume      AudioCommandType = 3
	AudioSequencerStart AudioCommandType = 4
	AudioSequencerStop  AudioCommandType = 5
	AudioSequencerPlay  AudioCommandType = 6
	AudioSequencerEdit  AudioCommandType = 7
	AudioSetListener    AudioCommandType = 8
)

type AudioCommand struct {
	Type        AudioCommandType
	Patch       SynthPatch
	Sound       SoundID
	VolumeGroup string // "master", "sfx", "music"
	VolumeLevel float32
	Spatial     bool
	Position    loommath.Vec2
	RefDistance float32
	MaxDistance float32
	BPM         float32
	Pattern     []StepEvent
	Steps       int
	Edit        func(*Sequencer)
}

const sampleRate = 44100

// SoundID names one played sound, so it can be stopped again.
type SoundID uint32

// AudioSystem is the game's side of the synth. Its methods only queue commands, and
// the audio thread carries them out, so they are safe to call from any goroutine.
type AudioSystem struct {
	commands  chan AudioCommand
	lastSound atomic.Uint32
	device    io.Closer     // kept so the open device is not collected
	ready     chan struct{} // closed once the device plays, or failed to open

	// Owned by the audio thread from here on
	voicePool    *VoicePool
	sequencer    *Sequencer
	masterVolume float32
	sfxVolume    float32
	musicVolume  float32
	listenerPos  loommath.Vec2
}

// NewAudioSystem opens the default sound device. Without one the game still runs,
// and every method keeps working in silence.
func NewAudioSystem() *AudioSystem {
	as := newSynth()

	// The device can take a while to open, so don't hold up the main thread
	go func() {
		defer close(as.ready)
		device, err := openDevice(&SynthStream{sys: as})
		if err != nil {
			log.Println("Playing without sound:", err)
			return
		}
		as.device = device
	}()

	return as
}

// Ready is closed once the sound device plays, or turned out not to be there.
func (as *AudioSystem) Ready() <-chan struct{} {
	return as.ready
}

// newSynth builds the synth without opening an audio device.
func newSynth() *AudioSystem {
	return &AudioSystem{
		commands:     make(chan AudioCommand, 256),
		ready:        make(chan struct{}),
		voicePool:    NewVoicePool(),
		sequencer:    NewSequencer(),
		masterVolume: 1.0,
		sfxVolume:    1.0,
		musicVolume:  0.8,
	}
}

// send queues a command. It drops it if the buffer is full, to prevent freezing.
func (as *AudioSystem) send(cmd AudioCommand) {
	select {
	case as.commands <- cmd:
	default:
	}
}

// PlaySound starts a sound. Pass the returned ID to StopSound to end it early.
func (as *AudioSystem) PlaySound(patch SynthPatch) SoundID {
	id := SoundID(as.lastSound.Add(1))
	as.send(AudioCommand{Type: AudioPlaySound, Sound: id, Patch: patch})
	return id
}

// PlaySoundAt starts a sound at a place in the world. It is panned and gets quieter
// with distance from the listener.
func (as *AudioSystem) PlaySoundAt(patch SynthPatch, pos loommath.Vec2, refDist, maxDist float32) SoundID {
	id := SoundID(as.lastSound.Add(1))
	as.send(AudioCommand{
		Type:        AudioPlaySoundAt,
		Sound:       id,
		Patch:       patch,
		Position:    pos,
		RefDistance: refDist,
		MaxDistance: maxDist,
	})
	return id
}

// StopSound lets a sound go into its release phase. A sound that already ended is ignored.
func (as *AudioSystem) StopSound(id SoundID) {
	as.send(AudioCommand{Type: AudioStopSound, Sound: id})
}

func (as *AudioSystem) StartMusic(bpm float32) {
	as.send(AudioCommand{Type: AudioSequencerStart, BPM: bpm})
}

// PlayMusic replaces the sequencer pattern and starts it from the first step.
// It is queued like every other audio command, so it takes effect after any
// StopMusic sent before it.
func (as *AudioSystem) PlayMusic(pattern []StepEvent, steps int, bpm float32) {
	as.send(AudioCommand{
		Type:    AudioSequencerPlay,
		Pattern: append([]StepEvent(nil), pattern...),
		Steps:   steps,
		BPM:     bpm,
	})
}

func (as *AudioSystem) StopMusic() {
	as.send(AudioCommand{Type: AudioSequencerStop})
}

// EditSequencer runs edit on the audio thread, for changes PlayMusic does not cover
// such as generated melodies. Keep it short, and don't touch game state in it.
func (as *AudioSystem) EditSequencer(edit func(*Sequencer)) {
	as.send(AudioCommand{Type: AudioSequencerEdit, Edit: edit})
}

func (as *AudioSystem) SetVolume(group string, volume float32) {
	as.send(AudioCommand{Type: AudioSetVolume, VolumeGroup: group, VolumeLevel: volume})
}

func (as *AudioSystem) SetListenerPos(pos loommath.Vec2) {
	as.send(AudioCommand{Type: AudioSetListener, Position: pos})
}

func (as *AudioSystem) processCommands() {
	for {
		select {
		case cmd := <-as.commands:
			switch cmd.Type {
			case AudioPlaySound:
				voice := as.voicePool.Trigger(cmd.Patch, false, loommath.Vec2{}, 0, 0)
				as.voicePool.Voices[voice].Sound = cmd.Sound
			case AudioPlaySoundAt:
				voice := as.voicePool.Trigger(cmd.Patch, true, cmd.Position, cmd.RefDistance, cmd.MaxDistance)
				as.voicePool.Voices[voice].Sound = cmd.Sound
			case AudioStopSound:
				as.voicePool.StopSound(cmd.Sound)
			case AudioSetVolume:
				switch cmd.VolumeGroup {
				case "master":
					as.masterVolume = cmd.VolumeLevel
				case "sfx":
					as.sfxVolume = cmd.VolumeLevel
				case "music":
					as.musicVolume = cmd.VolumeLevel
				}
			case AudioSequencerStart:
				as.sequencer.Start(cmd.BPM)
			case AudioSequencerStop:
				as.sequencer.Stop()
			case AudioSequencerPlay:
				as.sequencer.Pattern = cmd.Pattern
				as.sequencer.Steps = cmd.Steps
				as.sequencer.EuclideanOn = false
				as.sequencer.MarkovOn = false
				as.sequencer.Start(cmd.BPM)
			case AudioSequencerEdit:
				cmd.Edit(as.sequencer)
			case AudioSetListener:
				as.listenerPos = cmd.Position
			}
		default:
			return
		}
	}
}

// SynthStream pulls audio frames from the VoicePool synthesis engine.
type SynthStream struct {
	sys *AudioSystem
}

func (s *SynthStream) Read(buf []byte) (int, error) {
	s.sys.processCommands()

	const dtPerSample = 1.0 / float32(sampleRate)

	// Stereo Float32LE = 8 bytes per frame (4 bytes left, 4 bytes right)
	count := len(buf) / 8

	var maxVal float32
	for i := 0; i < count; i++ {
		// Advance sequencer by single sample time interval
		s.sys.sequencer.Update(dtPerSample, s.sys.voicePool)

		left, right := s.sys.voicePool.GenerateSample(
			sampleRate,
			s.sys.listenerPos,
			s.sys.masterVolume,
			s.sys.sfxVolume,
			s.sys.musicVolume,
		)

		// Hard clamp output to avoid clipping stutters
		if left < -1.0 {
			left = -1.0
		} else if left > 1.0 {
			left = 1.0
		}
		if right < -1.0 {
			right = -1.0
		} else if right > 1.0 {
			right = 1.0
		}

		absLeft := left
		if absLeft < 0 {
			absLeft = -absLeft
		}
		if absLeft > maxVal {
			maxVal = absLeft
		}
		absRight := right
		if absRight < 0 {
			absRight = -absRight
		}
		if absRight > maxVal {
			maxVal = absRight
		}

		// Convert float values to IEEE-754 bytes directly
		binary.LittleEndian.PutUint32(buf[i*8:i*8+4], math.Float32bits(left))
		binary.LittleEndian.PutUint32(buf[i*8+4:i*8+8], math.Float32bits(right))
	}

	return count * 8, nil
}
