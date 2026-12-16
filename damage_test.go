package cvt

import "testing"

// TestDamage checks that every cell a write changes is touched, on both the
// fast emulator and the reference one.
func TestDamage(t *testing.T) {
	tests := []struct {
		name  string
		setup string
		input string
	}{
		{
			name:  "full reset",
			setup: "abc\r\ndef",
			input: "\x1bc",
		},
		{
			name:  "alternate screen entered again",
			setup: "\x1b[?1049habc",
			input: "\x1b[?1049l\x1b[?1049h",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, e := range []*Emulator{newTestTerminal(t, 6, 3), newReferenceEmulator(6, 3)} {
				_, _ = e.WriteString(tt.setup)
				before := snapshotScreen(e)
				e.scr.ClearTouched()
				_, _ = e.WriteString(tt.input)
				if missed := untouchedChanges(e, before); len(missed) > 0 {
					t.Errorf("reference %v: cells %v changed but were not touched", e.scr.reference, missed)
				}
			}
		})
	}
}
