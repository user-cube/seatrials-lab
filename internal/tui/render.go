// Package tui shows a task in the terminal, as plain output or as a live view.
package tui

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"charm.land/glamour/v2"
	gansi "charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

const maxWidth = 100

// The 16 terminal colors follow the theme of the user.
var (
	bold   = lipgloss.NewStyle().Bold(true)
	faint  = lipgloss.NewStyle().Faint(true)
	green  = lipgloss.NewStyle().Foreground(lipgloss.Green)
	red    = lipgloss.NewStyle().Foreground(lipgloss.Red)
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	cyan   = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
)

// Bar draws a bar that is full when the fraction is 1. It looks full or empty
// only when it is.
func Bar(fraction float64, width int, color lipgloss.Style) string {
	fraction = min(1, max(0, fraction))
	full := int(math.Round(fraction * float64(width)))
	if fraction > 0 {
		full = max(1, full)
	}
	if fraction < 1 {
		full = min(width-1, full)
	}
	return color.Render(strings.Repeat("█", full)) + faint.Render(strings.Repeat("░", width-full))
}

// Markdown renders text for the terminal. The style is "dark", "light" or
// "notty".
func Markdown(text, style string, width int) string {
	config, ok := styles.DefaultStyles[style]
	if !ok {
		return text
	}
	theme := *config
	if style == "notty" {
		return prose(text, theme, width)
	}
	background := "236"
	if style == "light" {
		background = "254"
	}
	restyle(&theme, background)
	var parts []string
	last := 0
	for _, m := range fence.FindAllStringSubmatchIndex(text, -1) {
		parts = append(parts, prose(text[last:m[0]], theme, width), code(text[m[2]:m[3]], background, width))
		last = m[1]
	}
	parts = append(parts, prose(text[last:], theme, width))
	parts = slices.DeleteFunc(parts, func(s string) bool { return strings.TrimSpace(s) == "" })
	return strings.Join(parts, "\n")
}

// restyle changes the default theme of glamour. The colors are the ones of the
// terminal, and a code span has no spaces around it, so it is safe to copy.
func restyle(theme *gansi.StyleConfig, background string) {
	color, yes := "6", true
	theme.Heading.Color, theme.Heading.Bold = &color, &yes
	theme.H1.StylePrimitive = gansi.StylePrimitive{Prefix: " ", Suffix: " ", Color: &color, Bold: &yes, Inverse: &yes}
	for _, h := range []*gansi.StyleBlock{&theme.H2, &theme.H3, &theme.H4} {
		h.Prefix = ""
	}
	theme.Code.Color, theme.Code.BackgroundColor = &color, &background
	theme.Code.Prefix, theme.Code.Suffix = "", ""
}

func prose(text string, theme gansi.StyleConfig, width int) string {
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(theme),
		glamour.WithWordWrap(min(width, maxWidth)),
	)
	if err != nil {
		return text
	}
	out, err := r.Render(text)
	if err != nil {
		return text
	}
	// Blank lines can have spaces and styles in them.
	lines := strings.Split(out, "\n")
	blank := func(s string) bool { return strings.TrimSpace(ansi.Strip(s)) == "" }
	for len(lines) > 0 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n") + "\n"
}

var (
	// fence finds the code blocks that are not inside a list.
	fence = regexp.MustCompile("(?ms)^```\\w*\n(.*?)\n```$")
	// syntax finds, in this order: strings, comments, placeholders, options
	// and YAML keys.
	syntax = regexp.MustCompile(`(?m)("[^"\n]*"|'[^'\n]*')|((?:^|[ \t])#.*$)|(<[a-z][\w-]*>)|((?:^|[ \t])--?[A-Za-z][\w-]*)|(^[ \t]*(?:- )?[\w.-]+:(?:[ \t]|$))`)
	colors = []lipgloss.Style{green, faint, yellow, cyan, cyan}
)

