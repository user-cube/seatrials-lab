package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m homeModel) accent(id string) lipgloss.Style {
	return themedAccent(id, m.appearance, m.dark)
}

// themedAccent is the colour of an exam. A light background gets the darker
// ones: in the terminal theme, dark says what the terminal has.
func themedAccent(id string, theme appearance, dark bool) lipgloss.Style {
	if !theme.dark(dark) {
		colours := map[string]string{"cka": "#1759a6", "ckad": "#087658", "cks": "#7541b5", "ckne": "#a32c70", "ica": "#465db0", "cnpe": "#69549d", "lfcs": "#47607f"}
		if c, ok := colours[id]; ok {
			return lipgloss.NewStyle().Foreground(lipgloss.Color(c))
		}
	}
	return examAccent(id)
}

// paint renders text on a surface. Styled text inside it ends with a reset, which
// also ends the surface, so each reset is followed by its colours again.
func paint(surface lipgloss.Style, text string) string {
	fg, bg := rgb(38, surface.GetForeground()), rgb(48, surface.GetBackground())
	text = sgr.ReplaceAllStringFunc(text, func(code string) string {
		parts := strings.Split(code[2:len(code)-1], ";")
		for i := 0; i < len(parts); i++ {
			switch parts[i] {
			case "38", "48", "58":
				i += colourParts(parts[i:])
			case "", "0":
				parts[i] = "0;" + fg + ";" + bg
			case "39":
				parts[i] = fg
			case "49":
				parts[i] = bg
			}
		}
		return "\x1b[" + strings.Join(parts, ";") + "m"
	})
	return surface.Render(text)
}

func rgb(kind int, c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("%d;2;%d;%d;%d", kind, r>>8, g>>8, b>>8)
}

// colourParts is the number of parts that follow a 38, 48 or 58.
func colourParts(parts []string) int {
	if len(parts) > 1 && parts[1] == "2" {
		return 4
	}
	return 2
}

// Certification accents match the website's exam-colours.ts. Status colours
// stay separate: an exam's identity is not a success or failure indication.
func examAccent(id string) lipgloss.Style {
	colours := map[string]string{
		"cka": "#429fff", "ckad": "#20cbb0", "cks": "#ae8aff",
		"ckne": "#f277b6", "ica": "#7895e8", "cnpe": "#c3b6f2", "lfcs": "#a8bdce",
	}
	colour, ok := colours[id]
	if !ok {
		return cyan
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(colour))
}
