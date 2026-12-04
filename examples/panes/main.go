package main

// Runs htop and your shell side by side, each in its own virtual terminal.
// Press ctrl+o to move focus between them. Quits once both have exited.

import (
	"cmp"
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

var (
	box    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
	label  = lipgloss.NewStyle().Padding(0, 1)
	faint  = lipgloss.NewStyle().Foreground(tone.Squid)
	accent = lipgloss.NewStyle().Foreground(tone.Charple)
)

type (
	outputMsg struct{}
	exitMsg   struct{}
)

type pane struct {
	name string
	term *cvt.SafeEmulator
	pty  xpty.Pty
}

type model struct {
	panes  []*pane
	focus  int
	output chan struct{}
	exited chan struct{}
	alive  int
}

func (m *model) start(name string, args ...string) error {
	pty, err := xpty.NewPty(80, 24)
	if err != nil {
		return err //nolint:wrapcheck
	}
	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec
	if err := pty.Start(cmd); err != nil {
		_ = pty.Close()
		return err //nolint:wrapcheck
	}

	p := &pane{name: name, term: cvt.NewSafeEmulator(80, 24), pty: pty}
	m.panes = append(m.panes, p)
	m.alive++

	go io.Copy(pty, p.term) //nolint:errcheck

	go func() {
		_ = xpty.WaitProcess(context.Background(), cmd)
		m.exited <- struct{}{}
	}()

	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := pty.Read(buf)
			if n > 0 {
				_, _ = p.term.Write(buf[:n])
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
	return nil
}

func (m *model) wait() tea.Msg {
	select {
	case <-m.output:
		return outputMsg{}
	case <-m.exited:
		return exitMsg{}
	}
}

func (m *model) Init() tea.Cmd {
	return m.wait
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// One row for each pane's label, one for the help line.
		h := msg.Height - box.GetVerticalFrameSize() - 2
		left := msg.Width * 3 / 5
		for i, w := range []int{left, msg.Width - left} {
			w -= box.GetHorizontalFrameSize()
			m.panes[i].term.Resize(w, h)
			_ = m.panes[i].pty.Resize(w, h)
		}
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+o" {
			m.focus = (m.focus + 1) % len(m.panes)
			return m, nil
		}
		m.panes[m.focus].term.SendKey(cvt.KeyPressEvent(msg))
	case tea.PasteMsg:
		m.panes[m.focus].term.Paste(msg.Content)
	case outputMsg:
		return m, m.wait
	case exitMsg:
		if m.alive--; m.alive == 0 {
			return m, tea.Quit
		}
		return m, m.wait
	}
	return m, nil
}

func (m *model) View() tea.View {
	views := make([]string, len(m.panes))
	for i, p := range m.panes {
		color, text := faint, faint
		if i == m.focus {
			color, text = accent, lipgloss.NewStyle()
		}
		screen := "main screen"
		if p.term.IsAltScreen() {
			screen = "alt screen"
		}
		info := fmt.Sprintf("%d×%d · %s", p.term.Width(), p.term.Height(), screen)
		views[i] = lipgloss.JoinVertical(lipgloss.Left,
			label.Render(text.Bold(true).Render(p.name)+" "+faint.Render(info)),
			box.BorderForeground(color.GetForeground()).
				Width(p.term.Width()+box.GetHorizontalFrameSize()).
				Height(p.term.Height()+box.GetVerticalFrameSize()).
				Render(p.term.Render()),
		)
	}

	help := label.Render(faint.Render("ctrl+o switch pane"))
	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, views...), help))
	v.AltScreen = true

	p := m.panes[m.focus]
	if !p.term.CursorHidden() {
		x := 1
		for _, other := range m.panes[:m.focus] {
			x += other.term.Width() + box.GetHorizontalFrameSize()
		}
		pos := p.term.CursorPosition()
		v.Cursor = tea.NewCursor(x+pos.X, 2+pos.Y)
	}
	return v
}

func main() {
	m := &model{output: make(chan struct{}, 1), exited: make(chan struct{})}
	shell := cmp.Or(os.Getenv("SHELL"), "/bin/sh")
	for _, err := range []error{
		m.start("htop", "htop"),
		m.start("shell", shell),
	} {
		if err != nil {
			fmt.Println("Error starting program:", err)
			os.Exit(1)
		}
	}
	m.focus = 1

	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
	for _, p := range m.panes {
		_ = p.pty.Close()
	}
}
