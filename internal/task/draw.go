package task

import "math/rand/v2"

// longest is the most minutes that a task of a mock exam can have. A longer
// one, such as the installation of a cluster, would fill it.
const longest = 15

// ForExam keeps the tasks that a mock exam can use.
func ForExam(all []*Task) []*Task {
	var some []*Task
	for _, t := range all {
		if t.Minutes <= longest {
			some = append(some, t)
		}
	}
	return some
}

// Draw chooses n tasks of one exam, in a random order. Each domain gets a
// number of tasks that follows its weight, as far as it has enough of them.
func Draw(all []*Task, n int, r *rand.Rand) []*Task {
	left := map[string][]*Task{}
	var domains []string
	for _, i := range r.Perm(len(all)) {
		t := all[i]
		if left[t.Domain] == nil {
			domains = append(domains, t.Domain)
		}
		left[t.Domain] = append(left[t.Domain], t)
	}
	var drawn []*Task
	taken := map[string]int{}
	for range min(n, len(all)) {
		// The next task goes to the domain that is furthest below its weight.
		// The order of the domains is random, so a tie is too.
		next, most := "", 0.0
		for _, d := range domains {
			if len(left[d]) == 0 {
				continue
			}
			if share := float64(all[0].Exam.Domains[d]) / float64(2*taken[d]+1); share > most {
				next, most = d, share
			}
		}
		drawn = append(drawn, left[next][0])
		left[next] = left[next][1:]
		taken[next]++
	}
	r.Shuffle(len(drawn), func(i, j int) { drawn[i], drawn[j] = drawn[j], drawn[i] })
	return drawn
}
