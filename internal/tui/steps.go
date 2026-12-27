package tui

import (
	"regexp"
	"strings"
)

// stepTitle is the title of a step of a solution, such as "## 2. Roll back".
var stepTitle = regexp.MustCompile(`^## \d+\. `)

// solutionSteps cuts a solution before each step after the first. The first
// part also has the introduction, and the last one what comes after the steps,
// so the parts together are the whole text.
func solutionSteps(text string) []string {
	var parts []string
	var part strings.Builder
	fenced, steps := false, 0
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		if !fenced && stepTitle.MatchString(line) {
			if steps++; steps > 1 {
				parts = append(parts, part.String())
				part.Reset()
			}
		}
		part.WriteString(line)
	}
	return append(parts, part.String())
}

// withoutAnswer takes out the paragraphs between the title and the first step
// that explain the problem, because they give the answer away. The ones that
// say where to run the commands stay.
func withoutAnswer(part string) string {
	at := strings.Index(part, "\n## ")
	if at < 0 {
		return part
	}
	var kept []string
	for i, p := range strings.Split(part[:at], "\n\n") {
		if i == 0 || whereToRun.MatchString(p) {
			kept = append(kept, strings.TrimRight(p, "\n"))
		}
	}
	return strings.Join(kept, "\n\n") + "\n" + part[at:]
}

// whereToRun is the start of a paragraph about the nodes of the commands.
var whereToRun = regexp.MustCompile(`^(Run every|Each block)\b`)
