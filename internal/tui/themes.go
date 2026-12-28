package tui

import "charm.land/lipgloss/v2"

type appearance string

const terminalTheme appearance = "terminal"

// theme has the colours of one background. The palette replaces the terminal's
// own 8 colours: black, red, green, yellow, blue, magenta, cyan and white. The
// surface is the background of the selected row.
type theme struct {
	id                 appearance
	label, description string
	light              bool
	bg, fg, surface    string
	palette            [8]string
}

// themes are in the order of the picker, where each one has a number key. So
// there can be 9 of them. The first one keeps the terminal's own colours.
var themes = []theme{
	{id: terminalTheme, label: "Terminal", description: "Keep your terminal's own background and colours."},
	{id: "black", label: "Black", description: "Black background, light text.",
		bg: "#000000", fg: "#f4f9ff", surface: "#20242b", palette: brandDark},
	{id: "white", label: "White", description: "White background, dark text.", light: true,
		bg: "#ffffff", fg: "#0b2345", surface: "#eaf4fd",
		palette: [8]string{"#0b2345", "#b91c36", "#087658", "#875700", "#1759a6", "#7541b5", "#086b89", "#ffffff"}},
	{id: "blue", label: "Sea Trials blue", description: "Sea Trials navy background, light text.",
		bg: "#0c1a30", fg: "#f4f9ff", surface: "#162a4a", palette: brandDark},
	{id: "dracula", label: "Dracula", description: "Dark grey background, bright colours.",
		bg: "#282a36", fg: "#f8f8f2", surface: "#383a4c",
		palette: [8]string{"#21222c", "#ff8585", "#50fa7b", "#f1fa8c", "#bd93f9", "#ff79c6", "#8be9fd", "#f8f8f2"}},
	{id: "nord", label: "Nord", description: "Blue-grey background, soft colours.",
		bg: "#2e3440", fg: "#eceff4", surface: "#3b4252",
		palette: [8]string{"#242933", "#eb9aa2", "#a3be8c", "#ebcb8b", "#94b8dc", "#cfacca", "#88c0d0", "#eceff4"}},
	{id: "gruvbox", label: "Gruvbox", description: "Warm dark background, earth colours.",
		bg: "#282828", fg: "#ebdbb2", surface: "#3c3836",
		palette: [8]string{"#1d2021", "#ff8272", "#b8bb26", "#fabd2f", "#8fb3a6", "#dd98ab", "#8ec07c", "#ebdbb2"}},
	{id: "catppuccin", label: "Catppuccin", description: "Dark violet background, pastel colours.",
		bg: "#1e1e2e", fg: "#cdd6f4", surface: "#313244",
		palette: [8]string{"#181825", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#cba6f7", "#94e2d5", "#cdd6f4"}},
	{id: "solarized-light", label: "Solarized Light", description: "Cream background, dark text.", light: true,
		bg: "#fdf6e3", fg: "#073642", surface: "#eee8d5",
		palette: [8]string{"#073642", "#ad1f1d", "#4e5f00", "#735600", "#17588c", "#96256a", "#17605b", "#fdf6e3"}},
}

var brandDark = [8]string{"#18263b", "#ff7d8a", "#4fd1ae", "#ffd166", "#78b5ff", "#c3a1ff", "#8fd3ff", "#f4f9ff"}

// colours are the ones of the theme, or of the terminal when it is not known.
func (a appearance) colours() theme {
	for _, t := range themes {
		if t.id == a {
			return t
		}
	}
	return themes[0]
}

func (a appearance) valid() bool { return a.colours().id == a }

// dark says if the background is dark. Only the terminal knows its own.
func (a appearance) dark(terminal bool) bool {
	if t := a.colours(); t.id != terminalTheme {
		return !t.light
	}
	return terminal
}

// selectionSurface is the background of the selected row. The rest of the
// screen keeps the one of the theme.
func selectionSurface(a appearance, dark bool) lipgloss.Style {
	t := a.colours()
	if t.id == terminalTheme {
		t = appearance("white").colours()
		if dark {
			t = appearance("blue").colours()
		}
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(t.surface)).Foreground(lipgloss.Color(t.fg))
}
