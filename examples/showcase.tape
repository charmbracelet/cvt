# Generates the README GIF from the panes example: htop and a shell, each in
# its own cvt terminal. Run from the examples directory: vhs showcase.tape
Output showcase.gif

Set Shell "bash"
Set FontSize 14
Set Width 1200
Set Height 720
Set Padding 20
Set Margin 30
Set MarginFill "#6B50FF"
Set BorderRadius 10
Set TypingSpeed 60ms

Hide
Type "go build -o /tmp/cvt-panes ./panes && clear && SHELL=/bin/sh PS1='$ ' /tmp/cvt-panes" Enter
Sleep 4s
Show

Sleep 1s
Type "ls --color" Enter
Sleep 1.5s
Type "printf '\e[1;35mhello\e[m from \e[4mcvt\e[m\n'" Enter
Sleep 2s

Ctrl+O
Sleep 1s
Type "t"
Sleep 2s
Down 4
Sleep 1.5s
Type "t"
Sleep 1.5s

Ctrl+O
Sleep 500ms
Type "clear" Enter
Sleep 1s
Type "vi" Enter
Sleep 2s
Type ":q" Enter
Sleep 2s

Hide
Type "exit" Enter
Ctrl+O
Type "q"
Sleep 1s
