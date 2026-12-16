// Package cvt provides a virtual terminal implementation.
package cvt

import (
	"bytes"
	"encoding/base64"
	"image/color"
	"io"
	"slices"

	"github.com/charmbracelet/x/ansi"
)

// handleOsc handles an OSC escape sequence.
func (e *Emulator) handleOsc(cmd int, data []byte) {
	e.flushGrapheme() // Flush any pending grapheme before handling OSC sequences.
	if !e.handlers.handleOsc(cmd, data) {
		e.logf("unhandled sequence: OSC %q", data)
	}
}

func (e *Emulator) handleTitle(cmd int, data []byte) {
	_, text, ok := bytes.Cut(data, []byte{';'})
	if !ok {
		// Invalid, ignore
		return
	}
	name := string(text)
	switch cmd {
	case 0: // Set window title and icon name
		e.setTitle(name)
		e.setIconName(name)
	case 1: // Set icon name
		e.setIconName(name)
	case 2: // Set window title
		e.setTitle(name)
	}
}

func (e *Emulator) setTitle(name string) {
	e.title = name
	if e.cb.Title != nil {
		e.cb.Title(name)
	}
}

func (e *Emulator) setIconName(name string) {
	e.iconName = name
	if e.cb.IconName != nil {
		e.cb.IconName(name)
	}
}

// maxTitleStack is the most entries xterm keeps on the title stack.
const maxTitleStack = 10

// Which parts of an entry on the title stack are meant to be restored.
const (
	titleIcon = 1 << iota
	titleWindow
)

type titleEntry struct {
	iconName, title string
	which           int
}

// pushTitle pushes the parts of the icon name and title selected by which on
// the title stack, dropping the oldest entry if it is full.
func (e *Emulator) pushTitle(which int) {
	if len(e.titleStack) == maxTitleStack {
		e.titleStack = slices.Delete(e.titleStack, 0, 1)
	}
	e.titleStack = append(e.titleStack, titleEntry{e.iconName, e.title, which})
}

// popTitle pops the title stack and restores the parts of the icon name and
// title selected by which that were pushed.
func (e *Emulator) popTitle(which int) {
	if len(e.titleStack) == 0 {
		return
	}
	entry := e.titleStack[len(e.titleStack)-1]
	e.titleStack = e.titleStack[:len(e.titleStack)-1]
	if which&entry.which&titleWindow != 0 {
		e.setTitle(entry.title)
	}
	if which&entry.which&titleIcon != 0 {
		e.setIconName(entry.iconName)
	}
}

func (e *Emulator) handleDefaultColor(cmd int, data []byte) {
	if cmd != 10 && cmd != 11 && cmd != 12 &&
		cmd != 110 && cmd != 111 && cmd != 112 {
		// Invalid, ignore
		return
	}

	parts := bytes.Split(data, []byte{';'})
	if len(parts) == 0 {
		// Invalid, ignore
		return
	}

	cb := func(c color.Color) {
		switch cmd {
		case 10, 110: // Foreground color
			e.SetForegroundColor(c)
		case 11, 111: // Background color
			e.SetBackgroundColor(c)
		case 12, 112: // Cursor color
			e.SetCursorColor(c)
		}
	}

	switch len(parts) {
	case 1: // Reset color
		cb(nil)
	case 2: // Set/Query color
		arg := string(parts[1])
		if arg == "?" {
			var xrgb ansi.XRGBColor
			switch cmd {
			case 10: // Query foreground color
				xrgb.Color = e.ForegroundColor()
				if xrgb.Color != nil {
					io.WriteString(e.pw, ansi.SetForegroundColor(xrgb.String())) //nolint:errcheck,gosec
				}
			case 11: // Query background color
				xrgb.Color = e.BackgroundColor()
				if xrgb.Color != nil {
					io.WriteString(e.pw, ansi.SetBackgroundColor(xrgb.String())) //nolint:errcheck,gosec
				}
			case 12: // Query cursor color
				xrgb.Color = e.CursorColor()
				if xrgb.Color != nil {
					io.WriteString(e.pw, ansi.SetCursorColor(xrgb.String())) //nolint:errcheck,gosec
				}
			}
		} else if c := ansi.XParseColor(arg); c != nil {
			cb(c)
		}
	}
}

func (e *Emulator) handleWorkingDirectory(cmd int, data []byte) {
	if cmd != 7 {
		// Invalid, ignore
		return
	}

	// The data is the working directory path.
	_, text, ok := bytes.Cut(data, []byte{';'})
	if !ok {
		// Invalid, ignore
		return
	}

	path := string(text)
	e.cwd = path

	if e.cb.WorkingDirectory != nil {
		e.cb.WorkingDirectory(path)
	}
}

func (e *Emulator) handleHyperlink(cmd int, data []byte) {
	if cmd != 8 {
		// Invalid, ignore
		return
	}

	// The URI may itself contain semicolons.
	_, rest, ok := bytes.Cut(data, []byte{';'})
	if !ok {
		// Invalid, ignore
		return
	}
	params, uri, ok := bytes.Cut(rest, []byte{';'})
	if !ok {
		// Invalid, ignore
		return
	}

	e.scr.cur.Link.Params = string(params)
	e.scr.cur.Link.URL = string(uri)
}

func (e *Emulator) handleClipboard(data []byte) {
	parts := bytes.Split(data, []byte{';'})
	if len(parts) != 3 {
		// Invalid, ignore
		return
	}

	selection := byte('c')
	if i := bytes.IndexAny(parts[1], "cpqs01234567"); i >= 0 {
		selection = parts[1][i]
	}

	if string(parts[2]) == "?" {
		if e.cb.ReadClipboard == nil {
			return
		}
		if d, ok := e.cb.ReadClipboard(selection); ok {
			_, _ = io.WriteString(e.pw, ansi.SetClipboard(selection, string(d)))
		}
		return
	}

	if e.cb.WriteClipboard == nil {
		return
	}
	// An empty payload decodes to empty data, which clears the selection.
	if d, err := base64.StdEncoding.DecodeString(string(parts[2])); err == nil {
		e.cb.WriteClipboard(selection, d)
	}
}
