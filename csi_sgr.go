package cvt

import (
	"image/color"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// handleSgr handles Select Graphic Rendition (SGR) escape sequences.
func (e *Emulator) handleSgr(params ansi.Params) {
	n := 0
	if !e.reference {
		n = e.readCommonStyle(params)
	}
	if n == 0 || n < len(params) {
		e.readStyle(params[n:])
	}
}

// readCommonStyle applies the parameters at the start of params that need no
// closer look, which are all of them in nearly every sequence, and returns how
// many they are: the common attributes, and colors separated by semicolons.
func (e *Emulator) readCommonStyle(params ansi.Params) int {
	pen := &e.scr.cur.Pen
	for i := 0; i < len(params); i++ {
		if params[i].HasMore() {
			return i
		}
		switch v := params[i].Param(0); v {
		case 0:
			*pen = uv.Style{}
		case 1:
			pen.Attrs |= uv.AttrBold
		case 2:
			pen.Attrs |= uv.AttrFaint
		case 3:
			pen.Attrs |= uv.AttrItalic
		case 4:
			pen.Underline = uv.UnderlineSingle
		case 7:
			pen.Attrs |= uv.AttrReverse
		case 22:
			pen.Attrs &^= uv.AttrBold | uv.AttrFaint
		case 23:
			pen.Attrs &^= uv.AttrItalic
		case 24:
			pen.Underline = uv.UnderlineNone
		case 27:
			pen.Attrs &^= uv.AttrReverse
		case 30, 31, 32, 33, 34, 35, 36, 37:
			pen.Fg = ansi.BasicColor(v - 30)
		case 39:
			pen.Fg = nil
		case 90, 91, 92, 93, 94, 95, 96, 97:
			pen.Fg = ansi.BrightBlack + ansi.BasicColor(v-90)
		case 49:
			pen.Bg = nil
		case 38, 48:
			c, n := e.readColor(params[i+1:])
			if n == 0 {
				return i
			}
			if v == 38 {
				pen.Fg = c
			} else {
				pen.Bg = c
			}
			i += n
		default:
			return i
		}
	}
	return len(params)
}

// readColor reads the color params start with, 5;n or 2;r;g;b, and returns how
// many of them it is made of, 0 when it is written another way.
func (e *Emulator) readColor(params ansi.Params) (color.Color, int) {
	switch {
	case len(params) >= 2 && params[0] == 5 && !params[1].HasMore():
		return ansi.IndexedColor(params[1].Param(0)), 2 //nolint:gosec
	case len(params) >= 4 && params[0] == 2 &&
		!params[1].HasMore() && !params[2].HasMore() && !params[3].HasMore():
		c := color.RGBA{
			R: uint8(params[1].Param(0)), //nolint:gosec
			G: uint8(params[2].Param(0)), //nolint:gosec
			B: uint8(params[3].Param(0)), //nolint:gosec
			A: 0xff,
		}
		// Programs switch between a few colors all the time. The last ones
		// are kept, so they are not allocated anew each time.
		kept := &e.rgb[(c.R^c.G<<2^c.B<<4)%uint8(len(e.rgb))]
		if *kept != color.Color(c) {
			*kept = c
		}
		return *kept, 4
	}
	return nil, 0
}

// readStyle is handleSgr for any parameters.
func (e *Emulator) readStyle(params ansi.Params) {
	pen := &e.scr.cur.Pen
	// SGR 21 is a double underline in ECMA-48 and xterm, which ReadStyle
	// doesn't know, so it is applied between the parts ReadStyle reads.
	start := 0
	for i := 0; i < len(params); i++ {
		switch v := params[i].Param(0); {
		case params[i].HasMore():
			// Sub-parameters, as in 4:3 or 38:2::r:g:b.
			for i < len(params) && params[i].HasMore() {
				i++
			}
		case v == 38 || v == 48 || v == 58:
			// 38;5;n and 38;2;r;g;b.
			if mode, _, _ := params.Param(i+1, 0); mode == 5 {
				i += 2
			} else if mode == 2 {
				i += 4
			}
		case v == 21:
			if i > start {
				uv.ReadStyle(params[start:i], pen)
			}
			pen.Underline = uv.UnderlineDouble
			start = i + 1
		}
	}
	if start == 0 || start < len(params) {
		uv.ReadStyle(params[start:], pen)
	}
}
