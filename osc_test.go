package cvt

import "testing"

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

func TestHandleTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		title string
		icon  string
	}{
		{"OSC 0 plain", "\x1b]0;abc\x07", "abc", "abc"},
		{"OSC 0 semicolons", "\x1b]0;a;b;c\x07", "a;b;c", "a;b;c"},
		{"OSC 0 empty", "\x1b]0;\x07", "", ""},
		{"OSC 1 plain", "\x1b]1;abc\x07", "", "abc"},
		{"OSC 1 semicolons", "\x1b]1;a;b\x07", "", "a;b"},
		{"OSC 1 empty", "\x1b]1;\x07", "", ""},
		{"OSC 2 plain", "\x1b]2;abc\x07", "abc", ""},
		{"OSC 2 semicolons", "\x1b]2;a;b\x07", "a;b", ""},
		{"OSC 2 leading semicolon", "\x1b]2;;b\x07", ";b", ""},
		{"OSC 2 empty", "\x1b]2;\x07", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			term := newTestTerminal(t, 80, 24)
			var title, icon string
			term.SetCallbacks(Callbacks{
				Title:    func(s string) { title = s },
				IconName: func(s string) { icon = s },
			})
			_, _ = term.Write([]byte(tt.input))
			if title != tt.title {
				t.Errorf("title = %q, want %q", title, tt.title)
			}
			if icon != tt.icon {
				t.Errorf("icon name = %q, want %q", icon, tt.icon)
			}
		})
	}
}

func TestHandleWorkingDirectory(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
		set   bool
	}{
		{"plain", "\x1b]7;file://host/tmp/a\x07", "file://host/tmp/a", true},
		{"semicolons", "\x1b]7;file://host/tmp/a;b;c\x07", "file://host/tmp/a;b;c", true},
		{"empty", "\x1b]7;\x07", "", true},
		{"no separator", "\x1b]7\x07", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			term := newTestTerminal(t, 80, 24)
			var got string
			var set bool
			term.SetCallbacks(Callbacks{
				WorkingDirectory: func(s string) { got, set = s, true },
			})
			_, _ = term.Write([]byte(tt.input))
			if got != tt.want || set != tt.set {
				t.Errorf("got (%q, %v), want (%q, %v)", got, set, tt.want, tt.set)
			}
		})
	}
}

func TestHandleHyperlinkPayloads(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		input      string
		wantURL    string
		wantParams string
	}{
		{"semicolon in uri", "\x1b]8;;http://h/a;b\x07", "http://h/a;b", ""},
		{"params and semicolons in uri", "\x1b]8;id=x;http://h/a;b;c\x07", "http://h/a;b;c", "id=x"},
		{"multiple params", "\x1b]8;id=x:k=v;http://h/\x07", "http://h/", "id=x:k=v"},
		{"empty uri closes link", "\x1b]8;;\x07", "", ""},
		{"empty uri keeps params", "\x1b]8;id=x;\x07", "", "id=x"},
		{"missing uri is ignored", "\x1b]8;id=x\x07", "", ""},
		{"missing params is ignored", "\x1b]8\x07", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			term := newTestTerminal(t, 80, 24)
			_, _ = term.Write([]byte(tt.input + "X"))
			cell := term.CellAt(0, 0)
			if cell == nil {
				t.Fatal("cell at (0,0) is nil")
			}
			if cell.Link.URL != tt.wantURL {
				t.Errorf("Link.URL = %q, want %q", cell.Link.URL, tt.wantURL)
			}
			if cell.Link.Params != tt.wantParams {
				t.Errorf("Link.Params = %q, want %q", cell.Link.Params, tt.wantParams)
			}
		})
	}
}
