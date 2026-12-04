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

The README GIF is this example running `btop`. Record it again with
`vhs showcase.tape`.
