package main

// Runs a command in a virtual terminal and prints what its screen looks like
// once it exits.
//
//	go run ./snapshot ls -la --color=always

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"

	"charm.land/cvt"
	"github.com/charmbracelet/x/xpty"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"ls", "-la", "--color=always"}
	}

	pty, err := xpty.NewPty(80, 24)
	if err != nil {
		log.Fatal(err)
	}
	defer pty.Close() //nolint:errcheck

	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec
	if err := pty.Start(cmd); err != nil {
		log.Fatal(err)
	}

	term := cvt.NewEmulator(80, 24)
	defer term.Close() //nolint:errcheck

	term.SetCallbacks(cvt.Callbacks{
		Title: func(title string) { fmt.Println("title:", title) },
	})

	// Replies to the program's queries go back through the PTY.
	go io.Copy(pty, term) //nolint:errcheck

	// Feed the program's output to the emulator.
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(term, pty)
		close(done)
	}()

	_ = xpty.WaitProcess(context.Background(), cmd)

	// Close the program's side of the PTY, so reading ends once the rest of
	// its output is read.
	if p, ok := pty.(*xpty.UnixPty); ok {
		_ = p.Slave().Close()
	} else {
		_ = pty.Close()
	}
	<-done

	fmt.Println(term.Render())
	fmt.Println("cursor:", term.CursorPosition())
}
