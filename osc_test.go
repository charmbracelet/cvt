package cvt

import (
	"image/color"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// OSC 8 wire format per https://gist.github.com/egmontkov/eb6100b9 is
// ESC ] 8 ; <params> ; <uri> ST. handleHyperlink must store the
// <params> segment in Link.Params and the <uri> segment in Link.URL.
// Prior to the fix in this commit the two were swapped: Link.URL
// received parts[1] (params) and Link.Params received parts[2] (uri),
// which produced visible-but-unclickable links once Buffer.Render()
// emitted them back out via ansi.SetHyperlink(URL, Params).
func TestHandleHyperlink_StoresURLAndParamsInCorrectFields(t *testing.T) {
	t.Parallel()

	t.Run("empty params, populated uri (common case)", func(t *testing.T) {
		t.Parallel()
		term := newTestTerminal(t, 80, 24)
		// Feed an OSC 8 open + a single character + OSC 8 close so the
		// open's Link metadata sticks on the cell.
		_, _ = term.Write([]byte("\x1b]8;;https://example.com/\x1b\\X\x1b]8;;\x1b\\"))
		cell := term.CellAt(0, 0)
		if cell == nil {
			t.Fatal("cell at (0,0) is nil")
		}
		if got, want := cell.Link.URL, "https://example.com/"; got != want {
			t.Errorf("Link.URL = %q, want %q", got, want)
		}
		if got, want := cell.Link.Params, ""; got != want {
			t.Errorf("Link.Params = %q, want %q", got, want)
		}
	})

	t.Run("populated params and uri", func(t *testing.T) {
		t.Parallel()
		term := newTestTerminal(t, 80, 24)
		_, _ = term.Write([]byte("\x1b]8;id=42:tag=demo;https://example.com/path?x=1\x1b\\X\x1b]8;;\x1b\\"))
		cell := term.CellAt(0, 0)
		if cell == nil {
			t.Fatal("cell at (0,0) is nil")
		}
		if got, want := cell.Link.URL, "https://example.com/path?x=1"; got != want {
			t.Errorf("Link.URL = %q, want %q", got, want)
		}
		if got, want := cell.Link.Params, "id=42:tag=demo"; got != want {
			t.Errorf("Link.Params = %q, want %q", got, want)
		}
	})
}

func TestOscPalette(t *testing.T) {
	t.Parallel()

	red := color.RGBA{R: 0xff, A: 0xff}
	green := color.RGBA{G: 0xff, A: 0xff}
	blue := color.RGBA{B: 0xff, A: 0xff}

	tests := []struct {
		name  string
		input string
		reply string
		want  map[int]color.Color
	}{
		{"set one", "\x1b]4;1;rgb:ff/00/00\x07", "", map[int]color.Color{1: red}},
		{"set hex", "\x1b]4;1;#ff0000\x1b\\", "", map[int]color.Color{1: red}},
		{"set several", "\x1b]4;1;#ff0000;2;#00ff00;255;#0000ff\x07", "", map[int]color.Color{1: red, 2: green, 255: blue}},
		{"query default", "\x1b]4;1;?\x07", "\x1b]4;1;rgb:8080/0000/0000\x07", map[int]color.Color{1: ansi.IndexedColor(1)}},
		{"query set entry", "\x1b]4;1;#ff0000\x07\x1b]4;1;?\x07", "\x1b]4;1;rgb:ffff/0000/0000\x07", map[int]color.Color{1: red}},
		{
			"query several",
			"\x1b]4;1;#ff0000\x07\x1b]4;1;?;2;?\x07",
			"\x1b]4;1;rgb:ffff/0000/0000\x07\x1b]4;2;rgb:0000/8080/0000\x07",
			map[int]color.Color{1: red},
		},
		{
			"set and query",
			"\x1b]4;1;#ff0000;2;?;3;#0000ff;1;?\x07",
			"\x1b]4;2;rgb:0000/8080/0000\x07\x1b]4;1;rgb:ffff/0000/0000\x07",
			map[int]color.Color{1: red, 3: blue},
		},
		{
			"stop at a bad spec",
			"\x1b]4;1;#ff0000;2;bogus;3;#0000ff\x07",
			"",
			map[int]color.Color{1: red, 2: ansi.IndexedColor(2), 3: ansi.IndexedColor(3)},
		},
		{
			"stop at a bad index",
			"\x1b]4;1;#ff0000;256;#00ff00;2;#00ff00\x07\x1b]4;-1;#0000ff;3;#0000ff\x07\x1b]4;x;#0000ff;4;#0000ff\x07",
			"",
			map[int]color.Color{1: red, 2: ansi.IndexedColor(2), 3: ansi.IndexedColor(3), 4: ansi.IndexedColor(4)},
		},
		{
			"stop at a bad query index",
			"\x1b]4;1;?;256;?;2;?\x07",
			"\x1b]4;1;rgb:8080/0000/0000\x07",
			nil,
		},
		{"index without spec", "\x1b]4;1;#ff0000;2\x07", "", map[int]color.Color{1: red, 2: ansi.IndexedColor(2)}},
		{"reset one", "\x1b]4;1;#ff0000;2;#00ff00\x07\x1b]104;1\x07", "", map[int]color.Color{1: ansi.IndexedColor(1), 2: green}},
		{
			"reset several",
			"\x1b]4;1;#ff0000;2;#00ff00;3;#0000ff\x07\x1b]104;1;999;3;x;2\x07",
			"",
			map[int]color.Color{1: ansi.IndexedColor(1), 2: green, 3: ansi.IndexedColor(3)},
		},
		{
			"reset all",
			"\x1b]4;1;#ff0000;2;#00ff00;255;#0000ff\x07\x1b]104\x07",
			"",
			map[int]color.Color{1: ansi.IndexedColor(1), 2: ansi.IndexedColor(2), 255: ansi.IndexedColor(255)},
		},
		{"reset all with separator", "\x1b]4;1;#ff0000\x07\x1b]104;\x07", "", map[int]color.Color{1: ansi.IndexedColor(1)}},
	}

	// A final query ends every case so that a stray reply shows up before its
	// reply instead of blocking the write.
	const end, endReply = "\x1b]4;0;?\x07", "\x1b]4;0;rgb:0000/0000/0000\x07"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newTestTerminal(t, 10, 2)
			done := make(chan struct{})
			go func() {
				defer close(done)
				e.WriteString(tt.input + end)
			}()
			want := tt.reply + endReply
			if got := readInputs(t, e, len(want)); got != want {
				t.Fatalf("reply = %q, want %q", got, want)
			}
			<-done
			for i, want := range tt.want {
				if got := e.IndexedColor(i); !sameColor(got, want) {
					t.Errorf("IndexedColor(%d) = %v, want %v", i, got, want)
				}
			}
		})
	}
}

// TestOscPaletteHostColors verifies that the colors programs set win over the
// ones the host set, and that resetting them brings back the host's.
func TestOscPaletteHostColors(t *testing.T) {
	t.Parallel()

	red := color.RGBA{R: 0xff, A: 0xff}
	host := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	for _, reset := range []string{"\x1b]104;1\x07", "\x1b]104\x07", "\x1bc"} {
		e := newTestTerminal(t, 10, 2)
		e.SetIndexedColor(1, color.White)
		e.WriteString("\x1b]4;1;#ff0000\x07")
		e.SetIndexedColor(1, host)
		if got := e.IndexedColor(1); !sameColor(got, red) {
			t.Errorf("%q: IndexedColor(1) before the reset = %v, want %v", reset, got, red)
		}
		e.WriteString(reset)
		if got := e.IndexedColor(1); !sameColor(got, host) {
			t.Errorf("%q: IndexedColor(1) after the reset = %v, want %v", reset, got, host)
		}
	}
}

func sameColor(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
