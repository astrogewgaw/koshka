# The Кошка theming GIF: every coat the cat owns.
# CI records it on every push to main (see .github/workflows/gifs.yml), and
# `just gif` records it locally, with vhs (https://github.com/charmbracelet/vhs).

Output coats.gif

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

# Open the closet.
Type "koshka coats"
Sleep 400ms
Enter
Sleep 3.5s

# Wake the cat up, on the Pulsars tab.
Type "koshka"
Sleep 400ms
Enter
Sleep 2.5s
Tab
Sleep 1.5s

# Try on every coat, and end up back in the first.
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 1.5s
Ctrl+T
Sleep 2s

# And nap.
Type "q"
Sleep 1s
