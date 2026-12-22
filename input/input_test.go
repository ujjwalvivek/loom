package input

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
)

func TestKeyStatesAcrossFrames(t *testing.T) {
	const press, release = glfw.Press, glfw.Release
	tests := []struct {
		name   string
		frames [][]glfw.Action // events polled in each frame
		want   []KeyState
	}{
		{"hold", [][]glfw.Action{{press}, {}, {release}, {}}, []KeyState{KeyPressed, KeyDown, KeyReleased, KeyNone}},
		{"tap within one poll", [][]glfw.Action{{press, release}, {}, {}}, []KeyState{KeyPressed, KeyReleased, KeyNone}},
		{"double tap within one poll", [][]glfw.Action{{press, release, press, release}, {}, {}}, []KeyState{KeyPressed, KeyReleased, KeyNone}},
		{"tap then hold", [][]glfw.Action{{press, release, press}, {}, {release}}, []KeyState{KeyPressed, KeyDown, KeyReleased}},
		{"tap in consecutive polls", [][]glfw.Action{{press, release}, {press, release}, {}}, []KeyState{KeyPressed, KeyPressed, KeyReleased}},
		{"let go and press again", [][]glfw.Action{{press}, {release, press}, {}}, []KeyState{KeyPressed, KeyPressed, KeyDown}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := NewInputSystem()
			is.BindAction("jump", glfw.KeySpace)
			for i, events := range tt.frames {
				for _, action := range events {
					applyAction(&is.keys[glfw.KeySpace], &is.keyTapped[glfw.KeySpace], action)
					applyAction(&is.mouseButtons[0], &is.buttonTapped[0], action)
				}
				is.UpdateActions()
				snap := is.Snapshot()
				if snap.keys[glfw.KeySpace] != tt.want[i] || snap.mouseButtons[0] != tt.want[i] || snap.actionStates["jump"] != tt.want[i] {
					t.Errorf("frame %d: key %d, button %d, action %d, want %d", i,
						snap.keys[glfw.KeySpace], snap.mouseButtons[0], snap.actionStates["jump"], tt.want[i])
				}
				is.PostUpdate()
			}
		})
	}
}
