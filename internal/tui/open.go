package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
	set, tool int
	chosen    bool
	width     int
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
	m := openModel{open: first, host: host}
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
	end, err := tea.NewProgram(newOpenModel(first, host), tea.WithContext(ctx)).Run()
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
		m.width = msg.Width
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "enter":
			m.chosen = true
			return m, tea.Quit
		case "up", "k", "shift+tab":
			if m.line == lineOwn && m.tool >= toolColumns {
				m.tool -= toolColumns
			} else {
				m.line = max(0, m.line-1)
			}
		case "down", "j", "tab":
			switch {
			case m.line == lineOwn:
				if m.tool+toolColumns < len(lab.Tools) {
					m.tool += toolColumns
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

func (m openModel) View() tea.View {
	cluster, version, about := "ready to use", m.open.Version, lab.ToolNames(m.open.Tools)
	if m.open.Empty {
		cluster, version, about = "none, I create it", "none", "They need a cluster."
	}
	var b strings.Builder
	b.WriteString("\n  " + bold.Render("Open lab") + faint.Render("  your own nodes, without a task") + "\n\n")
	for i, row := range [][2]string{{"Masters", fmt.Sprint(m.open.Masters)}, {"Workers", fmt.Sprint(m.open.Workers)}, {"Cluster", cluster}, {"Version", version}, {"Tools", toolChoices()[m.set]}} {
		mark, value := "  ", "  "+row[1]
		if i == m.line {
			mark, value = cyan.Render("▌ "), cyan.Render("‹ ")+bold.Render(row[1])+cyan.Render(" ›")
		}
		fmt.Fprintf(&b, "  %s%-10s%s\n", mark, row[0], value)
	}
	if m.own() {
		b.WriteString("\n" + m.ownTools())
	} else {
		b.WriteString("              " + faint.Render(about) + "\n")
	}
	b.WriteString("\n  " + openCost(&m.open, m.host) + "\n")
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	help := key("↑↓", "choose") + "   " + key("←→", "change")
	if m.line == lineOwn {
		help = key("↑↓←→", "choose") + "   " + key("space", "mark")
	}
	b.WriteString("\n  " + help + "   " + key("enter", "create") + "   " + key("q", "close") + "\n")
	v := tea.NewView(lipgloss.NewStyle().MaxWidth(max(1, m.width)).Render(b.String()))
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
		if i%toolColumns == 0 {
			b.WriteString("    ")
		}
		b.WriteString(pointer + mark + name)
		if i%toolColumns == toolColumns-1 || i == len(lab.Tools)-1 {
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
