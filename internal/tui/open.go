package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
)

// openModel is the form of the open lab: five lines, the tools when the user
// chooses their own, and what it all costs.
type openModel struct {
	open state.Open
	host int
	line int
	// set is the place in toolChoices, and tool the selected one of lab.Tools.
	set, tool  int
	chosen     bool
	width      int
	height     int
	appearance appearance
	dark       bool
	body       viewport.Model
}

// The lines of the form.
const (
	lineMasters = iota
	lineWorkers
	lineCluster
	lineVersion
	lineTools
	lineOwn // the tools, in columns
)

const toolColumns = 3

// toolChoices are none, the sets of the exams, and the own choice of the user.
func toolChoices() []string {
	names := []string{"none"}
	for _, s := range lab.Toolsets {
		names = append(names, strings.ToUpper(strings.Join(s.Exams, ", ")))
	}
	return append(names, "my own")
}

func newOpenModel(first state.Open, host int) openModel {
	first.Version = first.Minor()
	m := openModel{open: first, host: host, body: viewport.New()}
	if first.Tools != "" {
		m.set = len(lab.Toolsets) + 1
		if i := slices.IndexFunc(lab.Toolsets, func(s lab.Toolset) bool { return s.Tools == first.Tools }); i >= 0 {
			m.set = i + 1
		}
	}
	return m
}

func (m openModel) own() bool { return m.set == len(lab.Toolsets)+1 }

// OpenForm asks for the nodes of an open lab. The result is nil when the user
// closes it.
func OpenForm(ctx context.Context, first state.Open, host int) (*state.Open, error) {
	m := newOpenModel(first, host)
	m.dark = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	end, err := runProgram(m, tea.WithContext(ctx))
	if errors.Is(err, tea.ErrProgramKilled) {
		return nil, context.Canceled
	}
	if m, ok := end.(openModel); ok && m.chosen && err == nil {
		return &m.open, nil
	}
	return nil, err
}

func (m openModel) Init() tea.Cmd { return nil }

func (m openModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "pgdown", "pgup":
			if msg.String() == "pgdown" {
				m.body.SetYOffset(m.body.YOffset() + m.body.Height())
			} else {
				m.body.SetYOffset(m.body.YOffset() - m.body.Height())
			}
			return m, nil
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "enter":
			m.chosen = true
			return m, tea.Quit
		case "up", "k", "shift+tab":
			if m.line == lineOwn && m.tool >= m.columns() {
				m.tool -= m.columns()
			} else {
				m.line = max(0, m.line-1)
			}
		case "down", "j", "tab":
			switch {
			case m.line == lineOwn:
				if m.tool+m.columns() < len(lab.Tools) {
					m.tool += m.columns()
				}
			case m.line < lineTools || m.own():
				m.line++
			}
		case "left", "h", "-":
			m.change(-1)
		case "right", "l", "+":
			m.change(1)
		case "space":
			if m.line == lineOwn {
				m.toggle(lab.Tools[m.tool].ID)
			} else {
				m.change(1)
			}
		}
	}
	m.layout()
	return m, nil
}

func (m *openModel) change(by int) {
	switch m.line {
	case lineMasters:
		m.open.Masters = min(lab.MaxMasters, max(1, m.open.Masters+2*by))
	case lineWorkers:
		m.open.Workers = min(lab.MaxWorkers, max(0, m.open.Workers+by))
	case lineCluster:
		m.open.Empty, m.open.Tools, m.set = !m.open.Empty, "", 0
		m.open.Version = ""
		if !m.open.Empty {
			m.open.Version = lab.K8sMinor
		}
	case lineVersion:
		if !m.open.Empty {
			// The newest is the first, and the left goes to an older one.
			i := slices.Index(lab.Versions, m.open.Version) - by
			m.open.Version = lab.Versions[min(len(lab.Versions)-1, max(0, i))]
		}
	case lineTools:
		// The tools need a cluster.
		if m.open.Empty {
			return
		}
		n := len(toolChoices())
		m.set = (m.set + by + n) % n
		switch {
		case m.set == 0:
			m.open.Tools = ""
		case !m.own(): // the own choice starts with the tools that were there
			m.open.Tools = lab.Toolsets[m.set-1].Tools
		}
	case lineOwn:
		m.tool = min(len(lab.Tools)-1, max(0, m.tool+by))
	}
}

// toggle adds a tool with what it needs, or takes it away with what needs it.
func (m *openModel) toggle(id string) {
	ids := []string{id}
	has := false
	for _, t := range lab.ToolsOf(m.open.Tools) {
		has = has || t.ID == id
		if t.ID != id {
			ids = append(ids, t.ID)
		}
	}
	if has {
		ids = slices.DeleteFunc(ids[1:], func(other string) bool {
			return slices.ContainsFunc(lab.Tools, func(t lab.Tool) bool { return t.ID == other && t.Needs == id })
		})
	}
	m.open.Tools, _ = lab.ParseTools(strings.Join(ids, ","))
}

