package cvt

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/parser"
)

func (e *Emulator) handleCsi(cmd ansi.Cmd, params ansi.Params) {
	e.flushGrapheme() // Flush any pending grapheme before handling CSI sequences.
	if !e.handlers.handleCsi(cmd, params) {
		e.logf("unhandled sequence: CSI %q", paramsString(cmd, params))
	}
}

// writeCsi handles the CSI sequence p starts with, as the parser would, and
// returns its length. It returns 0 for what it leaves to the parser: a
// sequence that p does not hold whole, with intermediate bytes, control
// characters or more parameters than there is space for.
func (e *Emulator) writeCsi(p []byte) int {
	if len(p) < 3 || p[1] != '[' {
		return 0
	}

	i, cmd := 2, 0
	if p[i] >= '<' && p[i] <= '?' {
		cmd = int(p[i]) << parser.PrefixShift
		i++
	}

	n, param := 0, ansi.Param(parser.MissingParam)
	for ; i < len(p); i++ {
		switch b := p[i]; {
		case b >= '0' && b <= '9':
			if param == parser.MissingParam {
				param = 0
			}
			if param > parser.MaxParam {
				return 0 // the parser knows what comes of it
			}
			param = param*10 + ansi.Param(b-'0')
		case b == ';' || b == ':':
			if n == len(e.params)-1 {
				return 0
			}
			if b == ':' {
				param |= parser.HasMoreFlag
			}
			e.params[n] = param
			n, param = n+1, parser.MissingParam
		case b >= '@' && b <= '~':
			if n > 0 || param != parser.MissingParam {
				e.params[n] = param
				n++
			}
			e.handleCsi(ansi.Cmd(cmd|int(b)), e.params[:n])
			return i + 1
		default:
			return 0
		}
	}
	return 0
}

func (e *Emulator) handleRequestMode(params ansi.Params, isAnsi bool) {
	n, _, ok := params.Param(0, 0)
	if !ok || n == 0 {
		return
	}

	var mode ansi.Mode = ansi.DECMode(n)
	if isAnsi {
		mode = ansi.ANSIMode(n)
	}

	setting := e.modes[mode]
	if mode == ansi.ModeSynchronizedOutput && e.view() == e.scr {
		// A resize or the timeout ended it without resetting it.
		setting = ansi.ModeReset
	}
	_, _ = io.WriteString(e.pw, ansi.ReportMode(mode, setting))
}

func paramsString(cmd ansi.Cmd, params ansi.Params) string {
	var s strings.Builder
	if mark := cmd.Prefix(); mark != 0 {
		s.WriteByte(mark)
	}
	params.ForEach(-1, func(i, p int, more bool) {
		fmt.Fprintf(&s, "%d", p)
		if i < len(params)-1 {
			if more {
				s.WriteByte(':')
			} else {
				s.WriteByte(';')
			}
		}
	})
	if inter := cmd.Intermediate(); inter != 0 {
		s.WriteByte(inter)
	}
	if final := cmd.Final(); final != 0 {
		s.WriteByte(final)
	}
	return s.String()
}
