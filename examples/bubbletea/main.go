package main

// Runs your shell inside a Bubble Tea program. Type exit to quit.

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"github.com/charmbracelet/x/xpty"
)

type (
	outputMsg struct{}
	exitMsg   struct{}
)

type model struct {
	term   *cvt.SafeEmulator
	pty    xpty.Pty
	output chan struct{}
	exited chan struct{}
}

func newModel() (model, error) {
	pty, err := xpty.NewPty(80, 24)
	if err != nil {
		return model{}, err //nolint:wrapcheck
	}

	cmd := exec.Command(cmp.Or(os.Getenv("SHELL"), "/bin/sh")) //nolint:gosec
	if err := pty.Start(cmd); err != nil {
		_ = pty.Close()
		return model{}, err //nolint:wrapcheck
	}

	m := model{
		// Safe, since output is written from another goroutine while
		// Bubble Tea renders the screen.
		term:   cvt.NewSafeEmulator(80, 24),
		pty:    pty,
		output: make(chan struct{}, 1),
		exited: make(chan struct{}),
	}

	// Keys and replies to the shell's queries go to the shell.
	go io.Copy(pty, m.term) //nolint:errcheck

	go func() {
		_ = xpty.WaitProcess(context.Background(), cmd)
		close(m.exited)
	}()

	draw := func() {
		select {
		case m.output <- struct{}{}:
		default:
		}
	}
	// A program can leave synchronized output set, so draw again once it
	// times out.
	redraw := time.AfterFunc(cvt.SyncTimeout, draw)

	// The shell's output goes into the emulator.
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := pty.Read(buf)
			if n > 0 {
				_, _ = m.term.Write(buf[:n])
				draw()
				redraw.Reset(cvt.SyncTimeout)
			}
			if err != nil {
				return
			}
		}
	}()

	return m, nil
}

// wait waits for new output, or for the shell to exit.
func (m model) wait() tea.Msg {
	select {
	case <-m.output:
		return outputMsg{}
	case <-m.exited:
		return exitMsg{}
	}
}

func (m model) Init() tea.Cmd {
	return m.wait
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.term.Resize(msg.Width, msg.Height)
		_ = m.pty.Resize(msg.Width, msg.Height)
	case tea.KeyPressMsg:
		m.term.SendKey(cvt.KeyPressEvent(msg))
	case tea.PasteMsg:
		m.term.Paste(msg.Content)
	case outputMsg:
		return m, m.wait
	case exitMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() tea.View {
	v := tea.NewView(m.term.Render())
	v.AltScreen = true
	if !m.term.CursorHidden() {
		pos := m.term.CursorPosition()
		v.Cursor = tea.NewCursor(pos.X, pos.Y)
	}
	return v
}

func main() {
	m, err := newModel()
	if err != nil {
		fmt.Println("Error starting shell:", err)
		os.Exit(1)
	}
	defer m.pty.Close() //nolint:errcheck

	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
