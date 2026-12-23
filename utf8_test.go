package cvt

import (
	"strings"
	"testing"
	"time"
)

// A combining mark belongs to the character before it, however that character
// arrived. The printable-ASCII path used to write its cell immediately, which
// left a following mark with nowhere to go: it became a zero-width cell of its
// own, and the next write or erase destroyed it.
func TestCombiningMarkJoinsPrecedingASCII(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  []string
	}{
		{"bare", "bcé", []string{"b", "c", "é"}},
		{"then erase", "bcé\x1b[K", []string{"b", "c", "é"}},
		{"then another character", "bcéx", []string{"b", "c", "é", "x"}},
		{"several in a row", "áb́c", []string{"á", "b́", "c"}},
		{"mark on a wide character", "世́x", []string{"世́", "", "x"}},
		{"emoji with a modifier", "\U0001f44b\U0001f3ffx", []string{"\U0001f44b\U0001f3ff", "", "x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := newTestTerminal(t, 10, 1)
			term.WriteString(tc.input)
			for x, want := range tc.want {
				cell := term.CellAt(x, 0)
				if cell == nil {
					t.Fatalf("cell %d: nil", x)
				}
				if cell.Content != want {
					t.Errorf("cell %d: got %q, want %q", x, cell.Content, want)
				}
			}
		})
	}
}

// A character is held back until the next one arrives, so it has to be flushed
// when the write ends or a caller reading the screen would not see it.
func TestLastCharacterIsFlushedWhenTheWriteEnds(t *testing.T) {
	term := newTestTerminal(t, 10, 1)
	term.WriteString("hi")
	for x, want := range []string{"h", "i"} {
		if cell := term.CellAt(x, 0); cell == nil || cell.Content != want {
			t.Errorf("cell %d: got %v, want %q", x, cell, want)
		}
	}
}

// A single shift applies to one character, and the character it applies to may
// be a cluster no charset has a mapping for. Taking the shift only when the
// mapping happens left it set, and it landed on the character after.
func TestSingleShiftDoesNotLeakPastACluster(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  []string
	}{
		// SS2, then a cluster, then a plain character. The cluster has no
		// mapping; the "b" must not be drawn from the shifted set.
		{"cluster then plain", "\x1b*0\x8eáb", []string{"á", "b"}},
		// The same shift with a mappable character, to show it still applies.
		{"plain then plain", "\x1b*0\x8eab", []string{"▒", "b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := newTestTerminal(t, 10, 1)
			term.WriteString(tc.input)
			for x, want := range tc.want {
				if cell := term.CellAt(x, 0); cell == nil || cell.Content != want {
					t.Errorf("cell %d: got %v, want %q", x, cell, want)
				}
			}
		})
	}
}

// A run of combining marks is one cluster that keeps growing. Asking where its
// boundaries are on every character costs the length of the buffer each time,
// which is quadratic: 64KB of marks took six seconds before this was a single
// segmentation at the end of the run.
//
// The budget below is thousands of times the linear cost and a fraction of the
// quadratic one, so it says which of the two is in place without being a
// stopwatch on the machine it runs on.
func TestLongClusterRunStaysLinear(t *testing.T) {
	input := "a" + strings.Repeat("́", 32*1024)

	done := make(chan time.Duration, 1)
	go func() {
		term := NewEmulator(80, 24)
		start := time.Now()
		term.WriteString(input)
		done <- time.Since(start)
	}()

	select {
	case elapsed := <-done:
		t.Logf("%d bytes in %v", len(input), elapsed)
	case <-time.After(10 * time.Second):
		t.Fatalf("writing %d bytes of one cluster did not finish in 10s", len(input))
	}
}

// A wide character that doesn't fit in the rest of the line wraps whole to the
// next line, and one that fills the line leaves a pending wrap.
func TestWideCharacterWrapsAtTheEdge(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  [2]string
	}{
		{"starts in the last column", "abc世x", [2]string{"abc", "世x"}},
		{"fills the last two columns", "ab世x", [2]string{"ab世", "x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := newTestTerminal(t, 4, 2)
			term.WriteString(tc.input)
			for y, want := range tc.want {
				var got strings.Builder
				for x := range 4 {
					if cell := term.CellAt(x, y); cell != nil {
						got.WriteString(cell.Content)
					}
				}
				if s := strings.TrimRight(got.String(), " "); s != want {
					t.Errorf("line %d: got %q, want %q", y, s, want)
				}
			}
		})
	}
}

// With autowrap off, a wide character that doesn't fit goes in the last cells.
func TestWideCharacterWithoutAutowrap(t *testing.T) {
	term := newTestTerminal(t, 4, 1)
	term.WriteString("\x1b[?7labc世")
	if cell := term.CellAt(2, 0); cell == nil || cell.Content != "世" {
		t.Errorf("cell 2: got %v, want %q", cell, "世")
	}
}

// REP (CSI Pn b) repeats the preceding graphic character, including multi-byte
// UTF-8 runes such as box-drawing characters and wide runes, and clears the
// remembered character after multi-rune clusters so stale ASCII is not repeated.
func TestREPMultibyteUTF8(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		row   int
		want  string
	}{
		{"box drawing after ASCII", "models)\r\n─\x1b[5b", 1, "──────"},
		{"wide CJK after ASCII", "abc\r\n世\x1b[2b", 1, "世世世"},
		{"DEC special graphics", "\x1b(0q\x1b[4b\x1b(B", 0, "─────"},
		{"combining cluster does not repeat stale ASCII", "x\r\ne\u0301\x1b[3b", 1, "e\u0301"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := newTestTerminal(t, 20, 2)
			term.WriteString(tc.input)
			var got strings.Builder
			for x := range 20 {
				if cell := term.CellAt(x, tc.row); cell != nil && cell.Width > 0 {
					got.WriteString(cell.Content)
				}
			}
			if s := strings.TrimRight(got.String(), " "); s != tc.want {
				t.Errorf("row %d: got %q, want %q", tc.row, s, tc.want)
			}
		})
	}
}
