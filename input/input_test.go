package input

import "testing"

func TestKeyStatesAcrossFrames(t *testing.T) {
	const press, release = true, false
	tests := []struct {
		name   string
		frames [][]bool // events polled in each frame
		want   []KeyState
	}{
		{"hold", [][]bool{{press}, {}, {release}, {}}, []KeyState{StatePressed, StateDown, StateReleased, StateNone}},
		{"tap within one poll", [][]bool{{press, release}, {}, {}}, []KeyState{StatePressed, StateReleased, StateNone}},
		{"double tap within one poll", [][]bool{{press, release, press, release}, {}, {}}, []KeyState{StatePressed, StateReleased, StateNone}},
		{"tap then hold", [][]bool{{press, release, press}, {}, {release}}, []KeyState{StatePressed, StateDown, StateReleased}},
		{"tap in consecutive polls", [][]bool{{press, release}, {press, release}, {}}, []KeyState{StatePressed, StatePressed, StateReleased}},
		{"let go and press again", [][]bool{{press}, {release, press}, {}}, []KeyState{StatePressed, StatePressed, StateDown}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := NewInputSystem()
			is.BindAction("jump", KeySpace)
			for i, events := range tt.frames {
				for _, down := range events {
					is.SetKey(KeySpace, down)
					is.SetMouseButton(MouseButtonLeft, down)
				}
				is.UpdateActions()
				snap := is.Snapshot()
				if snap.keys[KeySpace] != tt.want[i] || snap.mouseButtons[0] != tt.want[i] || snap.actionStates["jump"] != tt.want[i] {
					t.Errorf("frame %d: key %d, button %d, action %d, want %d", i,
						snap.keys[KeySpace], snap.mouseButtons[0], snap.actionStates["jump"], tt.want[i])
				}
				is.PostUpdate()
			}
		})
	}
}

func TestSnapshotsDoNotAllocate(t *testing.T) {
	is := NewInputSystem()
	is.BindAction("jump", KeySpace)
	is.UpdateActions()
	is.Snapshot()
	is.Snapshot()
	if n := testing.AllocsPerRun(100, func() { is.Snapshot() }); n != 0 {
		t.Errorf("a snapshot allocates %v times", n)
	}
}

func TestLastSnapshotSurvivesTheNext(t *testing.T) {
	is := NewInputSystem()
	is.SetKey(KeySpace, true)
	last := is.Snapshot()
	is.PostUpdate()
	is.SetKey(KeySpace, false)
	if now := is.Snapshot(); !last.KeyPressed(KeySpace) || !now.KeyReleased(KeySpace) {
		t.Error("a new snapshot changed the one before it")
	}
}
