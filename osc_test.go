package cvt

import (
	"slices"
	"testing"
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

func TestNotify(t *testing.T) {
	t.Parallel()

	type notification struct{ title, body string }

	tests := []struct {
		name  string
		input string
		want  []notification
	}{
		{"osc 9", "\x1b]9;Build done\x07", []notification{{"", "Build done"}}},
		{"osc 9 st", "\x1b]9;Build done\x1b\\", []notification{{"", "Build done"}}},
		{"osc 9 empty body", "\x1b]9;\x07", nil},
		{"osc 9 no body", "\x1b]9\x07", nil},
		{"osc 9 body with semicolons", "\x1b]9;a;b;c\x07", []notification{{"", "a;b;c"}}},
		{"osc 9 body starting with number", "\x1b]9;4 apples\x07", []notification{{"", "4 apples"}}},
		{"osc 9 body of only a number", "\x1b]9;42\x07", []notification{{"", "42"}}},
		{"osc 9 body with number after semicolon", "\x1b]9;hi;4;5\x07", []notification{{"", "hi;4;5"}}},
		{"conemu sleep", "\x1b]9;1;100\x07", nil},
		{"conemu message box", "\x1b]9;2;text\x07", nil},
		{"conemu cwd", "\x1b]9;9;/tmp\x07", nil},
		{"conemu wait for input", "\x1b]9;5\x07", nil},
		{"conemu prompt start", "\x1b]9;12\x07", nil},
		{"conemu progress without arguments", "\x1b]9;4\x07", nil},
		{"number after the conemu commands", "\x1b]9;13;x\x07", []notification{{"", "13;x"}}},
		{"number like a conemu command", "\x1b]9;99;x\x07", []notification{{"", "99;x"}}},
		{"osc 777", "\x1b]777;notify;Title;Body\x07", []notification{{"Title", "Body"}}},
		{"osc 777 st", "\x1b]777;notify;Title;Body\x1b\\", []notification{{"Title", "Body"}}},
		{"osc 777 body with semicolons", "\x1b]777;notify;T;a;b;c\x07", []notification{{"T", "a;b;c"}}},
		{"osc 777 empty body", "\x1b]777;notify;Title;\x07", []notification{{"Title", ""}}},
		{"osc 777 empty title", "\x1b]777;notify;;Body\x07", []notification{{"", "Body"}}},
		{"osc 777 no body", "\x1b]777;notify;Title\x07", []notification{{"Title", ""}}},
		{"osc 777 no title", "\x1b]777;notify\x07", nil},
		{"osc 777 empty", "\x1b]777;notify;;\x07", nil},
		{"osc 777 other subcommand", "\x1b]777;precmd\x07", nil},
		{"osc 777 other subcommand with args", "\x1b]777;preexec;ls\x07", nil},
		{"multiple", "\x1b]9;one\x07\x1b]777;notify;t;two\x07", []notification{{"", "one"}, {"t", "two"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []notification
			term := newTestTerminal(t, 80, 24)
			term.SetCallbacks(Callbacks{Notify: func(title, body string) {
				got = append(got, notification{title, body})
			}})
			_, _ = term.Write([]byte(tt.input))
			if !slices.Equal(got, tt.want) {
				t.Errorf("notifications = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProgress(t *testing.T) {
	t.Parallel()

	type report struct{ state, progress int }

	tests := []struct {
		name  string
		input string
		want  []report
	}{
		{"remove", "\x1b]9;4;0\x07", []report{{0, -1}}},
		{"remove with progress", "\x1b]9;4;0;50\x07", []report{{0, 50}}},
		{"normal", "\x1b]9;4;1;42\x07", []report{{1, 42}}},
		{"normal st", "\x1b]9;4;1;42\x1b\\", []report{{1, 42}}},
		{"normal zero", "\x1b]9;4;1;0\x07", []report{{1, 0}}},
		{"normal full", "\x1b]9;4;1;100\x07", []report{{1, 100}}},
		{"normal missing progress", "\x1b]9;4;1\x07", []report{{1, -1}}},
		{"normal empty progress", "\x1b]9;4;1;\x07", nil},
		{"normal invalid progress", "\x1b]9;4;1;abc\x07", nil},
		{"normal extra argument", "\x1b]9;4;1;50;x\x07", nil},
		{"normal progress over 100", "\x1b]9;4;1;150\x07", []report{{1, 100}}},
		{"normal negative progress", "\x1b]9;4;1;-5\x07", []report{{1, 0}}},
		{"error", "\x1b]9;4;2;70\x07", []report{{2, 70}}},
		{"indeterminate", "\x1b]9;4;3\x07", []report{{3, -1}}},
		{"warning", "\x1b]9;4;4;30\x07", []report{{4, 30}}},
		{"warning keeps progress", "\x1b]9;4;4\x07", []report{{4, -1}}},
		{"unknown state", "\x1b]9;4;5;10\x07", nil},
		{"negative state", "\x1b]9;4;-1;10\x07", nil},
		{"invalid state", "\x1b]9;4;x;10\x07", nil},
		{"missing state", "\x1b]9;4;\x07", nil},
		{"multiple", "\x1b]9;4;1;10\x07\x1b]9;4;0\x07", []report{{1, 10}, {0, -1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []report
			notified := false
			term := newTestTerminal(t, 80, 24)
			term.SetCallbacks(Callbacks{
				Notify: func(string, string) { notified = true },
				Progress: func(state, progress int) {
					got = append(got, report{state, progress})
				},
			})
			_, _ = term.Write([]byte(tt.input))
			if !slices.Equal(got, tt.want) {
				t.Errorf("progress = %v, want %v", got, tt.want)
			}
			if notified {
				t.Error("progress report must not be a notification")
			}
		})
	}
}

func TestNotifyNilCallbacks(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"\x1b]9;body\x07",
		"\x1b]777;notify;title;body\x07",
		"\x1b]9;4;1;50\x07",
	} {
		term := newTestTerminal(t, 80, 24)
		if _, err := term.Write([]byte(input + "ok")); err != nil {
			t.Fatalf("Write(%q) error: %v", input, err)
		}
		if got := term.CellAt(0, 0); got == nil || got.Content != "o" {
			t.Errorf("Write(%q): cell (0,0) = %v, want %q", input, got, "o")
		}
	}
}
