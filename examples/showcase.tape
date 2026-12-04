# Generates the README GIF: btop running in the Bubble Tea example's embedded
# terminal. Run from the examples directory: vhs showcase.tape
Output showcase.gif

Set Shell "bash"
Set FontSize 16
Set Width 1200
Set Height 720
Set Padding 20
Set Margin 30
Set MarginFill "#6B50FF"
Set BorderRadius 10
Set TypingSpeed 0

Hide
Type "go build -o /tmp/cvt-bubbletea ./bubbletea && btop --default-config > /tmp/cvt-btop.conf && clear && /tmp/cvt-bubbletea" Enter
Sleep 4s
Type "btop -c /tmp/cvt-btop.conf -u 500" Enter
Sleep 3s
Show

Sleep 8s

Hide
Type "q"
Type "exit" Enter
Sleep 500ms
