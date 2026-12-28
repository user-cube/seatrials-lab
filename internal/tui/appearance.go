package tui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func appearancePath() (string, error) {
	dir := os.Getenv("SEATRIALS_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".seatrials")
	}
	return filepath.Join(dir, "appearance.json"), nil
}

func loadAppearance(path string) (appearance, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return terminalTheme, nil
	}
	if err != nil {
		return "", err
	}
	var saved struct {
		Theme appearance `json:"theme"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		return "", fmt.Errorf("read appearance: %w", err)
	}
	if !saved.Theme.valid() {
		return "", fmt.Errorf("unknown appearance %q in %s", saved.Theme, path)
	}
	return saved.Theme, nil
}

func saveAppearance(path string, theme appearance) error {
	if !theme.valid() {
		return fmt.Errorf("unknown appearance %q", theme)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(struct {
		Theme appearance `json:"theme"`
	}{theme}, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".appearance-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(append(raw, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Each program owns its palette. No global styles or terminal default colours
// change, so plain CLI output and an ExecProcess SSH shell stay untouched.
type appearanceModel struct {
	inner         tea.Model
	theme, saved  appearance
	path          string
	width, height int
	choosing      bool
	terminalDark  bool
	selected      int
	err           error
}

func runProgram(inner tea.Model, options ...tea.ProgramOption) (tea.Model, error) {
	p, err := themedProgram(inner, options...)
	if err != nil {
		return nil, err
	}
	end, err := p.Run()
	if result, ok := end.(appearanceModel); ok {
		return result.inner, err
	}
	return end, err
}

func themedProgram(inner tea.Model, options ...tea.ProgramOption) (*tea.Program, error) {
	path, err := appearancePath()
	if err != nil {
		return nil, err
	}
	// The colours are not worth an error: a file that the tool can not read, or
	// with a theme that it does not know, gives the terminal's own colours.
	theme, err := loadAppearance(path)
	if err != nil {
		theme = terminalTheme
	}
	m := appearanceModel{inner: inner, theme: theme, saved: theme, path: path}
	if home, ok := inner.(homeModel); ok {
		m.terminalDark = home.dark
	}
	if pick, ok := inner.(pickModel); ok {
		m.terminalDark = pick.dark
	}
	if open, ok := inner.(openModel); ok {
		m.terminalDark = open.dark
	}
	m.syncTheme()
	return tea.NewProgram(m, options...), nil
}

func (m *appearanceModel) syncTheme() {
	style, dark := "dark", m.theme.dark(m.terminalDark)
	if !dark {
		style = "light"
	}
	switch inner := m.inner.(type) {
	case homeModel:
		inner.appearance = m.theme
		inner.dark = dark
		inner.layout()
		m.inner = inner
	case pickModel:
		inner.appearance, inner.dark = m.theme, dark
		inner.layout()
		m.inner = inner
	case model:
		inner.appearance = m.theme
		if m.theme != terminalTheme {
			inner.style = style
		}
		m.inner = inner
	case openModel:
		inner.appearance, inner.dark = m.theme, dark
		inner.layout()
		m.inner = inner
	case examModel:
		inner.appearance = m.theme
		if m.theme != terminalTheme {
			inner.style = style
		}
		m.inner = inner
	case resultsModel:
		inner.appearance = m.theme
		if m.theme != terminalTheme {
			inner.style = style
		}
		m.inner = inner
	}
}

func (m appearanceModel) Init() tea.Cmd { return m.inner.Init() }

func (m appearanceModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if m.choosing {
			switch key.String() {
			case "ctrl+c":
				var cmd tea.Cmd
				m.inner, cmd = m.inner.Update(msg)
				return m, cmd
			case "esc", "q", "t":
				m.theme, m.choosing, m.err = m.saved, false, nil
			case "enter":
				if err := saveAppearance(m.path, m.theme); err != nil {
					m.err = err
				} else {
					m.saved, m.choosing, m.err = m.theme, false, nil
				}
			case "up", "k", "left":
				m.selected = (m.selected + len(themes) - 1) % len(themes)
				m.theme = themes[m.selected].id
			case "down", "j", "right":
				m.selected = (m.selected + 1) % len(themes)
				m.theme = themes[m.selected].id
			case "1", "2", "3", "4", "5", "6", "7", "8", "9":
				m.selected = int(key.String()[0] - '1')
				m.theme = themes[m.selected].id
			}
			m.syncTheme()
			return m, nil
		}
		if _, home := m.inner.(homeModel); home && key.String() == "t" {
			m.choosing = true
			for i, t := range themes {
				if t.id == m.theme {
					m.selected = i
				}
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.inner, cmd = m.inner.Update(msg)
	return m, cmd
}

func (m appearanceModel) View() tea.View {
	v := m.inner.View()
	if m.choosing {
		v.Content = m.pickerView()
	}
	colours := m.theme.colours()
	if colours.id == terminalTheme || v.Content == "" {
		return v
	}
	v.Content = themeColours(v.Content, colours.palette)
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(colours.fg)).Background(lipgloss.Color(colours.bg))
	if m.width > 0 {
		style = style.Width(m.width)
	}
	if v.AltScreen && m.width > 0 && m.height > 0 {
		style = style.Width(m.width).Height(m.height)
	}
	v.Content = paint(style, v.Content)
	return v
}

// A dedicated screen separates choosing a preview from saving a preference.
// The selected theme and both keys always show, also in a small terminal, where
// the list scrolls.
func (m appearanceModel) pickerView() string {
	width, height := max(1, m.width), max(1, m.height)
	contentWidth := min(width, 70)
	margin := max(0, (width-contentWidth)/2)
	current, saved := m.theme.colours(), m.saved.colours()
	var rows []string
	for i, t := range themes {
		mark := "○"
		if t.id == current.id {
			mark = "▶"
		}
		text := fmt.Sprintf("%s %d %s", mark, i+1, t.label)
		if t.id == saved.id {
			text += " · saved"
		}
		if t.id == current.id {
			surface := selectionSurface(m.theme, m.theme.dark(m.terminalDark))
			text = paint(surface.Bold(true).Width(contentWidth), ansi.Truncate(text, contentWidth, "…"))
		}
		rows = append(rows, text)
	}
	status := "Saved: " + saved.label
	if current.id != saved.id {
		status = "Preview — Enter to save"
	}
	help := []string{"↑↓ / 1–9 choose", "Enter save · Esc cancel"}
	if width >= 65 {
		help = []string{"↑↓ choose   1–9 preview   Enter save   Esc cancel"}
	}
	top, below := []string{bold.Render("Appearance / Theme")}, []string(nil)
	roomy := height >= len(rows)+12 && width >= 45
	if brandSpace(width, height) > 0 {
		mark := brandMark()
		top = []string{mark[0] + "  " + top[0], mark[1] + "  " + faint.Render("Choose a background. All the screen changes with it.")}
	}
	if roomy {
		top = append(top, "")
		below = []string{"", cyan.Bold(true).Render("PREVIEW · " + current.label), current.description,
			green.Render("✓ Passed") + "   " + yellow.Render("! Warning") + "   " + red.Render("✗ Failed"), ""}
	}
	if m.err != nil {
		status = "Could not save"
		if roomy {
			below = append(below, red.Render("Could not save: "+m.err.Error()))
		} else {
			help[0] = "Enter retry · Esc cancel"
		}
	}
	// The footer never scrolls.
	space := max(1, height-len(top)-len(below)-1-len(help))
	if len(rows) > space {
		from := min(max(0, m.selected-space/2), len(rows)-space)
		rows = rows[from : from+space]
	}
	lines := append(append(top, rows...), below...)
	for len(lines) < height-1-len(help) {
		lines = append(lines, "")
	}
	lines = append(lines, faint.Render(status))
	lines = append(lines, help...)
	for i, line := range lines {
		lines[i] = strings.Repeat(" ", margin) + ansi.Truncate(line, contentWidth, "…")
	}
	return strings.Join(lines, "\n")
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// Translate only ANSI palette colours, never RGB/indexed colours from code
// highlighting. Fixed themes must not depend on the terminal's custom palette.
func themeColours(text string, palette [8]string) string {
	return sgr.ReplaceAllStringFunc(text, func(code string) string {
		parts := strings.Split(code[2:len(code)-1], ";")
		for i := 0; i < len(parts); i++ {
			n, _ := strconv.Atoi(parts[i])
			if n == 38 || n == 48 || n == 58 {
				i += colourParts(parts[i:])
				continue
			}
			index := n - 30
			if n >= 90 && n <= 97 {
				index = n - 90
			}
			if index >= 0 && index < 8 {
				colour := lipgloss.Color(palette[index])
				r, g, b, _ := colour.RGBA()
				parts[i] = fmt.Sprintf("38;2;%d;%d;%d", r>>8, g>>8, b>>8)
			}
		}
		return "\x1b[" + strings.Join(parts, ";") + "m"
	})
}
