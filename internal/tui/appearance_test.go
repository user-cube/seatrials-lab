package tui

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func themeIDs() (ids []appearance) {
	for _, t := range themes {
		ids = append(ids, t.id)
	}
	return ids
}

// Every colour of a theme can be read on its background, and on the selected row.
func TestThemeContrast(t *testing.T) {
	light := func(colour string) float64 {
		r, g, b, _ := lipgloss.Color(colour).RGBA()
		channel := func(v uint32) float64 {
			c := float64(v>>8) / 255
			if c <= 0.04045 {
				return c / 12.92
			}
			return math.Pow((c+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
	}
	contrast := func(a, b string) float64 {
		x, y := light(a), light(b)
		return (max(x, y) + 0.05) / (min(x, y) + 0.05)
	}
	if len(themes) > 9 {
		t.Error("each theme needs a number key")
	}
	for _, x := range themes[1:] {
		for name, on := range map[string]string{"background": x.bg, "selected row": x.surface} {
			if got := contrast(x.fg, on); got < 7 {
				t.Errorf("%s: text on the %s has a contrast of %.1f", x.id, name, got)
			}
			for i, colour := range x.palette[1:7] {
				if got := contrast(colour, on); got < 4.5 {
					t.Errorf("%s: colour %d on the %s has a contrast of %.1f", x.id, i+1, name, got)
				}
			}
			for _, exam := range []string{"cka", "ckad", "cks", "ckne", "ica", "cnpe", "lfcs"} {
				r, g, b, _ := themedAccent(exam, x.id, true).GetForeground().RGBA()
				// These are bold names, so they need less.
				if got := contrast(fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8), on); got < 3 {
					t.Errorf("%s: %s on the %s has a contrast of %.1f", x.id, exam, name, got)
				}
			}
		}
	}
}

func TestAppearancePersistence(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SEATRIALS_HOME", dir)
	path, err := appearancePath()
	if err != nil || path != filepath.Join(dir, "appearance.json") {
		t.Fatalf("path = %q, err = %v", path, err)
	}
	if theme, err := loadAppearance(path); err != nil || theme != terminalTheme {
		t.Fatalf("missing file: %q, %v", theme, err)
	}
	for _, theme := range themeIDs() {
		if err := saveAppearance(path, theme); err != nil {
			t.Fatal(err)
		}
		if got, err := loadAppearance(path); err != nil || got != theme {
			t.Fatalf("reload %s: %q, %v", theme, got, err)
		}
	}
	if err := saveAppearance(path, "invalid"); err == nil {
		t.Fatal("saved an invalid theme")
	}
	for _, raw := range []string{`{`, `{"theme":"invalid"}`} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadAppearance(path); err == nil {
			t.Fatal("accepted invalid settings")
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatal("temporary files left behind", entries)
	}
}

// A file from another version, or one that somebody changed by hand, must not
// stop the tool.
func TestAppearanceFileThatDoesNotWork(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SEATRIALS_HOME", dir)
	for _, raw := range []string{"", "{", `{"theme":"green"}`} {
		if err := os.WriteFile(filepath.Join(dir, "appearance.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := themedProgram(newHome(nil, nil, &state.State{}, nil)); err != nil {
			t.Errorf("%q: %v", raw, err)
		}
	}
}

// Text with a style ends with a reset. Every cell after it keeps the surface.
func TestThemeCoversTheWholeScreen(t *testing.T) {
	e := &task.Exam{ID: "cka", Name: "CKA", Title: "Kubernetes Administrator", Domains: map[string]int{"Storage": 100}}
	all := []*task.Task{{ID: "disk", Title: "Repair a disk", Exam: e, Domain: "Storage", Minutes: 5}}
	st := &state.State{Tutorial: true}
	for _, theme := range themeIDs()[1:] {
		for name, inner := range map[string]tea.Model{"home": newHome([]*task.Exam{e}, all, st, nil), "pick": newPick(all, st), "open": newOpenModel(state.Open{Masters: 1}, 32)} {
			m := appearanceModel{inner: inner, theme: theme, saved: theme, width: 124, height: 30}
			m.syncTheme()
			m.inner, _ = m.inner.Update(tea.WindowSizeMsg{Width: 124, Height: 30})
			for _, choosing := range []bool{false, true} {
				m.choosing = choosing
				if text := uncovered(m.View().Content); text != "" {
					t.Errorf("%s %s: no background under %q", theme, name, text)
				}
			}
		}
	}
	// The selected row too, on the terminal's own background.
	if text := uncovered(paint(selectionSurface(terminalTheme, true).Width(30), bold.Render("CKA")+"  "+faint.Render("0/33 solved")+" end")); text != "" {
		t.Errorf("selected row: no background under %q", text)
	}
}

// uncovered is the first text without a background of its own.
func uncovered(content string) string {
	covered := false
	for content != "" {
		at := sgr.FindStringIndex(content)
		text := content
		if at != nil {
			text = content[:at[0]]
		}
		if text = strings.Trim(text, "\n"); text != "" && !covered {
			return text
		}
		if at == nil {
			return ""
		}
		parts := strings.Split(content[at[0]+2:at[1]-1], ";")
		for i := 0; i < len(parts); i++ {
			switch parts[i] {
			case "", "0", "49":
				covered = false
			case "38", "58":
				i += colourParts(parts[i:])
			case "48":
				covered = true
				i += colourParts(parts[i:])
			}
		}
		content = content[at[1]:]
	}
	return ""
}

func TestAccentsOnALightTerminal(t *testing.T) {
	colour := func(theme appearance, dark bool) string { return themedAccent("lfcs", theme, dark).Render("x") }
	if colour(terminalTheme, false) != colour("white", false) || colour(terminalTheme, true) != colour("black", true) {
		t.Fatal("the accents do not follow the background of the terminal")
	}
}

func TestAppearancePicker(t *testing.T) {
	e := &task.Exam{ID: "cka", Name: "CKA", Title: "Kubernetes Administrator"}
	home := newHome([]*task.Exam{e}, nil, &state.State{Tutorial: true}, nil)
	home.dark = true
	m := appearanceModel{inner: home, theme: terminalTheme, saved: terminalTheme, terminalDark: true,
		path: filepath.Join(t.TempDir(), "settings", "appearance.json")}
	update := func(msg tea.Msg) {
		t.Helper()
		next, _ := m.Update(msg)
		m = next.(appearanceModel)
	}
	press := func(code rune) { update(tea.KeyPressMsg{Code: code}) }
	update(tea.WindowSizeMsg{Width: 120, Height: 30})
	selected := m.inner.(homeModel).selected
	press('t')
	if !m.choosing || !strings.Contains(ansi.Strip(m.View().Content), "Appearance") {
		t.Fatal("picker did not open")
	}
	press(tea.KeyDown)
	if m.theme != "black" || m.saved != terminalTheme {
		t.Fatal("preview saved prematurely")
	}
	if _, err := os.Stat(m.path); !os.IsNotExist(err) {
		t.Fatal("preview wrote settings")
	}
	press(tea.KeyDown)
	if m.inner.(homeModel).dark {
		t.Fatal("white theme still uses dark surfaces")
	}
	for _, want := range []string{"▶ 3 White", "1 Terminal · saved", "Preview — Enter to save", "PREVIEW · White", "Enter save", "Esc cancel"} {
		if !strings.Contains(ansi.Strip(m.View().Content), want) {
			t.Errorf("picker is missing %q", want)
		}
	}
	press(tea.KeyEscape)
	if m.choosing || m.theme != terminalTheme || !m.inner.(homeModel).dark {
		t.Fatal("cancel did not restore terminal theme")
	}
	press('t')
	press(tea.KeyUp)
	if m.theme != themes[len(themes)-1].id {
		t.Fatal("theme navigation does not wrap")
	}
	press('4')
	press(tea.KeyEnter)
	if m.choosing || m.saved != "blue" {
		t.Fatal("theme did not save")
	}
	if got, err := loadAppearance(m.path); err != nil || got != "blue" {
		t.Fatalf("saved theme: %q, %v", got, err)
	}
	if m.inner.(homeModel).chosen || m.inner.(homeModel).selected != selected {
		t.Fatal("picker changed the home selection")
	}

	// A failed save stays open and reports the failure without losing preview.
	m.path = filepath.Join(m.path, "impossible.json")
	press('t')
	press(tea.KeyDown)
	press(tea.KeyEnter)
	if !m.choosing || m.err == nil || !strings.Contains(ansi.Strip(m.View().Content), "Could not save") {
		t.Fatal("save failure was hidden")
	}
	press(tea.KeyEscape)
	if m.theme != "blue" {
		t.Fatal("failed save changed the saved preference")
	}
	press('t')
	press('2')
	if m.theme != "black" || m.selected != 1 {
		t.Fatal("number keys do not preview the labelled theme")
	}
	press(tea.KeyEscape)
}

func TestAppearanceRendering(t *testing.T) {
	e := &task.Exam{ID: "cka", Name: "CKA", Title: "Kubernetes Administrator"}
	for _, size := range [][2]int{{24, 8}, {40, 8}, {80, 24}, {120, 30}} {
		for _, theme := range themeIDs() {
			home := newHome([]*task.Exam{e}, nil, &state.State{Tutorial: true}, nil)
			updated, _ := home.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m := appearanceModel{inner: updated, theme: theme, saved: theme, width: size[0], height: size[1]}
			m.syncTheme()
			for _, choosing := range []bool{false, true} {
				m.choosing, m.selected = choosing, slices.Index(themeIDs(), theme)
				view := m.View()
				if view.BackgroundColor != nil || view.ForegroundColor != nil {
					t.Fatal("theme must not change terminal defaults")
				}
				out := ansi.Strip(view.Content)
				if choosing {
					want := []string{"▶", theme.colours().label, "Enter save", "Esc cancel"}
					if size[1] >= 24 {
						for i, x := range themes {
							want = append(want, fmt.Sprintf("%d %s", i+1, x.label))
						}
					}
					for _, want := range want {
						if !strings.Contains(out, want) {
							t.Errorf("%s %v: picker is missing %q", theme, size, want)
						}
					}
					if strings.Contains(out, "SESSION PREVIEW") {
						t.Fatal("home content competes with the theme picker")
					}
				}
				if lipgloss.Height(out) != size[1] {
					t.Errorf("%s %v: wrong height", theme, size)
				}
				for _, line := range strings.Split(out, "\n") {
					if lipgloss.Width(line) > size[0] {
						t.Errorf("%s %v: line overflows: %q", theme, size, line)
					}
				}
			}
		}
	}
	// Preserve nested RGB and indexed colours; translate the following ANSI cyan.
	input := "\x1b[38;2;30;31;32mRGB\x1b[0m\x1b[48;5;30mindexed\x1b[0m\x1b[36mcyan\x1b[0m"
	out := themeColours(input, themes[2].palette)
	if !strings.Contains(out, "\x1b[38;2;30;31;32mRGB") || !strings.Contains(out, "\x1b[48;5;30mindexed") || strings.Contains(out, "\x1b[36m") {
		t.Fatalf("colour translation damaged escape sequences: %q", out)
	}
}
