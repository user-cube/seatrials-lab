package tui

import (
	"fmt"

	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/tutorial"
)

// The steps of the tutorial. The first four end when the user does them, from
// what the view knows already, so closing it in the middle loses nothing.
const (
	coachCheck = iota
	coachSolution
	coachShell
	coachAgain
	coachEnd
	coachSteps
)

// coachStep is what to do next in the tutorial.
func (m model) coachStep() int {
	switch {
	case m.solved():
		return coachEnd
	case m.attempt == nil || m.attempt.CheckedAt == nil:
		return coachCheck
	case m.shelled:
		return coachAgain
	case m.revealed:
		return coachShell
	}
	return coachSolution
}

// coach renders the box above the task, which says what to do next. It is empty
// outside of the tutorial.
func (m model) coach() string {
	if !tutorial.Is(m.task) || m.err != nil || m.width == 0 {
		return ""
	}
	key := func(k string) string { return cyan.Bold(true).Render(k) }
	step := m.coachStep()
	title, text := "", ""
	switch step {
	case coachCheck:
		title, text = "Read the task, and check it", "Every task has a problem like the one below. A check says what is missing, as many times as you want. Press "+key("c")+" to do one now: it fails, and that is right."
	case coachSolution:
		title, text = "Open the solution", "Each check says what it expected and what it found. When you do not know what to do, press "+key("3")+" and then "+key("y")+": the solution opens one step at a time."
	case coachShell:
		title, text = "Do the task", "Press "+key("o")+" and then "+key("1")+" to open a shell in lab-cp. Run this there, and come back with "+key("exit")+":\n"+bold.Render("kubectl scale deployment web -n shop --replicas=3")
	case coachAgain:
		title, text = "Check your work", "Press "+key("c")+" again. If something is still missing, wait a few seconds and repeat it, or go back to the shell with "+key("o")+"."
	case coachEnd:
		title, text = "That is all", "In a real task, "+key("n")+" starts the next one, and "+key("4")+" has the sites that the exam can open. Now press "+key("x")+" to delete the machines. Then "+bold.Render("seatrials")+" opens the menu, to choose an exam."
	}
	color := cyan
	if step == coachEnd {
		color = green
	}
	return lipgloss.NewStyle().Width(min(m.width, maxWidth)).PaddingLeft(1).PaddingRight(2).MarginLeft(1).
		Border(lipgloss.ThickBorder(), false, false, false, true).BorderForeground(color.GetForeground()).
		Render(color.Bold(true).Render(fmt.Sprintf("Tutorial %d/%d", step+1, coachSteps))+"  "+bold.Render(title)+"\n"+text) + "\n\n"
}

// TutorialIntro is what to read while the tool creates the machines.
func TutorialIntro(width int) string {
	return "\n" + box(width).Render(bold.Render("Welcome to Sea Trials")+"\n\n"+
		"You get a problem on a real Kubernetes cluster, you solve it, and the tool checks the result.\n\n"+
		"Now it creates two virtual machines on your computer: "+cyan.Render("lab-cp")+", the control plane, and "+cyan.Render("lab-w1")+", a worker. "+
		"The first time also installs Kubernetes, and takes about 5 minutes. Then it is about 2.\n\n"+
		faint.Render("The tutorial does not count in your results.")) + "\n"
}
