# Examples

### Snapshot

The `snapshot` example runs a command in a virtual terminal and prints what its
screen looks like once it exits.

```sh
go run ./snapshot ls -la --color=always
```

<a href="./snapshot/main.go">
  Code
</a>

### Bubble Tea

The `bubbletea` example runs your shell inside a
[Bubble Tea](https://github.com/charmbracelet/bubbletea) program. Type `exit` to
quit.

<a href="./bubbletea/main.go">
  Code
</a>

### Panes

The `panes` example runs `htop` and your shell side by side, each in its own
virtual terminal. Above each pane is its size and whether the program switched
to the alternate screen. Press `ctrl+o` to move focus between panes.

```sh
go run ./panes
```

<a href="./panes/main.go">
  Code
</a>

The README GIF is this example. Record it again with `vhs showcase.tape`.
