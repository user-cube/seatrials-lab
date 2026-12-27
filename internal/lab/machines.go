package lab

import (
	"context"
	"slices"
	"strings"

	"github.com/user-cube/seatrials-lab/internal/lima"
)

// Machines are the VMs that the user works with.
type Machines struct {
	// Tasks are the nodes of the tasks, and Open the ones of the open lab.
	Tasks, Open []lima.VM
	// Other has the VMs that run and are none of these, such as a base that
	// did not finish.
	Other []lima.VM
}

// Machines finds the VMs. It changes nothing, so it needs no lock.
func (l *Lab) Machines(ctx context.Context) (Machines, error) {
	all, err := l.Lima.List(ctx)
	if err != nil {
		return Machines{}, err
	}
	slices.SortFunc(all, func(a, b lima.VM) int { return strings.Compare(a.Name, b.Name) })
	var m Machines
	for _, vm := range all {
		switch {
		case slices.Contains(Nodes, vm.Name):
			m.Tasks = append(m.Tasks, vm)
		case strings.HasPrefix(vm.Name, openPrefix):
			m.Open = append(m.Open, vm)
		case vm.Status == Running:
			m.Other = append(m.Other, vm)
		}
	}
	return m, nil
}

// Running is the status of a VM that runs.
const Running = "Running"

// Memory is the most that the VMs that run can use, in GB.
func (m Machines) Memory() float64 {
	bytes := int64(0)
	for _, vm := range slices.Concat(m.Tasks, m.Open, m.Other) {
		if vm.Status == Running {
			bytes += vm.Memory
		}
	}
	return float64(bytes) / (1 << 30)
}
