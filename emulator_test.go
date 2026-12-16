package cvt

import (
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// testLogger wraps a testing.TB to implement the Logger interface.
type testLogger struct {
	t testing.TB
}

// Printf implements the Logger interface.
func (l *testLogger) Printf(format string, v ...any) {
	l.t.Logf(format, v...)
}

// newTestTerminal creates a new test terminal.
func newTestTerminal(t testing.TB, width, height int) *Emulator {
	term := NewEmulator(width, height)
	term.SetLogger(&testLogger{t})
	return term
}

var cases = []struct {
	name  string
	w, h  int
	input []string
	want  []string
	pos   uv.Position
}{
	// Cursor Backward Tabulation [ansi.CBT]
	{
		name: "CBT Left Beyond First Column",
		w:    10, h: 1,
		input: []string{
			"\x1b[?W", // reset tab stops
			"\x1b[10Z",
			"A",
		},
		want: []string{"A         "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "CBT Left Starting After Tab Stop",
		w:    11, h: 1,
		input: []string{
			"\x1b[?W", // reset tab stops
			"\x1b[1;10H",
			"X",
			"\x1b[Z",
			"A",
		},
		want: []string{"        AX "},
		pos:  uv.Pos(9, 0),
	},
	{
		name: "CBT Left Starting on Tabstop",
		w:    10, h: 1,
		input: []string{
			"\x1b[?W", // reset tab stops
			"\x1b[1;9H",
			"X",
			"\x1b[1;9H",
			"\x1b[Z",
			"A",
		},
		want: []string{"A       X "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "CBT Left Margin with Origin Mode",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top left
			"\x1b[2J",   // clear screen
			"\x1b[?W",   // reset tab stops
			"\x1b[?6h",  // origin mode
			"\x1b[?69h", // left margin mode
			"\x1b[3;6s", // scroll region left/right
			"\x1b[1;2H",
			"X",
			"\x1b[Z",
			"A",
		},
		want: []string{"  AX      "},
		pos:  uv.Pos(3, 0),
	},

	// Cursor Horizontal Tabulation [ansi.CHT]
	{
		name: "CHT Right Beyond Last Column",
		w:    10, h: 1,
		input: []string{
			"\x1b[?W",   // reset tab stops
			"\x1b[100I", // move right 100 tab stops
			"A",
		},
		want: []string{"         A"},
		pos:  uv.Pos(9, 0),
	},
	{
		name: "CHT Right From Before Tabstop",
		w:    10, h: 1,
		input: []string{
			"\x1b[?W",   // reset tab stops
			"\x1b[1;2H", // move to column 2
			"A",
			"\x1b[I", // move right one tab stop
			"X",
		},
		want: []string{" A      X "},
		pos:  uv.Pos(9, 0),
	},
	{
		name: "CHT Right Margin",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?W",   // reset tab stops
			"\x1b[?69h", // enable left/right margins
			"\x1b[3;6s", // scroll region left/right
			"\x1b[1;1H", // move cursor in region
			"X",
			"\x1b[I", // move right one tab stop
			"A",
		},
		want: []string{"X    A    "},
		pos:  uv.Pos(6, 0),
	},

	// Carriage Return [ansi.CR]
	{
		name: "CR Pending Wrap is Unset",
		w:    10, h: 2,
		input: []string{
			"\x1b[10G", // move to last column
			"A",        // set pending wrap state
			"\r",       // carriage return
			"X",
		},
		want: []string{
			"X        A",
			"          ",
		},
		pos: uv.Pos(1, 0),
	},
	{
		name: "CR Left Margin",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margin mode
			"\x1b[2;5s", // set left/right margin
			"\x1b[4G",   // move to column 4
			"A",
			"\r",
			"X",
		},
		want: []string{" X A      "},
		pos:  uv.Pos(2, 0),
	},
	{
		name: "CR Left of Left Margin",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margin mode
			"\x1b[2;5s", // set left/right margin
			"\x1b[4G",   // move to column 4
			"A",
			"\x1b[1G",
			"\r",
			"X",
		},
		want: []string{"X  A      "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "CR Left Margin with Origin Mode",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?6h",  // enable origin mode
			"\x1b[?69h", // enable left/right margin mode
			"\x1b[2;5s", // set left/right margin
			"\x1b[4G",   // move to column 4
			"A",
			"\x1b[1G",
			"\r",
			"X",
		},
		want: []string{" X A      "},
		pos:  uv.Pos(2, 0),
	},

	// Cursor Backward [ansi.CUB]
	{
		name: "CUB Pending Wrap is Unset",
		w:    10, h: 2,
		input: []string{
			"\x1b[10G", // move to last column
			"A",        // set pending wrap state
			"\x1b[D",   // move back one
			"XYZ",
		},
		want: []string{
			"        XY",
			"Z         ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "CUB Leftmost Boundary with Reverse Wrap Disabled",
		w:    10, h: 2,
		input: []string{
			"\x1b[?45l", // disable reverse wrap
			"A\n",
			"\x1b[10D", // back
			"B",
		},
		want: []string{
			"A         ",
			"B         ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "CUB Reverse Wrap",
		w:    10, h: 2,
		input: []string{
			"\x1b[?7h",  // enable wraparound
			"\x1b[?45h", // enable reverse wrap
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[10G",  // move to end of line
			"AB",        // write and wrap
			"\x1b[D",    // move back one
			"X",
		},
		want: []string{
			"         A",
			"X         ",
		},
		pos: uv.Pos(1, 1),
	},
	// XXX: Support Reverse Wrap (XTREVWRAP) and Extended Reverse Wrap (XTREVWRAP2)
	// {
	// 	name: "CUB Extended Reverse Wrap Single Line",
	// 	w:    10, h: 2,
	// 	input: []string{
	// 		"\x1b[?7h",    // enable wraparound
	// 		"\x1b[?1045h", // enable extended reverse wrap
	// 		"\x1b[1;1H",   // move to top-left
	// 		"\x1b[2J",     // clear screen
	// 		"A\nB",
	// 		"\x1b[2D", // move back two
	// 		"X",
	// 	},
	// 	want: []string{
	// 		"A        X",
	// 		"B         ",
	// 	},
	// 	pos: uv.Pos(9, 0),
	// },
	// {
	// 	name: "CUB Extended Reverse Wrap Wraps to Bottom",
	// 	w:    10, h: 3,
	// 	input: []string{
	// 		"\x1b[?7h",    // enable wraparound
	// 		"\x1b[?1045h", // enable extended reverse wrap
	// 		"\x1b[1;1H",   // move to top-left
	// 		"\x1b[2J",     // clear screen
	// 		"\x1b[1;3r",   // set scrolling region
	// 		"A\nB",
	// 		"\x1b[D",   // move back one
	// 		"\x1b[10D", // move back entire width
	// 		"\x1b[D",   // move back one
	// 		"X",
	// 	},
	// 	want: []string{
	// 		"A         ",
	// 		"B         ",
	// 		"         X",
	// 	},
	// 	pos: uv.Pos(9, 2),
	// },
	// {
	// 	name: "CUB Reverse Wrap Outside of Margins",
	// 	w:    10, h: 3,
	// 	input: []string{
	// 		"\x1b[1;1H", // move to top-left
	// 		"\x1b[2J",   // clear screen
	// 		"\x1b[?45h", // enable reverse wrap
	// 		"\x1b[3r",   // set scroll region
	// 		"\b",        // backspace
	// 		"X",
	// 	},
	// 	want: []string{
	// 		"          ",
	// 		"          ",
	// 		"X         ",
	// 	},
	// 	pos: uv.Pos(1, 2),
	// },
	// {
	// 	name: "CUB Reverse Wrap with Pending Wrap State",
	// 	w:    10, h: 1,
	// 	input: []string{
	// 		"\x1b[?45h", // enable reverse wrap
	// 		"\x1b[10G",  // move to end
	// 		"\x1b[4D",   // back 4
	// 		"ABCDE",
	// 		"\x1b[D", // back 1
	// 		"X",
	// 	},
	// 	want: []string{
	// 		"     ABCDX",
	// 	},
	// 	pos: uv.Pos(9, 0),
	// },

	// Cursor Down [ansi.CUD]
	{
		name: "CUD Cursor Down",
		w:    10, h: 3,
		input: []string{
			"A",
			"\x1b[2B", // cursor down 2 lines
			"X",
		},
		want: []string{
			"A         ",
			"          ",
			" X        ",
		},
		pos: uv.Pos(2, 2),
	},
	{
		name: "CUD Cursor Down Above Bottom Margin",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\n\n\n\n",  // move down 4 lines
			"\x1b[1;3r", // set scrolling region
			"A",
			"\x1b[5B", // cursor down 5 lines
			"X",
		},
		want: []string{
			"A         ",
			"          ",
			" X        ",
			"          ",
		},
		pos: uv.Pos(2, 2),
	},
	{
		name: "CUD Cursor Down Below Bottom Margin",
		w:    10, h: 5,
		input: []string{
			"\x1b[1;1H",  // move to top-left
			"\x1b[2J",    // clear screen
			"\n\n\n\n\n", // move down 5 lines
			"\x1b[1;3r",  // set scrolling region
			"A",
			"\x1b[4;1H", // move below region
			"\x1b[5B",   // cursor down 5 lines
			"X",
		},
		want: []string{
			"A         ",
			"          ",
			"          ",
			"          ",
			"X         ",
		},
		pos: uv.Pos(1, 4),
	},

	// Cursor Position [ansi.CUP]
	{
		name: "CUP Normal Usage",
		w:    10, h: 2,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[2;3H", // move to row 2, col 3
			"A",
		},
		want: []string{
			"          ",
			"  A       ",
		},
		pos: uv.Pos(3, 1),
	},
	{
		name: "CUP Off the Screen",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H",     // move to top-left
			"\x1b[2J",       // clear screen
			"\x1b[500;500H", // move way off screen
			"A",
		},
		want: []string{
			"          ",
			"          ",
			"         A",
		},
		pos: uv.Pos(9, 2),
	},
	{
		name: "CUP Relative to Origin",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[2;3r", // scroll region top/bottom
			"\x1b[?6h",  // origin mode
			"\x1b[1;1H", // move to top-left
			"X",
		},
		want: []string{
			"          ",
			"X         ",
			"          ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "CUP Relative to Origin with Margins",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margins
			"\x1b[3;5s", // scroll region left/right
			"\x1b[2;3r", // scroll region top/bottom
			"\x1b[?6h",  // origin mode
			"\x1b[1;1H", // move to top-left
			"X",
		},
		want: []string{
			"          ",
			"  X       ",
			"          ",
		},
		pos: uv.Pos(3, 1),
	},
	{
		name: "CUP Limits with Scroll Region and Origin Mode",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H",     // move to top-left
			"\x1b[2J",       // clear screen
			"\x1b[?69h",     // enable left/right margins
			"\x1b[3;5s",     // scroll region left/right
			"\x1b[2;3r",     // scroll region top/bottom
			"\x1b[?6h",      // origin mode
			"\x1b[500;500H", // move way off screen
			"X",
		},
		want: []string{
			"          ",
			"          ",
			"    X     ",
		},
		pos: uv.Pos(5, 2),
	},
	{
		name: "CUP Pending Wrap is Unset",
		w:    10, h: 1,
		input: []string{
			"\x1b[10G", // move to last column
			"A",        // set pending wrap state
			"\x1b[1;1H",
			"X",
		},
		want: []string{
			"X        A",
		},
		pos: uv.Pos(1, 0),
	},

	// Cursor Forward [ansi.CUF]
	{
		name: "CUF Pending Wrap is Unset",
		w:    10, h: 2,
		input: []string{
			"\x1b[10G", // move to last column
			"A",        // set pending wrap state
			"\x1b[C",   // move forward one
			"XYZ",
		},
		want: []string{
			"         X",
			"YZ        ",
		},
		pos: uv.Pos(2, 1),
	},
	{
		name: "CUF Rightmost Boundary",
		w:    10, h: 1,
		input: []string{
			"A",
			"\x1b[500C", // forward larger than screen width
			"B",
		},
		want: []string{
			"A        B",
		},
		pos: uv.Pos(9, 0),
	},
	{
		name: "CUF Left of Right Margin",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margins
			"\x1b[3;5s", // scroll region left/right
			"\x1b[1G",   // move to left
			"\x1b[500C", // forward larger than screen width
			"X",
		},
		want: []string{
			"    X     ",
		},
		pos: uv.Pos(5, 0),
	},
	{
		name: "CUF Right of Right Margin",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margins
			"\x1b[3;5s", // scroll region left/right
			"\x1b[6G",   // move to right of margin
			"\x1b[500C", // forward larger than screen width
			"X",
		},
		want: []string{
			"         X",
		},
		pos: uv.Pos(9, 0),
	},

	// Cursor Up [ansi.CUU]
	{
		name: "CUU Normal Usage",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[3;1H", // move to row 3
			"A",
			"\x1b[2A", // cursor up 2
			"X",
		},
		want: []string{
			" X        ",
			"          ",
			"A         ",
		},
		pos: uv.Pos(2, 0),
	},
	{
		name: "CUU Below Top Margin",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[2;4r", // set scrolling region
			"\x1b[3;1H", // move to row 3
			"A",
			"\x1b[5A", // cursor up 5
			"X",
		},
		want: []string{
			"          ",
			" X        ",
			"A         ",
			"          ",
		},
		pos: uv.Pos(2, 1),
	},
	{
		name: "CUU Above Top Margin",
		w:    10, h: 5,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[3;5r", // set scrolling region
			"\x1b[3;1H", // move to row 3
			"A",
			"\x1b[2;1H", // move above region
			"\x1b[5A",   // cursor up 5
			"X",
		},
		want: []string{
			"X         ",
			"          ",
			"A         ",
			"          ",
			"          ",
		},
		pos: uv.Pos(1, 0),
	},

	// Delete Line [ansi.DL]
	{
		name: "DL Simple Delete Line",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[M",
		},
		want: []string{
			"ABC     ",
			"GHI     ",
			"        ",
		},
		pos: uv.Pos(0, 1),
	},
	{
		name: "DL Cursor Outside Scroll Region",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[3;4r", // scroll region top/bottom
			"\x1b[2;2H",
			"\x1b[M",
		},
		want: []string{
			"ABC     ",
			"DEF     ",
			"GHI     ",
			"        ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "DL With Top/Bottom Scroll Regions",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI\r\n",
			"123",
			"\x1b[1;3r", // scroll region top/bottom
			"\x1b[2;2H",
			"\x1b[M",
		},
		want: []string{
			"ABC     ",
			"GHI     ",
			"        ",
			"123     ",
		},
		pos: uv.Pos(0, 1),
	},
	{
		name: "DL With Left/Right Scroll Regions",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC123\r\n",
			"DEF456\r\n",
			"GHI789",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2;4s", // scroll region left/right
			"\x1b[2;2H",
			"\x1b[M",
		},
		want: []string{
			"ABC123  ",
			"DHI756  ",
			"G   89  ",
		},
		pos: uv.Pos(1, 1),
	},

	// Insert Line [ansi.IL]
	{
		name: "IL Simple Insert Line",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[L",
		},
		want: []string{
			"ABC     ",
			"        ",
			"DEF     ",
			"GHI     ",
		},
		pos: uv.Pos(0, 1),
	},
	{
		name: "IL Cursor Outside Scroll Region",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[3;4r", // scroll region top/bottom
			"\x1b[2;2H",
			"\x1b[L",
		},
		want: []string{
			"ABC     ",
			"DEF     ",
			"GHI     ",
			"        ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "IL With Top/Bottom Scroll Regions",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI\r\n",
			"123",
			"\x1b[1;3r", // scroll region top/bottom
			"\x1b[2;2H",
			"\x1b[L",
		},
		want: []string{
			"ABC     ",
			"        ",
			"DEF     ",
			"123     ",
		},
		pos: uv.Pos(0, 1),
	},
	{
		name: "IL With Left/Right Scroll Regions",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC123\r\n",
			"DEF456\r\n",
			"GHI789",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2;4s", // scroll region left/right
			"\x1b[2;2H",
			"\x1b[L",
		},
		want: []string{
			"ABC123  ",
			"D   56  ",
			"GEF489  ",
			" HI7    ",
		},
		pos: uv.Pos(1, 1),
	},

	// Delete Character [ansi.DCH]
	{
		name: "DCH Simple Delete Character",
		w:    8, h: 1,
		input: []string{
			"ABC123",
			"\x1b[3G",
			"\x1b[2P",
		},
		want: []string{"AB23    "},
		pos:  uv.Pos(2, 0),
	},
	{
		name: "DCH with SGR State",
		w:    8, h: 1,
		input: []string{
			"ABC123",
			"\x1b[3G",
			"\x1b[41m",
			"\x1b[2P",
		},
		want: []string{"AB23    "},
		pos:  uv.Pos(2, 0),
	},
	{
		name: "DCH Outside Left/Right Scroll Region",
		w:    8, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC123",
			"\x1b[?69h", // enable left/right margins
			"\x1b[3;5s", // scroll region left/right
			"\x1b[2G",
			"\x1b[P",
		},
		want: []string{"ABC123  "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DCH Inside Left/Right Scroll Region",
		w:    8, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC123",
			"\x1b[?69h", // enable left/right margins
			"\x1b[3;5s", // scroll region left/right
			"\x1b[4G",
			"\x1b[P",
		},
		want: []string{"ABC2 3  "},
		pos:  uv.Pos(3, 0),
	},
	{
		name: "DCH Split Wide Character",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"A橋123",
			"\x1b[3G",
			"\x1b[P",
		},
		want: []string{"A 123     "},
		pos:  uv.Pos(2, 0),
	},

	// Set Top and Bottom Margins [ansi.DECSTBM]
	{
		name: "DECSTBM Full Screen Scroll Up",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[r", // set full screen scroll region
			"\x1b[T", // scroll up
		},
		want: []string{
			"        ",
			"ABC     ",
			"DEF     ",
			"GHI     ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "DECSTBM Top Only Scroll Up",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2r", // set scroll region from line 2
			"\x1b[T",  // scroll up
		},
		want: []string{
			"ABC     ",
			"        ",
			"DEF     ",
			"GHI     ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "DECSTBM Top and Bottom Scroll Up",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[1;2r", // set scroll region from line 1 to 2
			"\x1b[T",    // scroll up
		},
		want: []string{
			"        ",
			"ABC     ",
			"GHI     ",
			"        ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "DECSTBM Top Equal Bottom Scroll Up",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2r", // set scroll region at line 2 only
			"\x1b[T",    // scroll up
		},
		want: []string{
			"        ",
			"ABC     ",
			"DEF     ",
			"GHI     ",
		},
		pos: uv.Pos(3, 2),
	},

	// Set Left/Right Margins [ansi.DECSLRM]
	{
		name: "DECSLRM Full Screen",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[?69h", // enable left/right margins
			"\x1b[s",    // scroll region left/right
			"\x1b[X",
		},
		want: []string{
			" BC     ",
			"DEF     ",
			"GHI     ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "DECSLRM Left Only",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2s",   // scroll region left/right
			"\x1b[2G",   // move cursor to column 2
			"\x1b[L",
		},
		want: []string{
			"A       ",
			"DBC     ",
			"GEF     ",
			" HI     ",
		},
		pos: uv.Pos(1, 0),
	},
	{
		name: "DECSLRM Left And Right",
		w:    8, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[?69h", // enable left/right margins
			"\x1b[1;2s", // scroll region left/right
			"\x1b[2G",   // move cursor to column 2
			"\x1b[L",
		},
		want: []string{
			"  C     ",
			"ABF     ",
			"DEI     ",
			"GH      ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "DECSLRM Left Equal to Right",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2;2s", // scroll region left/right
			"\x1b[X",
		},
		want: []string{
			"ABC     ",
			"DEF     ",
			"GHI     ",
		},
		pos: uv.Pos(3, 2),
	},

	// Erase Character [ansi.ECH]
	{
		name: "ECH Simple Operation",
		w:    8, h: 1,
		input: []string{
			"ABC",
			"\x1b[1G",
			"\x1b[2X",
		},
		want: []string{"  C     "},
		pos:  uv.Pos(0, 0),
	},
	{
		name: "ECH Erasing Beyond Edge of Screen",
		w:    8, h: 1,
		input: []string{
			"\x1b[8G",
			"\x1b[2D",
			"ABC",
			"\x1b[D",
			"\x1b[10X",
		},
		want: []string{"     A  "},
		pos:  uv.Pos(6, 0),
	},
	{
		name: "ECH Reset Pending Wrap State",
		w:    8, h: 1,
		input: []string{
			"\x1b[8G", // move to last column
			"A",       // set pending wrap state
			"\x1b[X",  // erase one char
			"X",       // write X
		},
		want: []string{"       X"},
		pos:  uv.Pos(7, 0),
	},
	{
		name: "ECH with SGR State",
		w:    8, h: 1,
		input: []string{
			"ABC",
			"\x1b[1G",
			"\x1b[41m", // set red background
			"\x1b[2X",
		},
		want: []string{"  C     "},
		pos:  uv.Pos(0, 0),
	},
	{
		name: "ECH Multi-cell Character",
		w:    8, h: 1,
		input: []string{
			"橋BC",
			"\x1b[1G",
			"\x1b[X",
			"X",
		},
		want: []string{"X BC    "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "ECH Left/Right Scroll Region Ignored",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margins
			"\x1b[1;3s", // scroll region left/right
			"\x1b[4G",
			"ABC",
			"\x1b[1G",
			"\x1b[4X",
		},
		want: []string{"    BC    "},
		pos:  uv.Pos(0, 0),
	},
	// XXX: Support DECSCA
	// {
	// 	name: "ECH Protected Attributes Ignored with DECSCA",
	// 	w:    8, h: 1,
	// 	input: []string{
	// 		"\x1bV",
	// 		"ABC",
	// 		"\x1b[1\"q",
	// 		"\x1b[0\"q",
	// 		"\x1b[1G",
	// 		"\x1b[2X",
	// 	},
	// 	want: []string{"  C     "},
	// 	pos:  uv.Pos(0, 0),
	// },
	// {
	// 	name: "ECH Protected Attributes Respected without DECSCA",
	// 	w:    8, h: 1,
	// 	input: []string{
	// 		"\x1b[1\"q",
	// 		"ABC",
	// 		"\x1bV",
	// 		"\x1b[1G",
	// 		"\x1b[2X",
	// 	},
	// 	want: []string{"ABC     "},
	// 	pos:  uv.Pos(0, 0),
	// },

	// Erase Line [ansi.EL]
	{
		name: "EL Simple Erase Right",
		w:    8, h: 1,
		input: []string{
			"ABCDE",
			"\x1b[3G",
			"\x1b[0K",
		},
		want: []string{"AB      "},
		pos:  uv.Pos(2, 0),
	},
	{
		name: "EL Erase Right Resets Pending Wrap",
		w:    8, h: 1,
		input: []string{
			"\x1b[8G", // move to last column
			"A",       // set pending wrap state
			"\x1b[0K", // erase right
			"X",
		},
		want: []string{"       X"},
		pos:  uv.Pos(7, 0),
	},
	{
		name: "EL Erase Right with SGR State",
		w:    8, h: 1,
		input: []string{
			"ABC",
			"\x1b[2G",
			"\x1b[41m", // set red background
			"\x1b[0K",
		},
		want: []string{"A       "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "EL Erase Right Multi-cell Character",
		w:    8, h: 1,
		input: []string{
			"AB橋DE",
			"\x1b[4G",
			"\x1b[0K",
		},
		want: []string{"AB      "},
		pos:  uv.Pos(3, 0),
	},
	{
		name: "EL Erase Right with Left/Right Margins",
		w:    10, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABCDE",
			"\x1b[?69h", // enable left/right margins
			"\x1b[1;3s", // scroll region left/right
			"\x1b[2G",
			"\x1b[0K",
		},
		want: []string{"A         "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "EL Simple Erase Left",
		w:    8, h: 1,
		input: []string{
			"ABCDE",
			"\x1b[3G",
			"\x1b[1K",
		},
		want: []string{"   DE   "},
		pos:  uv.Pos(2, 0),
	},
	{
		name: "EL Erase Left with SGR State",
		w:    8, h: 1,
		input: []string{
			"ABC",
			"\x1b[2G",
			"\x1b[41m", // set red background
			"\x1b[1K",
		},
		want: []string{"  C     "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "EL Erase Left Multi-cell Character",
		w:    8, h: 1,
		input: []string{
			"AB橋DE",
			"\x1b[3G",
			"\x1b[1K",
		},
		want: []string{"    DE  "},
		pos:  uv.Pos(2, 0),
	},
	// XXX: Support DECSCA
	// {
	// 	name: "EL Erase Left Protected Attributes Ignored with DECSCA",
	// 	w:    8, h: 1,
	// 	input: []string{
	// 		"\x1bV",
	// 		"ABCDE",
	// 		"\x1b[1\"q",
	// 		"\x1b[0\"q",
	// 		"\x1b[2G",
	// 		"\x1b[1K",
	// 	},
	// 	want: []string{"  CDE   "},
	// 	pos:  uv.Pos(1, 0),
	// },
	{
		name: "EL Simple Erase Complete Line",
		w:    8, h: 1,
		input: []string{
			"ABCDE",
			"\x1b[3G",
			"\x1b[2K",
		},
		want: []string{"        "},
		pos:  uv.Pos(2, 0),
	},
	{
		name: "EL Erase Complete with SGR State",
		w:    8, h: 1,
		input: []string{
			"ABC",
			"\x1b[2G",
			"\x1b[41m", // set red background
			"\x1b[2K",
		},
		want: []string{"        "},
		pos:  uv.Pos(1, 0),
	},

	// Index [ansi.IND]
	{
		name: "IND No Scroll Region Top of Screen",
		w:    10, h: 2,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"A",
			"\x1bD", // index
			"X",
		},
		want: []string{
			"A         ",
			" X        ",
		},
		pos: uv.Pos(2, 1),
	},
	{
		name: "IND Bottom of Primary Screen",
		w:    10, h: 2,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[2;1H", // move to bottom-left
			"A",
			"\x1bD", // index
			"X",
		},
		want: []string{
			"A         ",
			" X        ",
		},
		pos: uv.Pos(2, 1),
	},
	{
		name: "IND Inside Scroll Region",
		w:    10, h: 2,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[1;3r", // scroll region
			"A",
			"\x1bD", // index
			"X",
		},
		want: []string{
			"A         ",
			" X        ",
		},
		pos: uv.Pos(2, 1),
	},
	{
		name: "IND Bottom of Scroll Region",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[1;3r", // scroll region
			"\x1b[4;1H", // below scroll region
			"B",
			"\x1b[3;1H", // move to last row of region
			"A",
			"\x1bD", // index
			"X",
		},
		want: []string{
			"          ",
			"A         ",
			" X        ",
			"B         ",
		},
		pos: uv.Pos(2, 2),
	},
	{
		name: "IND Bottom of Primary Screen with Scroll Region",
		w:    10, h: 5,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[1;3r", // scroll region
			"\x1b[3;1H", // move to last row of region
			"A",
			"\x1b[5;1H", // move to bottom-left
			"\x1bD",     // index
			"X",
		},
		want: []string{
			"          ",
			"          ",
			"A         ",
			"          ",
			"X         ",
		},
		pos: uv.Pos(1, 4),
	},
	{
		name: "IND Outside of Left/Right Scroll Region",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?69h", // enable left/right margins
			"\x1b[1;3r", // scroll region top/bottom
			"\x1b[3;5s", // scroll region left/right
			"\x1b[3;3H",
			"A",
			"\x1b[3;1H",
			"\x1bD", // index
			"X",
		},
		want: []string{
			"          ",
			"          ",
			"X A       ",
		},
		pos: uv.Pos(1, 2),
	},
	{
		name: "IND Inside of Left/Right Scroll Region",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"AAAAAA\r\n",
			"AAAAAA\r\n",
			"AAAAAA",
			"\x1b[?69h", // enable left/right margins
			"\x1b[1;3s", // set scroll region left/right
			"\x1b[1;3r", // set scroll region top/bottom
			"\x1b[3;1H", // Move to bottom left
			"\x1bD",     // index
		},
		want: []string{
			"AAAAAA    ",
			"AAAAAA    ",
			"   AAA    ",
		},
		pos: uv.Pos(0, 2),
	},

	// Erase Display [ansi.ED]
	{
		name: "ED Simple Erase Below",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[0J",
		},
		want: []string{
			"ABC     ",
			"D       ",
			"        ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "ED Erase Below with SGR State",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[0J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[41m", // set red background
			"\x1b[0J",
		},
		want: []string{
			"ABC     ",
			"D       ",
			"        ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "ED Erase Below with Multi-Cell Character",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"AB橋C\r\n",
			"DE橋F\r\n",
			"GH橋I",
			"\x1b[2;3H", // move to 2nd row 3rd column
			"\x1b[0J",
		},
		want: []string{
			"AB橋C   ",
			"DE      ",
			"        ",
		},
		pos: uv.Pos(2, 1),
	},
	{
		name: "ED Simple Erase Above",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[1J",
		},
		want: []string{
			"        ",
			"        ",
			"GHI     ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "ED Simple Erase Complete",
		w:    8, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[2J",
		},
		want: []string{
			"        ",
			"        ",
			"        ",
		},
		pos: uv.Pos(1, 1),
	},

	// Reverse Index [ansi.RI]
	{
		name: "RI No Scroll Region Top of Screen",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"A\r\n",
			"B\r\n",
			"C\r\n",
			"\x1b[1;1H", // move to top-left
			"\x1bM",     // reverse index
			"X",
		},
		want: []string{
			"X         ",
			"A         ",
			"B         ",
			"C         ",
		},
		pos: uv.Pos(1, 0),
	},
	{
		name: "RI No Scroll Region Not Top of Screen",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"A\r\n",
			"B\r\n",
			"C",
			"\x1b[2;1H",
			"\x1bM", // reverse index
			"X",
		},
		want: []string{
			"X         ",
			"B         ",
			"C         ",
		},
		pos: uv.Pos(1, 0),
	},
	{
		name: "RI Top/Bottom Scroll Region",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"A\r\n",
			"B\r\n",
			"C",
			"\x1b[2;3r", // scroll region
			"\x1b[2;1H",
			"\x1bM", // reverse index
			"X",
		},
		want: []string{
			"A         ",
			"X         ",
			"B         ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "RI Outside of Top/Bottom Scroll Region",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"A\r\n",
			"B\r\n",
			"C",
			"\x1b[2;3r", // scroll region
			"\x1b[1;1H",
			"\x1bM", // reverse index
		},
		want: []string{
			"A         ",
			"B         ",
			"C         ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "RI Left/Right Scroll Region",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2;3s", // scroll region left/right
			"\x1b[1;2H",
			"\x1bM",
		},
		want: []string{
			"A         ",
			"DBC       ",
			"GEF       ",
			" HI       ",
		},
		pos: uv.Pos(1, 0),
	},
	{
		name: "RI Outside Left/Right Scroll Region",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2;3s", // scroll region left/right
			"\x1b[2;1H",
			"\x1bM",
		},
		want: []string{
			"ABC       ",
			"DEF       ",
			"GHI       ",
		},
		pos: uv.Pos(0, 0),
	},

	// Scroll Down [ansi.SD]
	{
		name: "SD Outside of Top/Bottom Scroll Region",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[3;4r", // scroll region top/bottom
			"\x1b[2;2H", // move cursor outside region
			"\x1b[T",    // scroll down
		},
		want: []string{
			"ABC       ",
			"DEF       ",
			"          ",
			"GHI       ",
		},
		pos: uv.Pos(1, 1),
	},

	// Scroll Up [ansi.SU]
	{
		name: "SU Simple Usage",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;2H",
			"\x1b[S",
		},
		want: []string{
			"DEF       ",
			"GHI       ",
			"          ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "SU Top/Bottom Scroll Region",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC\r\n",
			"DEF\r\n",
			"GHI",
			"\x1b[2;3r", // scroll region top/bottom
			"\x1b[1;1H",
			"\x1b[S",
		},
		want: []string{
			"ABC       ",
			"GHI       ",
			"          ",
		},
		pos: uv.Pos(0, 0),
	},
	{
		name: "SU Left/Right Scroll Regions",
		w:    10, h: 3,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"ABC123\r\n",
			"DEF456\r\n",
			"GHI789",
			"\x1b[?69h", // enable left/right margins
			"\x1b[2;4s", // scroll region left/right
			"\x1b[2;2H",
			"\x1b[S",
		},
		want: []string{
			"AEF423    ",
			"DHI756    ",
			"G   89    ",
		},
		pos: uv.Pos(1, 1),
	},
	{
		name: "SU Preserves Pending Wrap",
		w:    10, h: 4,
		input: []string{
			"\x1b[1;10H", // move to top-right
			"\x1b[2J",    // clear screen
			"A",
			"\x1b[2;10H",
			"B",
			"\x1b[3;10H",
			"C",
			"\x1b[S",
			"X",
		},
		want: []string{
			"         B",
			"         C",
			"          ",
			"X         ",
		},
		pos: uv.Pos(1, 3),
	},
	{
		name: "SU Scroll Full Top/Bottom Scroll Region",
		w:    10, h: 5,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"top",
			"\x1b[5;1H",
			"ABCDEF",
			"\x1b[2;5r", // scroll region top/bottom
			"\x1b[4S",
		},
		want: []string{
			"top       ",
			"          ",
			"          ",
			"          ",
			"          ",
		},
		pos: uv.Pos(0, 0),
	},

	// Tab Clear [ansi.TBC]
	{
		name: "TBC Clear Single Tab Stop",
		w:    23, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?W",   // reset tabs
			"\t",        // tab to first stop
			"\x1b[g",    // clear current tab stop
			"\x1b[1G",   // move back to start
			"\t",        // tab again - should go to next stop
		},
		want: []string{"                       "},
		pos:  uv.Pos(16, 0),
	},
	{
		name: "TBC Clear All Tab Stops",
		w:    23, h: 1,
		input: []string{
			"\x1b[1;1H", // move to top-left
			"\x1b[2J",   // clear screen
			"\x1b[?W",   // reset tabs
			"\x1b[3g",   // clear all tab stops
			"\x1b[1G",   // move back to start
			"\t",        // tab - should go to end since no stops
		},
		want: []string{"                       "},
		pos:  uv.Pos(22, 0),
	},

	// Save and Restore Cursor [ansi.DECSC] [ansi.DECRC] [ansi.SCOSC]
	// [ansi.SCORC]
	{
		name: "DECRC Restores Position And G0 Designation",
		w:    10, h: 3,
		input: []string{
			"ab\x1b(0\x1b7", // save with G0 as special drawing
			"\x1b(B",        // G0 back to USASCII
			"\x1b[3;5H",
			"\x1b8",
			"q",
		},
		want: []string{"ab─       ", "          ", "          "},
		pos:  uv.Pos(3, 0),
	},
	{
		name: "DECRC Restores G2 And Locking Shift 2",
		w:    10, h: 2,
		input: []string{
			"\x1b*0\x1bn\x1b7", // G2 is special drawing and is in GL
			"\x1bo",            // GL is G3, which is USASCII
			"\x1b[2;1H",
			"\x1b8",
			"q",
		},
		want: []string{"─         ", "          "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECRC Restores GL",
		w:    10, h: 2,
		input: []string{
			"\x1b+0\x1bo\x1b7", // G3 is special drawing and is in GL
			"\x1bn",            // GL is G2, which is USASCII
			"\x1b[2;1H",
			"\x1b8",
			"q",
		},
		want: []string{"─         ", "          "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECRC Restores Origin Mode",
		w:    10, h: 5,
		input: []string{
			"\x1b[2;4r\x1b[?6h\x1b[2;3H\x1b7", // origin mode on, in the region
			"\x1b[?6l\x1b[1;1H",
			"\x1b8X",
			"\x1b[1;1HY", // relative to the region again
		},
		want: []string{"          ", "Y         ", "  X       ", "          ", "          "},
		pos:  uv.Pos(1, 1),
	},
	{
		name: "DECRC Restores Origin Mode Reset",
		w:    10, h: 5,
		input: []string{
			"\x1b7",
			"\x1b[2;4r\x1b[?6h",
			"\x1b8",
			"\x1b[1;1HX", // relative to the screen
		},
		want: []string{"X         ", "          ", "          ", "          ", "          "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECRC Restores Pending Wrap",
		w:    5, h: 2,
		input: []string{
			"abcde\x1b7",
			"\x1b[2;1H",
			"\x1b8",
			"f",
		},
		want: []string{"abcde", "f    "},
		pos:  uv.Pos(1, 1),
	},
	{
		name: "DECRC Restores No Pending Wrap",
		w:    5, h: 2,
		input: []string{
			"abcd\x1b7",
			"e",
			"\x1b8",
			"f",
		},
		want: []string{"abcdf", "     "},
		pos:  uv.Pos(4, 0),
	},
	{
		name: "DECRC Without Save Goes Home And Resets",
		w:    5, h: 3,
		input: []string{
			"abc\x1b(0\x1b[2;2H",
			"\x1b8",
			"q",
		},
		want: []string{"qbc  ", "     ", "     "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECRC Without Save Resets Origin Mode",
		w:    5, h: 3,
		input: []string{
			"\x1b[2;3r\x1b[?6h",
			"\x1b8",
			"\x1b[3;1HX", // relative to the screen
		},
		want: []string{"     ", "     ", "X    "},
		pos:  uv.Pos(1, 2),
	},
	{
		name: "SCORC Restores SCOSC",
		w:    10, h: 2,
		input: []string{
			"ab\x1b[s",
			"\x1b[2;4Hxy",
			"\x1b[uZ",
		},
		want: []string{"abZ       ", "   xy     "},
		pos:  uv.Pos(3, 0),
	},
	{
		name: "SCORC Restores DECSC",
		w:    10, h: 2,
		input: []string{
			"ab\x1b7",
			"\x1b[2;4H",
			"\x1b[uZ",
		},
		want: []string{"abZ       ", "          "},
		pos:  uv.Pos(3, 0),
	},
	{
		name: "SCOSC Is DECSLRM With Margins Enabled",
		w:    10, h: 2,
		input: []string{
			"ab\x1b[?69h\x1b[3;8s", // margins, not a save
			"\x1b[2;4H",
			"\x1b[uZ", // restores home: nothing was saved
		},
		want: []string{"Zb        ", "          "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "Mode 1048 Saves And Restores",
		w:    10, h: 2,
		input: []string{
			"ab\x1b[?1048h",
			"\x1b[2;1H",
			"\x1b[?1048lc",
		},
		want: []string{"abc       ", "          "},
		pos:  uv.Pos(3, 0),
	},
	{
		name: "Mode 1049 Restores G0 Designation On Return",
		w:    10, h: 1,
		input: []string{
			"\x1b[?1049h\x1b(0", // special drawing in the alternate screen
			"\x1b[?1049lq",
		},
		want: []string{"q         "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "Mode 1049 Restores Origin Mode On Return",
		w:    10, h: 3,
		input: []string{
			"\x1b[?1049h\x1b[2;3r\x1b[?6h",
			"\x1b[?1049l\x1b[3;1HX", // relative to the screen
		},
		want: []string{"          ", "          ", "X         "},
		pos:  uv.Pos(1, 2),
	},
	{
		name: "DECSC Slots Are Per Screen: Alternate Screen Starts Unsaved",
		w:    10, h: 3,
		input: []string{
			"\x1b[2;2H\x1b7",
			"\x1b[?1047h", // alternate screen, no save
			"\x1b[3;3H",
			"\x1b8Z",
		},
		want: []string{"Z         ", "          ", "          "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSC Slots Are Per Screen: Main Screen Keeps Its Slot",
		w:    10, h: 3,
		input: []string{
			"\x1b[2;2H\x1b7",
			"\x1b[?1047h\x1b[3;3H\x1b7", // alternate screen saves its own
			"\x1b[?1047l\x1b8Y",
		},
		want: []string{"          ", " Y        ", "          "},
		pos:  uv.Pos(2, 1),
	},
	{
		name: "DECSC Slots Are Per Screen: Alternate Screen Keeps Its Slot",
		w:    10, h: 3,
		input: []string{
			"\x1b[2;2H\x1b7",
			"\x1b[?1047h\x1b[3;3H\x1b7",
			"\x1b[?1047l\x1b[?1047h", // back to the alternate screen
			"\x1b8Z",
		},
		want: []string{"          ", "          ", "  Z       "},
		pos:  uv.Pos(3, 2),
	},

	// Soft Terminal Reset (DECSTR)
	{
		name: "DECSTR Keeps Screen And Cursor",
		w:    6, h: 3,
		input: []string{
			"abc\x1b[2;4Hdef",
			"\x1b[!p",
		},
		want: []string{"abc   ", "   def", "      "},
		pos:  uv.Pos(5, 1),
	},
	{
		name: "DECSTR Resets Origin Mode",
		w:    6, h: 4,
		input: []string{
			"\x1b[?6h",
			"\x1b[!p",
			"\x1b[3;4r", // would home the cursor to the third line if DECOM were set
			"\x1b[1;1HX",
		},
		want: []string{"X     ", "      ", "      ", "      "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSTR Sets Autowrap",
		w:    4, h: 2,
		input: []string{
			"\x1b[?7l",
			"\x1b[!p",
			"abcdef",
		},
		want: []string{"abcd", "ef  "},
		pos:  uv.Pos(2, 1),
	},
	{
		name: "DECSTR Resets Top And Bottom Margins",
		w:    3, h: 4,
		input: []string{
			"\x1b[1;2r",
			"\x1b[!p",
			"\x1b[4;1H",
			"a\r\nb",
		},
		want: []string{"   ", "   ", "a  ", "b  "},
		pos:  uv.Pos(1, 3),
	},
	{
		name: "DECSTR Resets Left And Right Margins",
		w:    8, h: 2,
		input: []string{
			"\x1b[?69h\x1b[3;6s",
			"\x1b[!p",
			"\x1b[1;5H\rX",
		},
		want: []string{"X       ", "        "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSTR Resets G0 And G1",
		w:    4, h: 1,
		input: []string{
			"\x1b(0\x1b)0\x0e",
			"\x1b[!p",
			"q",
		},
		want: []string{"q   "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSTR Resets G2 And GL",
		w:    4, h: 1,
		input: []string{
			"\x1b*0\x1bn",
			"\x1b[!p",
			"q",
		},
		want: []string{"q   "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSTR Clears Single Shift",
		w:    4, h: 1,
		input: []string{
			"\x1b*0\x8e",
			"\x1b[!p",
			"q",
		},
		want: []string{"q   "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSTR Resets Saved Cursor Position",
		w:    6, h: 3,
		input: []string{
			"\x1b[2;4H\x1b7",
			"\x1b[!p",
			"\x1b[3;6H\x1b8",
			"X",
		},
		want: []string{"X     ", "      ", "      "},
		pos:  uv.Pos(1, 0),
	},
	{
		name: "DECSTR Keeps Tab Stops",
		w:    16, h: 1,
		input: []string{
			"\x1b[3g\x1b[1;5H\x1bH",
			"\x1b[!p",
			"\x1b[1G\tX",
		},
		want: []string{"    X           "},
		pos:  uv.Pos(5, 0),
	},

	// Screen Alignment Display (DECALN)
	{
		name: "DECALN Fills Screen",
		w:    4, h: 2,
		input: []string{
			"ab\x1b[2;3H",
			"\x1b#8",
		},
		want: []string{"EEEE", "EEEE"},
		pos:  uv.Pos(0, 0),
	},
	{
		name: "DECALN Resets Top And Bottom Margins",
		w:    4, h: 3,
		input: []string{
			"\x1b[1;2r",
			"\x1b#8",
			"\x1b[3;1H\nz",
		},
		want: []string{"EEEE", "EEEE", "z   "},
		pos:  uv.Pos(1, 2),
	},
	{
		name: "DECALN Resets Left And Right Margins",
		w:    6, h: 2,
		input: []string{
			"\x1b[?69h\x1b[2;4s",
			"\x1b#8",
			"abcdef",
		},
		want: []string{"abcdef", "EEEEEE"},
		pos:  uv.Pos(5, 0),
	},
	{
		name: "DECALN Resets Pending Wrap",
		w:    3, h: 2,
		input: []string{
			"abc",
			"\x1b#8",
			"x",
		},
		want: []string{"xEE", "EEE"},
		pos:  uv.Pos(1, 0),
	},
}

// TestTerminal tests the terminal.
func TestTerminal(t *testing.T) {
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			term := newTestTerminal(t, tt.w, tt.h)
			for _, in := range tt.input {
				term.Write([]byte(in))
			}
			got := termText(term)
			if len(got) != len(tt.want) {
				t.Errorf("output length doesn't match: want %d, got %d", len(tt.want), len(got))
			}
			for i := 0; i < len(got) && i < len(tt.want); i++ {
				if got[i] != tt.want[i] {
					t.Errorf("line %d doesn't match:\nwant: %q\ngot:  %q", i+1, tt.want[i], got[i])
				}
			}
			pos := term.CursorPosition()
			if pos != tt.pos {
				t.Errorf("cursor position doesn't match: want %v, got %v", tt.pos, pos)
			}
		})
	}
}

func termText(term *Emulator) []string {
	var lines []string
	for y := range term.Height() {
		var line string
		for x := 0; x < term.Width(); x++ {
			cell := term.CellAt(x, y)
			if cell == nil {
				continue
			}
			line += cell.String()
			x += cell.Width - 1
		}
		lines = append(lines, line)
	}
	return lines
}

// Erasing the whole screen fills it with the current background color, like
// the other erase sequences do.
func TestEraseDisplayKeepsBackground(t *testing.T) {
	term := newTestTerminal(t, 4, 2)
	term.WriteString("ab\x1b[44m\x1b[2J\x1b[0m")
	for y := range 2 {
		for x := range 4 {
			cell := term.CellAt(x, y)
			if cell == nil || cell.Style.Bg == nil || cell.Content != " " {
				t.Fatalf("cell %d,%d: got %+v, want a blank with a background", x, y, cell)
			}
		}
	}
}

// SGR 21 is a double underline, as in ECMA-48 and xterm, wherever it appears
// in the sequence, while a color index 21 stays a color.
func TestSgr21DoubleUnderline(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  uv.UnderlineStyle
	}{
		{"\x1b[21mx", uv.UnderlineDouble},
		{"\x1b[1;21;3mx", uv.UnderlineDouble},
		{"\x1b[21;24mx", uv.UnderlineNone},
		{"\x1b[38;5;21mx", uv.UnderlineNone},
		{"\x1b[4;21mx", uv.UnderlineDouble},
	} {
		term := newTestTerminal(t, 4, 1)
		term.WriteString(tc.input)
		if got := term.CellAt(0, 0).Style.Underline; got != tc.want {
			t.Errorf("%q: got underline %v, want %v", tc.input, got, tc.want)
		}
	}
	term := newTestTerminal(t, 4, 1)
	term.WriteString("\x1b[1;21;3mx")
	if a := term.CellAt(0, 0).Style.Attrs; a&uv.AttrBold == 0 || a&uv.AttrItalic == 0 {
		t.Errorf("expected bold and italic around SGR 21, got attrs %b", a)
	}
}

// A huge CHT or CBT count stops once no tab stop is left to move to, where
// it used to loop through the whole count doing nothing. The count is the
// largest the parser accepts.
func TestTabHugeCount(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		pos   uv.Position
	}{
		{"CHT", strings.Repeat("\x1b[2147483646I", 100), uv.Pos(9, 0)},
		{"CBT", "\x1b[1;6H" + strings.Repeat("\x1b[2147483646Z", 100), uv.Pos(0, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := newTestTerminal(t, 10, 1)
			done := make(chan struct{})
			go func() {
				term.WriteString(tc.input)
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("still moving the cursor after 1s")
			}
			if pos := term.CursorPosition(); pos != tc.pos {
				t.Errorf("cursor position: want %v, got %v", tc.pos, pos)
			}
		})
	}
}

func TestAltScreenSizedWhenUsed(t *testing.T) {
	e := NewEmulator(20, 5)
	if w := e.scrs[1].Width(); w != 0 {
		t.Fatalf("alt screen allocated up front: width %d", w)
	}

	e.Resize(30, 6)
	e.WriteString("\x1b[?1049hab\x1b[6;30Hz")

	if !e.IsAltScreen() || e.Width() != 30 || e.Height() != 6 {
		t.Fatalf("alt screen %dx%d, alt %v; want 30x6", e.Width(), e.Height(), e.IsAltScreen())
	}

	if got := e.CellAt(0, 0).Content + e.CellAt(29, 5).Content; got != "az" {
		t.Fatalf("alt screen corners %q, want az", got)
	}

	e.Resize(25, 4)
	e.WriteString("\x1b[?1049l")
	if e.IsAltScreen() || e.Width() != 25 || e.Height() != 4 {
		t.Fatalf("back on the main screen: %dx%d, alt %v", e.Width(), e.Height(), e.IsAltScreen())
	}
}

func TestAltScreenKeepsMarginsWhenReentered(t *testing.T) {
	e := NewEmulator(20, 10)
	e.WriteString("\x1b[?1049h\x1b[3;8r\x1b[?1049l\x1b[?1049h")

	want := uv.Rect(0, 2, 20, 6)
	if got := e.scr.ScrollRegion(); got != want {
		t.Fatalf("alt screen margins %v, want %v", got, want)
	}
}

// TestSaveCursorState checks what DECSC saves that the text of the screen
// doesn't show: the pen and the hyperlink, but not the cursor visibility and
// shape.
func TestSaveCursorState(t *testing.T) {
	const link = "\x1b]8;id=1;https://example.com/\x1b\\"
	for _, tc := range []struct {
		name  string
		input string
		want  uv.Cell
	}{
		{"Restores Pen And Link", "\x1b[1;31m" + link + "\x1b7\x1b[0m\x1b]8;;\x1b\\\x1b8X", uv.Cell{
			Content: "X",
			Width:   1,
			Style:   uv.Style{Fg: ansi.Red, Attrs: uv.AttrBold},
			Link:    uv.Link{URL: "https://example.com/", Params: "id=1"},
		}},
		{"Restores Background Pen", "\x1b[44m\x1b7\x1b[0m\x1b8X", uv.Cell{
			Content: "X",
			Width:   1,
			Style:   uv.Style{Bg: ansi.Blue},
		}},
		{"Without Save Resets Pen And Link", "\x1b[1;31m" + link + "\x1b8X", uv.Cell{Content: "X", Width: 1}},
		{"SCORC Restores Pen", "\x1b[3m\x1b[s\x1b[0m\x1b[uX", uv.Cell{
			Content: "X",
			Width:   1,
			Style:   uv.Style{Attrs: uv.AttrItalic},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newTestTerminal(t, 10, 2)
			e.WriteString(tc.input)
			if got := *e.CellAt(0, 0); got != tc.want {
				t.Fatalf("cell %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestRestoreCursorKeepsVisibilityAndShape checks that restoring leaves the
// cursor visibility and shape as they are, and tells the host nothing about
// them.
func TestRestoreCursorKeepsVisibilityAndShape(t *testing.T) {
	for _, tc := range []struct {
		name            string
		input           string
		restore         string
		hidden          bool
		style           CursorStyle
		blink           bool
		wantPositionCbs int
	}{
		{"Hidden After Save", "\x1b7\x1b[?25l\x1b[6 q\x1b[2;2H", "\x1b8", true, CursorBar, false, 1},
		{"Visible After Save", "\x1b[?25l\x1b[4 q\x1b7\x1b[?25h\x1b[2 q\x1b[2;2H", "\x1b8", false, CursorBlock, false, 1},
		{"SCORC", "\x1b[s\x1b[?25l\x1b[6 q\x1b[2;2H", "\x1b[u", true, CursorBar, false, 1},
		{"Mode 1048", "\x1b[?1048h\x1b[?25l\x1b[6 q\x1b[2;2H", "\x1b[?1048l", true, CursorBar, false, 1},
		{"Without Save", "\x1b[?25l\x1b[6 q\x1b[2;2H", "\x1b8", true, CursorBar, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newTestTerminal(t, 10, 3)
			var visibility, style, position int
			e.SetCallbacks(Callbacks{
				CursorVisibility: func(bool) { visibility++ },
				CursorStyle:      func(CursorStyle, bool) { style++ },
				CursorPosition:   func(_, _ uv.Position) { position++ },
			})
			e.WriteString(tc.input)
			visibility, style, position = 0, 0, 0

			e.WriteString(tc.restore)
			if got := e.CursorHidden(); got != tc.hidden {
				t.Errorf("hidden %v, want %v", got, tc.hidden)
			}
			if gotStyle, gotBlink := e.CursorStyle(); gotStyle != tc.style || gotBlink != tc.blink {
				t.Errorf("style %v blink %v, want %v blink %v", gotStyle, gotBlink, tc.style, tc.blink)
			}
			if got := e.CursorPosition(); got != uv.Pos(0, 0) {
				t.Errorf("position %v, want home", got)
			}
			if visibility != 0 || style != 0 {
				t.Errorf("restoring told the host about visibility %d times and shape %d times", visibility, style)
			}
			if position != tc.wantPositionCbs {
				t.Errorf("position callback fired %d times, want %d", position, tc.wantPositionCbs)
			}
		})
	}
}

// TestRestoreCursorAfterResize checks that a saved position is clamped to the
// current screen, and that a pending wrap only holds at the last column.
func TestRestoreCursorAfterResize(t *testing.T) {
	for _, tc := range []struct {
		name         string
		input        string
		w, h         int
		want         []string
		wantX, wantY int
	}{
		{"Shrunk Keeps Pending Wrap", "abcdefgh\x1b7\x1b[3;1H", 5, 2, []string{"abcde", "Z    "}, 1, 1},
		{"Grown Keeps Pending Wrap", "abcdefgh\x1b7\x1b[3;1H", 10, 2, []string{"abcdefgh  ", "Z         "}, 1, 1},
		{"Wide Keeps Pending Wrap", "abcdef\u4e00\x1b7\x1b[3;1H", 8, 2, []string{"abcdef\u4e00", "Z       "}, 1, 1},
		{"Same Width Keeps Pending Wrap", "abcdefgh\x1b7\x1b[3;1H", 8, 2, []string{"abcdefgh", "Z       "}, 1, 1},
		{"Clamps Row", "\x1b[4;2H\x1b7\x1b[1;1H", 8, 2, []string{"        ", " Z      "}, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newTestTerminal(t, 8, 4)
			e.WriteString(tc.input)
			e.Resize(tc.w, tc.h)
			e.WriteString("\x1b8Z")
			if got := termText(e); !slices.Equal(got, tc.want) {
				t.Errorf("screen %q, want %q", got, tc.want)
			}
			if got := e.CursorPosition(); got != uv.Pos(tc.wantX, tc.wantY) {
				t.Errorf("position %v, want %d,%d", got, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestSoftResetModes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		mode  ansi.Mode
		want  ansi.ModeSetting
	}{
		{"DECTCEM", "\x1b[?25l", ansi.ModeTextCursorEnable, ansi.ModeSet},
		{"IRM", "\x1b[4h", ansi.ModeInsertReplace, ansi.ModeReset},
		{"DECOM", "\x1b[?6h", ansi.ModeOrigin, ansi.ModeReset},
		{"DECAWM", "\x1b[?7l", ansi.ModeAutoWrap, ansi.ModeSet},
		{"DECCKM", "\x1b[?1h", ansi.ModeCursorKeys, ansi.ModeReset},
		{"DECKPNM", "\x1b=", ansi.ModeNumericKeypad, ansi.ModeReset},
		{"DECLRMM", "\x1b[?69h", ansi.ModeLeftRightMargin, ansi.ModeReset},
		{"LNM Kept", "\x1b[20h", ansi.ModeLineFeedNewLine, ansi.ModeSet},
		{"Mouse Kept", "\x1b[?1000h\x1b[?1006h", ansi.ModeMouseNormal, ansi.ModeSet},
		{"Mouse Format Kept", "\x1b[?1000h\x1b[?1006h", ansi.ModeMouseExtSgr, ansi.ModeSet},
		{"Focus Events Kept", "\x1b[?1004h", ansi.ModeFocusEvent, ansi.ModeSet},
		{"Bracketed Paste Kept", "\x1b[?2004h", ansi.ModeBracketedPaste, ansi.ModeSet},
		{"Alt Screen Kept", "\x1b[?1049h", ansi.ModeAltScreenSaveCursor, ansi.ModeSet},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestTerminal(t, 10, 4)
			e.WriteString(tt.input + "\x1b[!p")
			if got := e.modes[tt.mode]; got != tt.want {
				t.Errorf("mode %v is %v, want %v", tt.mode, got, tt.want)
			}
			if e.autoWrap != e.isModeSet(ansi.ModeAutoWrap) ||
				e.originMode != e.isModeSet(ansi.ModeOrigin) ||
				e.lineFeedNewLine != e.isModeSet(ansi.ModeLineFeedNewLine) {
				t.Errorf("cached modes out of step: %v %v %v", e.autoWrap, e.originMode, e.lineFeedNewLine)
			}
		})
	}
}

func TestSoftResetCursorVisibility(t *testing.T) {
	e := newTestTerminal(t, 10, 4)
	var got []bool
	e.SetCallbacks(Callbacks{CursorVisibility: func(visible bool) { got = append(got, visible) }})
	e.WriteString("\x1b[!p\x1b[?25l\x1b[!p\x1b[!p")
	if want := []bool{false, true}; !slices.Equal(got, want) {
		t.Errorf("visibility callbacks %v, want %v", got, want)
	}
	if e.CursorHidden() {
		t.Error("cursor hidden after DECSTR")
	}
}

func TestSoftResetStyle(t *testing.T) {
	e := newTestTerminal(t, 10, 4)
	e.WriteString("\x1b[1;31;44m\x1b7\x1b[!p")
	if pen := e.scr.cursorPen(); !pen.Equal(&uv.Style{}) {
		t.Errorf("pen %v after DECSTR, want default", pen)
	}
	e.WriteString("\x1b[1;31;44m\x1b8X")
	if c := e.CellAt(0, 0); c.Content != "X" || !c.Style.Equal(&uv.Style{}) {
		t.Errorf("cell %q with style %v after restoring the saved cursor, want default", c.Content, c.Style)
	}
}

func TestSoftResetCursorStyle(t *testing.T) {
	e := newTestTerminal(t, 10, 4)
	e.WriteString("\x1b[4 q\x1b[!p")
	if style, blink := e.CursorStyle(); style != CursorBlock || !blink {
		t.Errorf("cursor style %v blink %v, want blinking block", style, blink)
	}
}

// DECSTR leaves the screen, the alternate screen, the colors and the title as
// they are.
func TestSoftResetKeepsState(t *testing.T) {
	e := newTestTerminal(t, 10, 4)
	e.SetForegroundColor(color.White)
	e.WriteString("\x1b]2;title\a\x1b[?1049hhello\x1b[!p")
	if !e.IsAltScreen() {
		t.Error("left the alternate screen")
	}
	if e.title != "title" {
		t.Errorf("title %q, want %q", e.title, "title")
	}
	if e.ForegroundColor() != color.White {
		t.Errorf("foreground color %v, want white", e.ForegroundColor())
	}
	if got := termText(e)[0]; got != "hello     " {
		t.Errorf("first line %q, want %q", got, "hello     ")
	}
}

func TestScreenAlignmentTestStyle(t *testing.T) {
	e := newTestTerminal(t, 4, 2)
	e.WriteString("\x1b[1;31;44m\x1b#8")
	want := uv.Style{}
	for y := range e.Height() {
		for x := range e.Width() {
			if c := e.CellAt(x, y); c.Content != "E" || !c.Style.Equal(&want) {
				t.Fatalf("cell %d,%d is %q with style %v, want default E", x, y, c.Content, c.Style)
			}
		}
	}
	e.WriteString("X")
	if c := e.CellAt(0, 0); c.Style.Equal(&want) {
		t.Error("the pen was reset by DECALN")
	}
}

// BenchmarkNewEmulator is what an emulator takes before anything is written.
func BenchmarkNewEmulator(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = NewEmulator(120, 40)
	}
}
