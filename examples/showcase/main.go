package main

// Runs a program (btop by default) in a terminal drawn inside a rounded
// border. Pass a different command as arguments, e.g. `go run ./showcase htop`.

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/charmbracelet/x/xpty"
)

var frame = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(tone.Charple).
	MarginLeft(3).
	MarginRight(1)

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

func newModel(args []string) (model, error) {
	pty, err := xpty.NewPty(80, 24)
	if err != nil {
		return model{}, err //nolint:wrapcheck
	}

	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec
	if err := pty.Start(cmd); err != nil {
		_ = pty.Close()
		return model{}, err //nolint:wrapcheck
	}

	m := model{
		term:   cvt.NewSafeEmulator(80, 24),
		pty:    pty,
		output: make(chan struct{}, 1),
		exited: make(chan struct{}),
	}

	go io.Copy(pty, m.term) //nolint:errcheck

	go func() {
		_ = xpty.WaitProcess(context.Background(), cmd)
		close(m.exited)
	}()

	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := pty.Read(buf)
			if n > 0 {
				_, _ = m.term.Write(buf[:n])
				select {
				case m.output <- struct{}{}:
				default:
				}
			}
			if err != nil {
				return
			}
		}
	}()

	return m, nil
}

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
		w := max(1, msg.Width-frame.GetHorizontalFrameSize())
		h := max(1, msg.Height-frame.GetVerticalFrameSize())
		m.term.Resize(w, h)
		_ = m.pty.Resize(w, h)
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
	v := tea.NewView(frame.Render(m.term.Render()))
	v.AltScreen = true
	if !m.term.CursorHidden() {
		pos := m.term.CursorPosition()
		v.Cursor = tea.NewCursor(
			pos.X+frame.GetMarginLeft()+frame.GetBorderLeftSize(),
			pos.Y+frame.GetBorderTopSize(),
		)
	}
	return v
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"btop"}
	}

	m, err := newModel(args)
	if err != nil {
		fmt.Println("Error starting program:", err)
		os.Exit(1)
	}
	defer m.pty.Close() //nolint:errcheck

	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
