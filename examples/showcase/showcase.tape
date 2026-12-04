# Generates the README GIF. Run from the examples directory:
#   vhs showcase/showcase.tape
Output showcase/showcase.gif

Set Shell "bash"
Set FontSize 16
Set Width 1200
Set Height 720
Set Padding 20
Set TypingSpeed 0

Hide
Type "go build -o /tmp/cvt-showcase ./showcase && btop --default-config > /tmp/cvt-btop.conf && clear && /tmp/cvt-showcase btop -c /tmp/cvt-btop.conf -u 500" Enter
Sleep 5s
Show

Sleep 8s

Hide
Type "q"
Sleep 500ms
