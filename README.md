# VT

<p>
    <picture>
    <!-- This will have the art  -->
    </picture>
    <br>
    <a href="https://github.com/charmbracelet/vt/releases"><img src="https://img.shields.io/github/release/charmbracelet/vt.svg" alt="Latest Release"></a>
    <a href="https://pkg.go.dev/charm.sh/vt?tab=doc"><img src="https://pkg.go.dev/badge/charm.land/vt?utm_source=godoc" alt="Go Docs"></a>
    <a href="https://github.com/charmbracelet/vt/actions"><img src="https://github.com/charmbracelet/vt/workflows/ci/badge.svg" alt="Build Status"></a>
</p>

A virtual terminal emulator for Go. Feed it a program's output and it keeps the
screen up to date the way a real terminal would: cells, styles, cursor, colors,
modes, and scrollback. Use it to test terminal apps, drive them from code, or
embed a terminal inside your own TUI.

## Installation

```sh
go get charm.land/vt
```

## Usage

```go
term := vt.NewEmulator(80, 24)
defer term.Close()

// Everything the terminal sends back to the program comes out of Read.
go io.Copy(io.Discard, term)

term.WriteString("\x1b[1;35mHello\x1b[m, world!\r\n")

fmt.Println(term.String())         // plain text
fmt.Println(term.Render())         // text with styles, as ANSI
fmt.Println(term.CursorPosition()) // (0,1)

cell := term.CellAt(0, 0)
fmt.Println(cell.Content, cell.Style.Fg == ansi.Magenta) // H true
```

> [!IMPORTANT]
> Keys, mouse events, pastes, and replies to queries (like "where
> is the cursor?") go out through an unbuffered pipe. Always read from the
> emulator, or `Write` will block the first time the program asks it something.

### Running a program

Connect the emulator to a PTY: program output goes into `Write`, and whatever
comes out of `Read` goes back to the program. This example uses
[`creack/pty`](https://github.com/creack/pty):

```go
cmd := exec.Command("ls", "-la")
ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 80, Rows: 24})
if err != nil {
	log.Fatal(err)
}
defer ptmx.Close()

term := vt.NewEmulator(80, 24)
defer term.Close()

go io.Copy(ptmx, term) // input and replies to the program
io.Copy(term, ptmx)    // program output, until it exits

fmt.Println(term.Render())
```

Use `vt.NewSafeEmulator` instead if you read the screen while output is still
coming in from another goroutine.

### Sending input

Input is encoded for the modes the program has turned on, then sent to it
through `Read`:

```go
term.SendKey(vt.KeyPressEvent{Code: vt.KeyUp})              // "\x1b[A"
term.SendKey(vt.KeyPressEvent{Code: 'c', Mod: vt.ModCtrl})  // "\x03"
term.SendText("hello")
term.Paste("one\ntwo") // bracketed if the program enabled bracketed paste
term.SendMouse(vt.MouseClick{X: 10, Y: 2, Button: vt.MouseLeft})
```

Mouse events are only sent when the program has enabled mouse tracking.

### Callbacks

```go
term.SetCallbacks(vt.Callbacks{
	Title:     func(title string) { fmt.Println("title:", title) },
	Bell:      func() { fmt.Println("ding") },
	AltScreen: func(on bool) { fmt.Println("alt screen:", on) },
})
```

See the [docs](https://pkg.go.dev/github.com/charmbracelet/x/vt) for everything
else: resizing, scrollback, colors, damage tracking, and custom sequence
handlers.

## Feedback

We'd love to hear your thoughts on this project. Feel free to drop us a note!

- [Twitter](https://twitter.com/charmcli)
- [The Fediverse](https://mastodon.social/@charmcli)
- [Discord](https://charm.sh/chat)

## License

See [LICENSE](./LICENSE).

---

Part of [Charm](https://charm.sh).

<a href="https://charm.sh/"><img alt="The Charm logo" src="https://stuff.charm.sh/charm-badge.jpg" width="400"></a>

Charm热爱开源 • Charm loves open source • نحنُ نحب المصادر المفتوحة