func (m openModel) formWidth() int {
	if m.width >= 110 && m.height >= 20 {
		return m.width - 43
	}
	return max(1, m.width)
}

func (m openModel) columns() int { return min(toolColumns, max(1, (m.formWidth()-4)/22)) }

func (m openModel) fieldHelp() string {
	switch m.line {
	case lineMasters:
		return "Choose 1, 3 or 5 control-plane nodes. More than one adds an API load balancer."
	case lineWorkers:
		return "Worker nodes run your workloads. Choose between 0 and 10."
	case lineCluster:
		return "Start with a working Kubernetes cluster, or clean machines for kubeadm practice."
	case lineVersion:
		return "Choose an older Kubernetes version to practise an upgrade."
	case lineTools:
		return "Choose an exam's toolset, none, or my own to select individual tools."
	default:
		return "Space selects a tool. Required dependencies are selected automatically."
	}
}

// indented wraps a text in the form, with the margin in each of its lines.
func (m openModel) indented(text string) string {
	return lipgloss.NewStyle().Width(max(1, m.formWidth()-2)).MarginLeft(2).Render(text)
}

func (m openModel) form() (string, int) {
	cluster, version, about := "ready to use", m.open.Version, lab.ToolNames(m.open.Tools)
	if m.open.Empty {
		cluster, version, about = "none, I create it", "none", "They need a cluster."
	}
	var lines []string
	selected := 0
	for i, row := range [][2]string{{"Masters", fmt.Sprint(m.open.Masters)}, {"Workers", fmt.Sprint(m.open.Workers)}, {"Cluster", cluster}, {"Version", version}, {"Tools", toolChoices()[m.set]}} {
		mark, value := "  ", "  "+row[1]
		if i == m.line {
			mark, value = cyan.Render("▌ "), cyan.Render("‹ ")+bold.Render(row[1])+cyan.Render(" ›")
		}
		text := fmt.Sprintf("  %s%-10s%s", mark, row[0], value)
		text = ansi.Truncate(text, m.formWidth(), "…")
		if i == m.line {
			selected = len(lines)
			text = paint(selectionSurface(m.appearance, m.dark).Width(m.formWidth()), text)
		}
		lines = append(lines, text)
	}
	if m.own() {
		lines = append(lines, "", bold.Render("  Select tools · Space to toggle"))
		if m.line == lineOwn {
			selected = len(lines) + m.tool/m.columns()
		}
		lines = append(lines, strings.Split(strings.TrimRight(m.ownTools(), "\n"), "\n")...)
	} else {
		lines = append(lines, strings.Split(m.indented(faint.Render(about)), "\n")...)
	}
	lines = append(lines, "", strings.TrimRight(m.indented(m.fieldHelp()), "\n"))
	if m.formWidth() == m.width {
		lines = append(lines, "", bold.Render("  Configuration summary"),
			strings.TrimRight(m.indented(openCost(&m.open, m.host)), "\n"),
			faint.Render("  Separate from your task labs."))
	}
	text := strings.Join(lines, "\n")
	clipped := strings.Split(text, "\n")
	for i, line := range clipped {
		clipped[i] = ansi.Truncate(line, m.formWidth(), "…")
	}
	return strings.Join(clipped, "\n"), selected
}

func (m *openModel) layout() {
	if m.width == 0 {
		return
	}
	text, selected := m.form()
	m.body.SetWidth(m.formWidth())
	m.body.SetHeight(max(1, m.height-6-seaGap(m.width, m.height)))
	m.body.SetContent(text)
	if selected < m.body.YOffset() {
		m.body.SetYOffset(selected)
	}
	if selected >= m.body.YOffset()+m.body.Height() {
		m.body.SetYOffset(selected - m.body.Height() + 1)
	}
}

func (m openModel) summary() string {
	cluster := "Kubernetes " + m.open.Version
	if m.open.Empty {
		cluster = "Clean machines · no Kubernetes"
	}
	workers, tools := "workers", lab.ToolNames(m.open.Tools)
	if m.open.Workers == 1 {
		workers = "worker"
	}
	if m.open.Tools == "" {
		tools = "none"
	}
	text := bold.Render("CONFIGURATION SUMMARY") + "\n\n" +
		fmt.Sprintf("%d control-plane · %d %s\n", m.open.Masters, m.open.Workers, workers) + cluster + "\n\n" +
		openCost(&m.open, m.host) + "\n\n" + bold.Render("Tools") + "\n" + tools + "\n\n" +
		faint.Render("Separate from your task labs.\nNo task and no timer.\n\nEnter submits this configuration;\nno machines change while editing.")
	return lipgloss.NewStyle().Width(38).Render(text)
}

