// Package cvt provides a virtual terminal implementation.
// SKIP: Fix typecheck errors - function signature mismatches and undefined types
package cvt

import (
	"bytes"
	"image/color"
	"io"
	"strconv"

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
	parts := bytes.Split(data, []byte{';'})
	if len(parts) != 2 {
		// Invalid, ignore
		return
	}
	switch cmd {
	case 0: // Set window title and icon name
		name := string(parts[1])
		e.iconName, e.title = name, name
		if e.cb.Title != nil {
			e.cb.Title(name)
		}
		if e.cb.IconName != nil {
			e.cb.IconName(name)
		}
	case 1: // Set icon name
		name := string(parts[1])
		e.iconName = name
		if e.cb.IconName != nil {
			e.cb.IconName(name)
		}
	case 2: // Set window title
		name := string(parts[1])
		e.title = name
		if e.cb.Title != nil {
			e.cb.Title(name)
		}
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
	parts := bytes.Split(data, []byte{';'})
	if len(parts) != 2 {
		// Invalid, ignore
		return
	}

	path := string(parts[1])
	e.cwd = path

	if e.cb.WorkingDirectory != nil {
		e.cb.WorkingDirectory(path)
	}
}

// handleNotify handles the desktop notifications of OSC 9 and OSC 777, and
// the progress reports of OSC 9 ; 4.
func (e *Emulator) handleNotify(cmd int, data []byte) {
	_, payload, _ := bytes.Cut(data, []byte{';'})

	var title, body []byte
	if cmd == 777 {
		// OSC 777 ; notify ; title ; body
		parts := bytes.SplitN(payload, []byte{';'}, 3)
		if string(parts[0]) != "notify" || len(parts) < 2 {
			return
		}
		title = parts[1]
		if len(parts) == 3 {
			body = parts[2]
		}
	} else {
		// Like in kitty, a payload that starts with one of the ConEmu
		// commands, numbered 1 to 12, isn't a notification.
		num, args, _ := bytes.Cut(payload, []byte{';'})
		switch string(num) {
		case "4":
			e.handleProgress(args)
			return
		case "1", "2", "3", "5", "6", "7", "8", "9", "10", "11", "12":
			return
		}
		body = payload
	}

	if e.cb.Notify != nil && (len(title) > 0 || len(body) > 0) {
		e.cb.Notify(string(title), string(body))
	}
}

// handleProgress handles the arguments of OSC 9 ; 4 ; state ; progress. Like
// in kitty, a malformed report is ignored.
func (e *Emulator) handleProgress(args []byte) {
	stateArg, progressArg, hasProgress := bytes.Cut(args, []byte{';'})
	state, err := strconv.Atoi(string(stateArg))
	if err != nil || state < 0 || state > 4 {
		return
	}
	progress := -1
	if hasProgress {
		if progress, err = strconv.Atoi(string(progressArg)); err != nil {
			return
		}
		progress = min(max(progress, 0), 100)
	}
	if e.cb.Progress != nil {
		e.cb.Progress(state, progress)
	}
}

func (e *Emulator) handleHyperlink(cmd int, data []byte) {
	parts := bytes.Split(data, []byte{';'})
	if len(parts) != 3 || cmd != 8 {
		// Invalid, ignore
		return
	}

	e.scr.cur.Link.Params = string(parts[1])
	e.scr.cur.Link.URL = string(parts[2])
}
