# Animated hero: type the command, the starfield splash plays, then the
# skills picker appears. Rendered with vhs and optimized by
# scripts/render-demo.sh.

Output hero.gif

Require billskills

Set Shell bash
Set FontFamily "JetBrainsMono Nerd Font"
Set FontSize 19
Set Columns 100
Set Rows 26
Set Padding 0
Set Margin 0
Set Framerate 30
Set PlaybackSpeed 1
Set TypingSpeed 30ms
Set WaitTimeout 10s
Set Theme {"name": "billskills", "background": "#0B0D1E", "foreground": "#E5E7EB", "cursor": "#A78BFA", "selection": "#2A2456", "black": "#3A3A5C", "red": "#F87171", "green": "#34D399", "yellow": "#FFD6A5", "blue": "#A5C8FF", "magenta": "#C084FC", "cyan": "#A78BFA", "white": "#E5E7EB", "brightBlack": "#5B4C8A", "brightRed": "#FB9AA6", "brightGreen": "#6EE7B7", "brightYellow": "#FFD6A5", "brightBlue": "#A5C8FF", "brightMagenta": "#F9A8D4", "brightCyan": "#A5B4FC", "brightWhite": "#FFFFFF"}

Type "billskills"
Enter
Wait+ Screen /Select skills/
Sleep 700ms
