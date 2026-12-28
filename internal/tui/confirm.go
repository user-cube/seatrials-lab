package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// answer reads a key of a confirmation. The arrows and Tab go from one button to
// the other, and Enter takes the chosen one, which is Cancel at first. A y
// accepts at once. Any other key cancels, except the arrows that have no button.
func answer(key string, yes *bool) (done, accepted bool) {
	switch key {
	case "left", "h":
		*yes = false
		return false, false
	case "right", "l":
		*yes = true
		return false, false
	case "tab", "shift+tab":
		*yes = !*yes
		return false, false
	case "up", "down":
		return false, false
	}
	accepted = key == "y" || *yes && (key == "enter" || key == "space")
	*yes = false // for the next question
	return true, accepted
}

// Confirmations replace the task body rather than competing with a clipped
// footer. Cancel is the button that Enter takes, until the user chooses the
// other one.
func (m model) confirmation() string {
	title, detail, accept, colour := "", "", "", red
	switch m.asking {
	case ViewLeave:
		title = "Leave this task and delete its machines?"
		detail = "Delete: the task's virtual machines and their current work.\nKeep: saved results and your separate open lab."
		accept = "Delete and leave"
	case ViewAgain:
		title = "Do this task again, on a clean lab?"
		detail = "Replace: this task's machines and their current work.\nKeep: your best results and your separate open lab."
		accept = "Start again"
	case ViewNext:
		if m.next == nil {
			return ""
		}
		title = "Start " + m.next.ID + "?"
		detail = "Next: " + m.next.Title + "\nReplace: the current task's lab and its work.\nKeep: saved results and your separate open lab."
		accept = "Start the next task"
	case askSolution:
		title = "This task is not solved yet. Show the first step?"
		detail = "Next: only the first step of the solution.\nKeep: your machines and saved results."
		if m.attempt == nil || m.attempt.CheckedAt == nil {
			detail += "\nYou have not checked your work yet. A check says what is missing."
		}
		accept, colour = "Show the first step", cyan
	default:
		return ""
	}
	width, height := max(1, m.width), max(1, m.height)
	if height < 14 {
		switch m.asking {
		case ViewLeave:
			title = "Delete task machines?"
		case ViewAgain:
			title = "Restart on a clean lab?"
		case ViewNext:
			title = "Replace lab with next task?"
		case askSolution:
			title = "Reveal first solution step?"
		}
		detail = "Lose: current task machines and work.\nKeep: results and open lab."
		if m.asking == askSolution {
			detail = "Keep: machines and results."
		}
	}
	return confirmationScreen(title, detail, accept, colour, m.yes, width, height)
}

// consequences gives a sign and a colour to what is lost, what stays and what
// comes next, so the lines can be told apart before they are read.
func consequences(detail string, width int) string {
	var out []string
	for _, line := range strings.Split(detail, "\n") {
		label, text, found := strings.Cut(line, ": ")
		sign, colour := "✗", red
		switch label {
		case "Delete", "Replace", "Lose":
		case "Keep":
			sign, colour = "✓", green
		case "Next":
			sign, colour = "▶", cyan
		default:
			found = false
		}
		if !found {
			out = append(out, lipgloss.NewStyle().Width(width).Render(faint.Render(line)))
			continue
		}
		start := colour.Bold(true).Render(sign+" "+label) + strings.Repeat(" ", max(1, 9-len(label)))
		rest := lipgloss.NewStyle().Width(max(1, width-lipgloss.Width(start))).Render(text)
		out = append(out, lipgloss.JoinHorizontal(lipgloss.Top, start, rest))
	}
	return strings.Join(out, "\n")
}

// confirmationScreen asks before something that can not be undone. The colour is
// the one of the button that accepts: red if work is lost. With yes, that button
// is the chosen one, which is the only one that is full.
func confirmationScreen(title, detail, accept string, colour lipgloss.Style, yes bool, width, height int) string {
	cancel := bold.Reverse(!yes).Render(" Cancel ")
	ok := colour.Bold(true).Reverse(yes).Render(" y  " + accept + " ")
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	note := key("←→", "choose") + "   " + key("enter", "select") + "   " + key("esc", "cancel")

	header := ""
	if brandSpace(width, height) > 0 {
		const side = 4 // the border and the space inside it
		inner := min(width-4, 76) - 2*side
		centre := lipgloss.NewStyle().Width(inner).Align(lipgloss.Center)
		dialog := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colour.GetForeground()).Padding(1, side-1).
			Render(centre.Render(colour.Bold(true).Render(title)) + "\n\n" + consequences(detail, inner) + "\n\n" +
				centre.Render(cancel+"   "+ok) + "\n\n" + centre.Render(note))
		header = branded(width, height, cyan.Bold(true).Render("Sea Trials"), faint.Render("Nothing changes until you confirm")) +
			"\n" + seaLine(width, height, cyan) + "\n"
		height -= strings.Count(header, "\n")
		if lipgloss.Height(dialog) <= height {
			// A little over the middle, where the eyes go first.
			above := (height - lipgloss.Height(dialog)) * 2 / 5
			return header + strings.Repeat("\n", above) + lipgloss.Place(width, height-above, lipgloss.Center, lipgloss.Top, dialog)
		}
	}

	// If the box does not fit, the same text shows without it.
	const margin = "  "
	inner := max(1, min(width-len(margin), 72))
	lines := strings.Split(lipgloss.NewStyle().Width(inner).Render(colour.Bold(true).Render(title))+"\n\n"+consequences(detail, inner), "\n")
	keys := []string{cancel + " " + ok, note}
	// The keys are right under the text. They always show, also when it is cut.
	lines = lines[:min(len(lines), max(0, height-len(keys)))]
	if len(lines)+len(keys) < height {
		lines = append(lines, "")
	}
	lines = append(lines, keys...)
	for i, line := range lines {
		lines[i] = ansi.Truncate(margin+line, width, "…")
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return header + strings.Join(lines, "\n")
}