func (m openModel) View() tea.View {
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	help := key("↑↓", "choose") + "   " + key("←→", "change")
	if m.line == lineOwn {
		help = key("↑↓←→", "choose") + "   " + key("space", "mark")
	}
	help += "   " + key("enter", "create") + "   " + key("q", "close")
	if m.width < 75 {
		help = key("←→", "change") + "  " + key("enter", "create") + "  " + key("q", "close")
	}
	if m.line == lineOwn && m.width < 75 {
		help = key("space", "mark") + "  " + key("enter", "create") + "  " + key("q", "close")
	}
	cut := func(s string) string { return ansi.Truncate(s, max(1, m.width), "…") }
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	body := m.body.View()
	if m.formWidth() < m.width {
		body = beside(body, m.summary(), m.body.Height())
	}
	status := fmt.Sprintf("  %d VMs · %d GB memory", len(lab.OpenNodes(&m.open)), lab.OpenMemory(&m.open))
	if lab.TooMuch(&m.open, m.host) {
		status = yellow.Render(status + " · This can be too much for your computer.")
	}
	if !m.body.AtBottom() {
		status += faint.Render(" · ↓ more below")
	}
	v := tea.NewView(branded(m.width, m.height, cyan.Bold(true).Render("Open lab")+faint.Render(" / Configure your environment"),
		faint.Render("↑↓ field · ←→ value · PgUp/PgDn scroll")) + "\n" + seaLine(m.width, m.height, cyan) + "\n" + strings.Repeat("\n", seaGap(m.width, m.height)) + body + "\n" + line + "\n" + cut(status) + "\n" + cut("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}

// ownTools draws the tools in columns, with a mark in the chosen ones.
func (m openModel) ownTools() string {
	var b strings.Builder
	chosen := lab.ToolsOf(m.open.Tools)
	for i, t := range lab.Tools {
		mark := "○ "
		if slices.ContainsFunc(chosen, func(c lab.Tool) bool { return c.ID == t.ID }) {
			mark = green.Render("● ")
		}
		pointer, name := "  ", fmt.Sprintf("%-16s", t.Name)
		if m.line == lineOwn && i == m.tool {
			pointer, name = cyan.Render("▌ "), bold.Render(name)
		}
		if i%m.columns() == 0 {
			b.WriteString("    ")
		}
		cell := pointer + mark + name
		if m.line == lineOwn && i == m.tool {
			cell = paint(selectionSurface(m.appearance, m.dark), cell)
		}
		b.WriteString(cell)
		if i%m.columns() == m.columns()-1 || i == len(lab.Tools)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// openCost says how many VMs a lab has and how much memory they use.
func openCost(o *state.Open, host int) string {
	n := len(lab.OpenNodes(o))
	text := fmt.Sprintf("%d VMs", n)
	if n == 1 {
		text = "1 VM"
	}
	if o.Masters > 1 {
		text += ", with a load balancer for the API"
	}
	text += fmt.Sprintf(" · %d GB of memory", lab.OpenMemory(o))
	if host > 0 {
		text += fmt.Sprintf(" of %d", host)
	}
	if lab.TooMuch(o, host) {
		return yellow.Render(text) + "\n  " + yellow.Render("This can be too much for your computer.")
	}
	return faint.Render(text)
}

// OpenReport shows the nodes of the open lab, and how to use it.
func OpenReport(o *state.Open) string {
	var b strings.Builder
	title := "a cluster, ready to use"
	if o.Empty {
		title = "clean machines, without Kubernetes"
	}
	b.WriteString("\n  " + bold.Render("Open lab") + "  " + title + "\n\n")
	role := map[string]string{"master": "control plane", "worker": "worker", "balancer": "load balancer of the API, in the port 6443"}
	if o.Empty {
		role["balancer"] = "for a load balancer of the API"
	}
	for _, n := range lab.OpenNodes(o) {
		fmt.Fprintf(&b, "  %-10s %s  %s\n", n.Name, n.Address, faint.Render(role[n.Role]))
	}
	if o.Tools != "" {
		b.WriteString("\n  With " + lab.ToolNames(o.Tools) + "\n")
	}
	// The user can have upgraded it, so this does not say what it has now.
	if v := o.Minor(); v != "" && v != lab.K8sMinor {
		b.WriteString("\n  Created with Kubernetes " + v + "\n")
	}
	if o.Fault != nil {
		b.WriteString("\n  " + yellow.Render("Something is broken on purpose.") + " To see it: " + cyan.Render("seatrials break") + "\n")
	}
	b.WriteString("\n")
	for _, row := range [][2]string{
		{"Open a shell", "seatrials ssh open-cp1"},
		{"kubectl on your computer", `eval "$(seatrials env)"`},
		{"Stop, and keep your work", "seatrials down"},
		{"Start again", "seatrials open"},
		{"Break it, and repair it", "seatrials break"},
		{"Keep a copy to go back to", "seatrials open --save before-upgrade"},
		{"Choose other nodes", "seatrials open --new"},
	} {
		if o.Empty && row[1] == "seatrials break" {
			continue
		}
		if o.Empty && strings.HasPrefix(row[0], "kubectl") {
			row[0] = "kubectl, after kubeadm"
			row[1] = `seatrials open && eval "$(seatrials env)"`
		}
		fmt.Fprintf(&b, "  %-26s%s\n", row[0], cyan.Render(row[1]))
	}
	return b.String() + "\n"
}
