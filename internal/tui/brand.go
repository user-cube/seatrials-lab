package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// brandMark recreates the website's three containers using ordinary terminal
// cells: teal above coral and yellow. No image protocol or special font needed.
// Keep the website's brand colours independent of certification/status colours.
func brandMark() [2]string {
	block := func(colour string) string {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(colour)).Render("███")
	}
	return [2]string{
		"  " + block("#14b89c") + "  ",
		block("#ff5a4f") + " " + block("#ffbd2e"),
	}
}

// brandSpace is the width that the mark takes from the header of a screen. It
// is 0 in a small terminal, where the text needs all of it.
func brandSpace(width, height int) int {
	if width < 60 || height < 15 {
		return 0
	}
	return lipgloss.Width(brandMark()[1]) + 2
}

// branded puts the mark at the left of the first two lines of a header, so it
// takes no lines from the screen. The lines have no margin yet, and they have
// the space of the terminal without the one of brandSpace.
func branded(width, height int, lines ...string) string {
	space, mark := brandSpace(width, height), brandMark()
	for i, line := range lines {
		before := strings.Repeat(" ", space)
		if space > 0 && i < len(mark) {
			before = mark[i] + "  "
		}
		lines[i] = ansi.Truncate("  "+before+line, max(1, width), "…")
	}
	return strings.Join(lines, "\n")
}
