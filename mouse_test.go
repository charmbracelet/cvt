package cvt

import "testing"

func TestSendMouseSgrPixel(t *testing.T) {
	click := func(x, y int) Mouse { return MouseClick{X: x, Y: y, Button: MouseLeft} }
	tests := []struct {
		name  string
		modes string
		cell  [2]int // set if non-zero
		mouse Mouse
		want  string
	}{
		{"press", "\x1b[?1000h\x1b[?1016h", [2]int{}, click(4, 2), "\x1b[<0;41;41M"},
		{"release", "\x1b[?1000h\x1b[?1016h", [2]int{}, MouseRelease{X: 4, Y: 2, Button: MouseLeft}, "\x1b[<0;41;41m"},
		{"motion", "\x1b[?1003h\x1b[?1016h", [2]int{}, MouseMotion{X: 4, Y: 2, Button: MouseLeft}, "\x1b[<32;41;41M"},
		{"wheel", "\x1b[?1000h\x1b[?1016h", [2]int{}, MouseWheel{X: 4, Y: 2, Button: MouseWheelUp}, "\x1b[<64;41;41M"},
		{"origin", "\x1b[?1000h\x1b[?1016h", [2]int{}, click(0, 0), "\x1b[<0;1;1M"},
		{"far cell", "\x1b[?1000h\x1b[?1016h", [2]int{}, click(300, 100), "\x1b[<0;3001;2001M"},
		{"custom cell press", "\x1b[?1000h\x1b[?1016h", [2]int{7, 15}, click(4, 2), "\x1b[<0;29;31M"},
		{"custom cell release", "\x1b[?1000h\x1b[?1016h", [2]int{7, 15}, MouseRelease{X: 4, Y: 2, Button: MouseLeft}, "\x1b[<0;29;31m"},
		{"custom cell motion", "\x1b[?1003h\x1b[?1016h", [2]int{7, 15}, MouseMotion{X: 4, Y: 2, Button: MouseLeft}, "\x1b[<32;29;31M"},
		{"custom cell wheel", "\x1b[?1000h\x1b[?1016h", [2]int{7, 15}, MouseWheel{X: 4, Y: 2, Button: MouseWheelDown}, "\x1b[<65;29;31M"},
		{"custom cell origin", "\x1b[?1000h\x1b[?1016h", [2]int{7, 15}, click(0, 0), "\x1b[<0;1;1M"},
		{"custom far cell", "\x1b[?1000h\x1b[?1016h", [2]int{7, 15}, click(300, 100), "\x1b[<0;2101;1501M"},
		{"sgr uses cells", "\x1b[?1000h\x1b[?1006h", [2]int{7, 15}, click(4, 2), "\x1b[<0;5;3M"},
		{"sgr then pixel", "\x1b[?1000h\x1b[?1006h\x1b[?1016h", [2]int{}, click(4, 2), "\x1b[<0;41;41M"},
		{"pixel then sgr", "\x1b[?1000h\x1b[?1016h\x1b[?1006h", [2]int{}, click(4, 2), "\x1b[<0;5;3M"},
		{"reset sgr keeps pixel", "\x1b[?1000h\x1b[?1016h\x1b[?1006l", [2]int{}, click(4, 2), "\x1b[<0;41;41M"},
		{"reset pixel keeps sgr", "\x1b[?1000h\x1b[?1006h\x1b[?1016l", [2]int{}, click(4, 2), "\x1b[<0;5;3M"},
		{"reset pixel", "\x1b[?1000h\x1b[?1016h\x1b[?1016l", [2]int{}, click(4, 2), "\x1b[M %#"},
		{"reset sgr after pixel then sgr", "\x1b[?1000h\x1b[?1016h\x1b[?1006h\x1b[?1016l", [2]int{}, click(4, 2), "\x1b[<0;5;3M"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestTerminal(t, 80, 24)
			if tt.cell != [2]int{} {
				e.SetCellSize(tt.cell[0], tt.cell[1])
			}
			if _, err := e.WriteString(tt.modes); err != nil {
				t.Fatal(err)
			}
			go e.SendMouse(tt.mouse)
			if got := readInputs(t, e, len(tt.want)); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequestModeSgrPixel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"default", "\x1b[?1016$p", "\x1b[?1016;2$y"},
		{"set", "\x1b[?1016h\x1b[?1016$p", "\x1b[?1016;1$y"},
		{"reset", "\x1b[?1016h\x1b[?1016l\x1b[?1016$p", "\x1b[?1016;2$y"},
		{"sgr set after pixel", "\x1b[?1016h\x1b[?1006h\x1b[?1016$p", "\x1b[?1016;2$y"},
		{"pixel set after sgr", "\x1b[?1006h\x1b[?1016h\x1b[?1006$p", "\x1b[?1006;2$y"},
		{"sgr reset keeps pixel", "\x1b[?1016h\x1b[?1006l\x1b[?1016$p", "\x1b[?1016;1$y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestTerminal(t, 80, 24)
			writeAsync(t, e, tt.input)
			if got := readInputs(t, e, len(tt.want)); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
