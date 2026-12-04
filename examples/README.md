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

### Showcase

The `showcase` example runs `btop` (or any command you pass) in a terminal
framed by a rounded border, the one in the README GIF. Press `q` to quit btop.

```sh
go run ./showcase htop
```

<a href="./showcase/main.go">
  Code
</a>