// code renders a code block on its own background. It has no border and no
// line numbers, so a selection with the mouse has only the code.
func code(text, background string, width int) string {
	on := lipgloss.NewStyle().Background(lipgloss.Color(background))
	var b strings.Builder
	// A style changes tabs and line breaks, so each line gets its own.
	paint := func(s string, style lipgloss.Style) {
		for i, line := range strings.Split(s, "\n") {
			if i > 0 {
				b.WriteByte('\n')
			}
			if line != "" {
				b.WriteString(style.Inherit(on).Render(line))
			}
		}
	}
	last := 0
	for _, m := range syntax.FindAllStringSubmatchIndex(text, -1) {
		paint(text[last:m[0]], on)
		for i, color := range colors {
			if m[2*i+2] >= 0 {
				paint(text[m[0]:m[1]], color)
			}
		}
		last = m[1]
	}
	paint(text[last:], on)
	return on.Width(max(8, min(width, maxWidth)-4)).Padding(0, 1).MarginLeft(2).Render(b.String()) + "\n"
}

// beside puts a second column next to the body, with a line between them.
func beside(body, side string, height int) string {
	bar := faint.Render(strings.TrimSuffix(strings.Repeat(" │\n", height), "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, body, bar, lipgloss.NewStyle().PaddingLeft(1).MaxHeight(height).Render(side))
}

func box(width int) lipgloss.Style {
	return lipgloss.NewStyle().Width(min(width, maxWidth)).Padding(0, 2)
}

// Statement renders the title and the text of a task.
func Statement(t *task.Task, style string, width int) string {
	return box(width).Render(bold.Render(t.Title)+"\n"+
		cyan.Render(t.Domain)+faint.Render(fmt.Sprintf(" · %d points · %d minutes", t.Points(), t.Minutes))) +
		"\n\n" + Markdown(t.Statement, style, width)
}

// offlineDocs is for the exams without a browser.
const offlineDocs = "Only what the terminal has: the manual pages, with man, and the documents in /usr/share. There is no browser."

// Docs renders the sites that the browser of the real exam can open.
func Docs(e *task.Exam, width int) string {
	var b strings.Builder
	b.WriteString(box(width).Render(bold.Render("What you can open in the "+e.Name)) + "\n\n")
	if e.Offline {
		b.WriteString(lipgloss.NewStyle().PaddingLeft(2).Width(min(width, maxWidth)).Render(offlineDocs))
		return b.String()
	}
	for _, d := range e.Docs {
		b.WriteString("  " + bold.Render(d.Name) + "\n  " + cyan.Render(d.URL) + "\n\n")
	}
	b.WriteString(faint.PaddingLeft(2).Width(min(width, maxWidth)).Render(
		"You can use the search of kubernetes.io, but not open results from other sites. " +
			"Each task of the exam also has its own links, in the Quick Reference box."))
	return b.String()
}

func scoreColor(got, total int) lipgloss.Style {
	switch {
	case got == total:
		return green
	case got == 0:
		return red
	}
	return yellow
}

// ScoreBar renders the score as a bar, a percentage and points.
func ScoreBar(results []state.Result, width int) string {
	got, total := state.Score(results)
	fraction := 0.0
	if total > 0 {
		fraction = float64(got) / float64(total)
	}
	color := scoreColor(got, total)
	return Bar(fraction, width, color) + color.Bold(true).Render(fmt.Sprintf(" %3d%%", int(fraction*100))) +
		fmt.Sprintf("  %d of %d points", got, total)
}

// TimeBar renders the time spent next to the time suggested for the task.
func TimeBar(a *state.Attempt, minutes, width int, now time.Time) string {
	spent := a.Elapsed(now)
	limit := time.Duration(minutes) * time.Minute
	fraction := float64(spent) / float64(limit)
	color, note := cyan, ""
	switch {
	case spent > limit:
		color, note = red, "  "+duration(spent-limit)+" over"
	case a.FinishedAt != nil:
		color = green
	case fraction >= 0.75:
		color, note = yellow, "  "+duration(limit-spent)+" left"
	}
	return Bar(fraction, width, color) + color.Bold(true).Render(fmt.Sprintf(" %3d%%", int(fraction*100))) +
		fmt.Sprintf("  %s of %s", duration(spent), duration(limit)) + color.Render(note)
}

// Results renders each check, and what to do next.
func Results(a *state.Attempt, width int) string {
	return results(a, width, "Compare your work with the solution: seatrials solution")
}

// results renders each check. The hint shows when the task is solved.
func results(a *state.Attempt, width int, hint string) string {
	var b strings.Builder
	passed := 0
	for _, r := range a.Results {
		if r.Passed {
			passed++
		}
	}
	got, total := state.Score(a.Results)
	fmt.Fprintf(&b, "%s\n%s\n\n", scoreColor(got, total).Bold(true).Render(
		fmt.Sprintf("%d of %d checks passed · %d of %d points", passed, len(a.Results), got, total)),
		faint.Render("Checks compare the lab's current state with the expected result."))
	if passed == len(a.Results) && len(a.Results) > 0 {
		took := ""
		if a.FinishedAt != nil {
			took = " in " + duration(a.Elapsed(*a.FinishedAt))
		}
		fmt.Fprintf(&b, "%s\n%s\n\n", green.Bold(true).Render("Task solved"+took),
			faint.Render(hint))
	}
	// Keep failed checks first, so the next fix is visible before successes.
	for _, success := range []bool{false, true} {
		var group []state.Result
		for _, r := range a.Results {
			if r.Passed == success {
				group = append(group, r)
			}
		}
		writeChecks(&b, group)
	}
	if passed < len(a.Results) {
		fmt.Fprintf(&b, "\n%s", faint.Render("Some changes need up to 1 minute to show."))
	}
	return box(width).Render(b.String()) + "\n"
}

// writeChecks renders each check, and returns how many passed.
func writeChecks(b *strings.Builder, all []state.Result) int {
	passed := 0
	for _, r := range all {
		if r.Passed {
			passed++
			fmt.Fprintf(b, "%s %s  %s\n", green.Render("✓"), r.Name, faint.Render(fmt.Sprintf("%d/%d", r.Points, r.Points)))
			continue
		}
		fmt.Fprintf(b, "%s %s  %s\n", red.Render("✗"), bold.Render(r.Name), faint.Render(fmt.Sprintf("0/%d", r.Points)))
		fmt.Fprintf(b, "  %s %s\n", faint.Render("expected"), green.Render(r.Expected))
		if r.Found != "" {
			fmt.Fprintf(b, "  %s    %s\n", faint.Render("found"), red.Render(r.Found))
		}
	}
	return passed
}

// Report renders the full result of a check.
func Report(t *task.Task, a *state.Attempt, width int, now time.Time) string {
	bar := min(32, max(10, width-46))
	return "\n  " + bold.Render(t.Title) + "\n\n" +
		"  Score  " + ScoreBar(a.Results, bar) + "\n" +
		"  Time   " + TimeBar(a, t.Minutes, bar, now) + "\n\n" +
		Results(a, width)
}

// List renders every task with its best result, and the total progress.
func List(all []*task.Task, best map[string]state.Best) string {
	text, _ := rows(all, best, "", "", true)
	head := "\n"
	// The list of one exam has no title for it, except to say that it is experimental.
	if len(all) > 0 && all[0].Exam == all[len(all)-1].Exam && all[0].Exam.Experimental {
		head += "  " + examTitle(all[0].Exam) + "\n"
	}
	head += solvedBar(all, best) + "\n"
	for _, t := range all {
		if t.Exam.Experimental {
			head += "  " + yellow.Render(experimental) + "\n"
			break
		}
	}
	return head + "\n" + text
}

// solvedOf counts the tasks, and the ones that are solved.
func solvedOf(all []*task.Task, best map[string]state.Best) (solved, total int) {
	seen := map[string]bool{}
	for _, t := range all {
		// A task that several exams use counts once.
		if seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		total++
		if best[t.ID].Solved() {
			solved++
		}
	}
	return solved, total
}

// solvedBar renders how many of the tasks are solved.
func solvedBar(all []*task.Task, best map[string]state.Best) string {
	solved, total := solvedOf(all, best)
	fraction := 0.0
	if total > 0 {
		fraction = float64(solved) / float64(total)
	}
	return fmt.Sprintf("  %s %s  %d of %d tasks solved", Bar(fraction, 32, green),
		green.Bold(true).Render(fmt.Sprintf("%3d%%", int(fraction*100))), solved, total)
}

func examTitle(e *task.Exam) string {
	title := bold.Reverse(true).Render(" "+e.Name+" ") + " " + bold.Render(e.Title)
	if e.Experimental {
		title += yellow.Render(" · experimental")
	}
	return title
}

// experimental warns about the exams that are at an early stage.
const experimental = "The experimental exams are at an early stage. Their tasks can contain several mistakes."

// progressOf is the mark of a task and its best result in words. A task that
// the user did not try has no words.
func progressOf(r state.Best, tried bool) (mark, note string) {
	switch {
	case !tried:
		return faint.Render("○"), ""
	case r.Solved():
		return green.Render("✓"), green.Render("solved in " + duration(time.Duration(r.Seconds*float64(time.Second))))
	}
	color := scoreColor(r.Points, r.Total)
	return color.Render("◐"), color.Render(fmt.Sprintf("best %d%%", 100*r.Points/max(1, r.Total)))
}

// rows renders the tasks by domain, with one line for each. It marks the
// selected task and the one in progress, if they are not empty, and returns the
// line of the selected one. Without full, the title and the result do not show.
func rows(all []*task.Task, best map[string]state.Best, selected, current string, full bool) (text string, line int) {
	var b strings.Builder
	names := 0
	for _, t := range all {
		names = max(names, len(t.ID))
	}
	// The name of the exam shows only when the list has more than one.
	several := len(all) > 0 && all[0].Exam != all[len(all)-1].Exam
	var exam *task.Exam
	domain := ""
	for i, t := range all {
		if t.Domain != domain || t.Exam != exam {
			if i > 0 {
				b.WriteString("\n")
			}
			if several && t.Exam != exam {
				fmt.Fprintf(&b, "  %s\n\n", examTitle(t.Exam))
			}
			exam, domain = t.Exam, t.Domain
			weight := fmt.Sprintf("%d%%", exam.Domains[domain])
			if full {
				weight += " of the exam"
			}
			fmt.Fprintf(&b, "  %s %s\n", cyan.Bold(true).Render(domain), faint.Render(weight))
		}
		r, tried := best[t.ID]
		mark, note := progressOf(r, tried)
		if t.ID == current {
			mark, note = yellow.Render("▶"), yellow.Render("in progress")
		}
		edge, name := " ", bold
		if t.ID == selected {
			edge, name = cyan.Render("▌"), cyan.Bold(true)
			line = strings.Count(b.String(), "\n")
		}
		fmt.Fprintf(&b, "%s %s %s  %s", edge, mark, name.Render(fmt.Sprintf("%-*s", names, t.ID)), faint.Render(fmt.Sprintf("%2d min", t.Minutes)))
		if full {
			b.WriteString("  " + t.Title)
			if note != "" {
				b.WriteString(faint.Render(" · ") + note)
			}
		}
		b.WriteString("\n")
	}
	return b.String(), line
}

// details renders what the user needs to choose a task.
func details(t *task.Task, best map[string]state.Best, current string, width int) string {
	r, tried := best[t.ID]
	_, note := progressOf(r, tried)
	if note == "" {
		note = "not done yet"
	}
	start := "a working cluster"
	if t.Lab == task.LabEmpty {
		start = "two clean machines"
	}
	checks := fmt.Sprintf("%d, for %d points", len(t.Checks), t.Points())
	field := func(name, value string) string { return faint.Render(fmt.Sprintf("%-8s", name)) + value + "\n" }
	out := bold.Render(t.Title) + "\n" + cyan.Render(t.Domain) + "\n\n" +
		field("Time", fmt.Sprintf("%d minutes", t.Minutes)) + field("Checks", checks) + field("Start", start) + field("Best", note)
	if t.ID == current {
		out += "\n" + yellow.Render("▶ In progress")
	}
	return lipgloss.NewStyle().Width(width).Render(out)
}

// Release is a newer version of the tool, and the command that installs it.
type Release struct{ Version, Command string }

// NewVersion says that there is a newer release, and how to get it.
func NewVersion(r Release, current string) string {
	return fmt.Sprintf("\n  %s %s\n  %s\n\n", yellow.Bold(true).Render("Version "+r.Version+" is available."),
		faint.Render("You have "+current+". Update with:"), r.Command)
}

// duration is a clock time, such as 04:30.
func duration(d time.Duration) string {
	total := int(d.Seconds())
	if total >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", total/3600, total/60%60, total%60)
	}
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

// short is a time in words, such as 1m30s.
func short(d time.Duration) string {
	return max(0, d).Round(time.Second).String()
}
