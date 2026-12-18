# The Кошка preview GIF.
# CI records it on every push to main (see .github/workflows/gifs.yml), and
# `just gif` records it locally, with vhs (https://github.com/charmbracelet/vhs).

Output koshka.gif

Require koshka

Set Shell "bash"
Set FontSize 16
Set Width 1600
Set Height 900
Set Padding 20
Set TypingSpeed 75ms
Set Theme "Catppuccin Mocha"

Hide
Type "export PS1='❯ ' && clear"
Enter
Show

# Wake the cat up.
Type "koshka"
Sleep 400ms
Enter
Sleep 2.5s

# Wander through the litter, one cat-alog at a time.
Tab
Sleep 1.5s
Right
Sleep 1s
Tab
Sleep 1.5s
Tab
Sleep 1.5s
Tab
Sleep 1.5s
Tab
Sleep 2s

# Search every cat-alog at once.
Ctrl+F
Sleep 500ms
Type "1935"
Sleep 2.5s
Enter
Sleep 1s
Tab
Sleep 1.5s
Tab
Sleep 1.5s
Tab
Sleep 1.5s
Tab
Sleep 1.5s
Tab
Sleep 1.5s

# Peek at every key the cat knows.
Type "?"
Sleep 2.5s
Type "?"
Sleep 500ms

# Clear the search, and let the cat nap.
Escape
Sleep 1.5s
Type "q"
Sleep 1s
