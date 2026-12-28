package lab

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

// The open lab has no task: the user chooses the nodes and does what they want.
// Its VMs have their own names, so a task never replaces them. Only one of the
// two labs runs at a time.

// The limits of an open lab. etcd needs more than half of its members, so an
// even number of masters has no advantage.
const (
	MaxMasters = 5
	MaxWorkers = 10
)

const (
	openPrefix   = "open-"
	openFirst    = openPrefix + "cp1"
	openBalancer = openPrefix + "lb"
	// nodeBase is a kind of base with one VM: a node with the packages and the
	// images of Kubernetes, before kubeadm runs.
	nodeBase   = "node"
	nodeMemory = 2
	lbMemory   = 1
)

//go:embed open-node.sh
var openNodeScript string

//go:embed open-images.sh
var openImagesScript string

//go:embed open-balancer.sh
var openBalancerScript string

//go:embed open-init.sh
var openInitScript string

//go:embed open-join.sh
var openJoinScript string

//go:embed open-user.sh
var openUserScript string

// OpenNode is one VM of the open lab.
type OpenNode struct {
	Name, Address string
	// Role is master, worker or balancer.
	Role string
}

// OpenNodes lists the VMs of an open lab. More than one master needs a load
// balancer, so that the cluster has one address.
func OpenNodes(o *state.Open) []OpenNode {
	if o == nil {
		return nil
	}
	var nodes []OpenNode
	if o.Masters > 1 {
		nodes = append(nodes, OpenNode{openBalancer, "10.110.0.20", "balancer"})
	}
	for i := 1; i <= o.Masters; i++ {
		nodes = append(nodes, OpenNode{fmt.Sprintf("%scp%d", openPrefix, i), fmt.Sprintf("10.110.0.%d", 20+i), "master"})
	}
	for i := 1; i <= o.Workers; i++ {
		nodes = append(nodes, OpenNode{fmt.Sprintf("%sw%d", openPrefix, i), fmt.Sprintf("10.110.0.%d", 30+i), "worker"})
	}
	return nodes
}

// Versions are the minor versions of Kubernetes for an open lab, the newest
// first: the one of the tasks, and the two before it, which still get fixes.
var Versions = func() []string {
	major, minor, _ := strings.Cut(K8sMinor, ".")
	n, _ := strconv.Atoi(minor)
	return []string{K8sMinor, fmt.Sprintf("%s.%d", major, n-1), fmt.Sprintf("%s.%d", major, n-2)}
}()

// ParseVersion reads a version of the user, such as 1.36 or v1.36.
func ParseVersion(version string) (string, error) {
	if version == "" {
		return K8sMinor, nil
	}
	if v := strings.TrimPrefix(version, "v"); slices.Contains(Versions, v) {
		return v, nil
	}
	return "", fmt.Errorf("there is no Kubernetes %q here: use %s", version, strings.Join(Versions, ", "))
}

// nodeKind is the base for the nodes of a version. Each version has its own,
// and the usual one has the short name.
func nodeKind(version string) string {
	if version == K8sMinor {
		return nodeBase
	}
	return nodeBase + "-" + version
}

func nodeBaseVM(version string) string { return "base-" + nodeKind(version) }

// ValidOpen explains what is wrong with the number of nodes.
func ValidOpen(o *state.Open) error {
	if o.Masters < 1 || o.Masters > MaxMasters || o.Masters%2 == 0 {
		return fmt.Errorf("use 1, 3 or %d masters: etcd needs more than half of them, so an even number does not help", MaxMasters)
	}
	if o.Workers < 0 || o.Workers > MaxWorkers {
		return fmt.Errorf("use 0 to %d workers", MaxWorkers)
	}
	if o.Tools != "" && o.Empty {
		return errors.New("the tools need a cluster: use --tools without --empty")
	}
	if o.Version != "" && o.Empty {
		return errors.New("with --empty you install Kubernetes yourself: use --kubernetes without it")
	}
	return nil
}

// NodeMemory is the memory of a master or a worker, in GB. Three big tools do
// not leave enough of the usual one for the cluster.
func NodeMemory(o *state.Open) int {
	big := 0
	for _, t := range ToolsOf(o.Tools) {
		big += t.Big
	}
	if big >= 3 {
		return nodeMemory + 1
	}
	return nodeMemory
}

// OpenMemory is the memory of all the VMs of an open lab, in GB.
func OpenMemory(o *state.Open) int {
	total := NodeMemory(o) * (o.Masters + o.Workers)
	if o.Masters > 1 {
		total += lbMemory
	}
	return total
}

// HostMemory is the memory of this computer in GB, or 0 when it is not known.
func HostMemory() int {
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		var kb int
		_, _ = fmt.Sscanf(string(raw), "MemTotal: %d kB", &kb)
		return (kb + 1<<19) >> 20
	}
	out, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
	if err != nil {
		return 0
	}
	size, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return size >> 30
}

// TooMuch is true when an open lab leaves less than a third of the memory of
// the computer for everything else.
func TooMuch(o *state.Open, host int) bool { return host > 0 && 3*OpenMemory(o) > 2*host }

var (
	stepPause    = progress.Step{ID: "pause", Title: "Stop the VMs of the other lab", Estimate: 5 * time.Second}
	stepNode     = progress.Step{ID: "open-node", Estimate: 90 * time.Second}
	stepOpenVMs  = progress.Step{ID: "open-vms", Estimate: 20 * time.Second}
	stepOpenInit = progress.Step{ID: "open-init", Title: "Create the cluster", Estimate: 40 * time.Second}
	stepTools    = progress.Step{ID: "open-tools", Estimate: 60 * time.Second}
	stepOpenWait = progress.Step{ID: "open-wait", Title: "Wait for the cluster", Estimate: 40 * time.Second, Containers: true}
)

// of gives a step its own time for each size of the lab.
func of(s progress.Step, o *state.Open) progress.Step {
	s.ID += fmt.Sprintf("-%d-%d", o.Masters, o.Workers)
	if o.Tools != "" {
		s.ID += "-" + strings.ReplaceAll(o.Tools, ",", "-")
	}
	return s
}

// pause finds the running VMs of the lab that the user leaves, and the step
// that stops them. Both labs use the same port of the computer.
func (l *Lab) pause(ctx context.Context, open bool) (steps []progress.Step, stop func() error, err error) {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for n, status := range statuses {
		if status == "Running" && strings.HasPrefix(n, openPrefix) == open {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return nil, func() error { return nil }, nil
	}
	return []progress.Step{stepPause}, func() error {
		l.begin(stepPause.ID)
		if err := each(names, func(n string) error { return l.Lima.Stop(ctx, n) }); err != nil {
			return err
		}
		return l.done()
	}, nil
}

// OpenWhole is true when the open lab is complete, running or not.
func (l *Lab) OpenWhole(ctx context.Context) (bool, error) {
	st, err := l.Store.Load()
	if err != nil || st.Open == nil || !st.Open.Ready {
		return false, err
	}
	statuses, err := l.Lima.Statuses(ctx)
	for _, n := range OpenNodes(st.Open) {
		if statuses[n.Name] == "" {
			return false, err
		}
	}
	return true, err
}

// OpenAgain starts the open lab as the user left it.
func (l *Lab) OpenAgain(ctx context.Context) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	steps, stop, err := l.pause(ctx, false)
	if err != nil {
		return err
	}
	start := l.openStartSteps(st.Open)
	if err := l.plan(slices.Concat(steps, start)...); err != nil {
		return err
	}
	if err := stop(); err != nil {
		return err
	}
	return l.openStart(ctx, st.Open, start)
}

// openStartSteps are the steps of openStart: the VMs, and then the cluster.
func (l *Lab) openStartSteps(o *state.Open) []progress.Step {
	start, again := of(stepStart, o), of(stepAgain, o)
	again.Title = stepOpenWait.Title
	if o.Empty {
		return []progress.Step{start}
	}
	return []progress.Step{start, again}
}

// openStart starts the VMs of the open lab that are stopped, and waits for
// what they had.
func (l *Lab) openStart(ctx context.Context, o *state.Open, steps []progress.Step) error {
	l.begin(steps[0].ID)
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	var stopped []string
	for _, n := range OpenNodes(o) {
		if statuses[n.Name] != "Running" {
			stopped = append(stopped, n.Name)
		}
	}
	if err := l.Lima.StartAll(ctx, stopped); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	if !o.Empty {
		l.begin(steps[1].ID)
		if len(stopped) > 0 {
			// The user can have broken the cluster, so this does not fail.
			if _, err := l.output(ctx, openFirst, returnScript, nil, "LIMIT=150", "PATIENCE=20"); err != nil {
				return err
			}
		}
		if err := l.done(); err != nil {
			return err
		}
	}
	return l.syncFrom(ctx, openFirst)
}

// OpenNew makes a clean open lab in the place of the one that there is.
func (l *Lab) OpenNew(ctx context.Context, o *state.Open) error {
	if err := ValidOpen(o); err != nil {
		return err
	}
	next := *o
	next.Ready, next.Fault = false, nil
	version := ""
	if !o.Empty {
		var err error
		if version, err = ParseVersion(o.Version); err != nil {
			return err
		}
		next.Version = version
	}
	steps, stop, err := l.pause(ctx, false)
	if err != nil {
		return err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	old := openVMs(statuses)
	if len(old) > 0 {
		steps = append(steps, stepRemove)
	}
	empty, err := l.baseReady(ctx, task.LabEmpty)
	if err != nil {
		return err
	}
	if !empty {
		steps = append(steps, stepVMs)
	}
	saved := false
	if !o.Empty {
		if saved, err = l.nodeBaseReady(ctx, version); err != nil {
			return err
		}
	}
	prepare := stepNode
	prepare.Title = "Prepare a node with Kubernetes " + version
	// The base with the packages comes from the empty one.
	if !o.Empty && !saved {
		steps = append(steps, prepare)
	}
	nodes := OpenNodes(o)
	vms := of(stepOpenVMs, o)
	vms.Title = fmt.Sprintf("Create %d VMs", len(nodes))
	if len(nodes) == 1 {
		vms.Title = "Create 1 VM"
	}
	steps = append(steps, vms)
	create, wait := of(stepOpenInit, o), of(stepOpenWait, o)
	tools := of(stepTools, o)
	if !o.Empty {
		steps = append(steps, create)
		if o.Tools != "" {
			tools.Title = "Add " + ToolNames(o.Tools)
			steps = append(steps, tools)
		}
		steps = append(steps, wait)
	}
	if err := l.plan(steps...); err != nil {
		return err
	}
	if err := stop(); err != nil {
		return err
	}

	// The state says first what the VMs are, and at the end that they are ready.
	if err := l.setOpen(&next); err != nil {
		return err
	}
	if len(old) > 0 {
		l.begin(stepRemove.ID)
		if err := l.deleteVMs(ctx, old); err != nil {
			return err
		}
		if err := l.done(); err != nil {
			return err
		}
	}
	if err := l.ensureBase(ctx, task.LabEmpty); err != nil {
		return err
	}
	if !o.Empty && !saved {
		if err := l.buildNodeBase(ctx, version); err != nil {
			return err
		}
	}
	l.begin(vms.ID)
	if err := l.bootOpen(ctx, &next, nodes); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	if !o.Empty {
		l.begin(create.ID)
		if err := l.openCluster(ctx, o, nodes); err != nil {
			return err
		}
		if err := l.done(); err != nil {
			return err
		}
		if o.Tools != "" {
			l.begin(tools.ID)
			if err := l.addTools(ctx, o, nodes); err != nil {
				return err
			}
			if err := l.done(); err != nil {
				return err
			}
		}
		l.begin(wait.ID)
		if err := l.waitCluster(ctx, openFirst); err != nil {
			return err
		}
		if err := l.done(); err != nil {
			return err
		}
	}
	next.Ready = true
	if err := l.setOpen(&next); err != nil {
		return err
	}
	return l.syncFrom(ctx, openFirst)
}

// OpenDelete removes the VMs of the open lab. The rest stays.
func (l *Lab) OpenDelete(ctx context.Context) error {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	step := stepDelete
	step.Title = "Delete the VMs of the open lab"
	if err := l.plan(step); err != nil {
		return err
	}
	l.begin(step.ID)
	if err := l.deleteVMs(ctx, openVMs(statuses)); err != nil {
		return err
	}
	// The kubeconfig of the host can be the one of this cluster.
	if statuses[controlPlane] != "Running" {
		if err := os.Remove(l.Kubeconfig()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := l.setOpen(nil); err != nil {
		return err
	}
	return l.done()
}

func (l *Lab) setOpen(o *state.Open) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	st.Open = o
	return l.Store.Save(st)
}

// openVMs are the VMs of any open lab, also of one that did not finish.
func openVMs(statuses map[string]string) []string {
	var names []string
	for n := range statuses {
		if strings.HasPrefix(n, openPrefix) || strings.HasPrefix(n, "base-"+nodeBase) && strings.HasSuffix(n, "-new") {
			names = append(names, n)
		}
	}
	return names
}

func (l *Lab) nodeBaseReady(ctx context.Context, version string) (bool, error) {
	st, err := l.Store.Load()
	if err != nil {
		return false, err
	}
	kind := nodeKind(version)
	want, err := l.fingerprint(kind)
	if err != nil {
		return false, err
	}
	statuses, err := l.Lima.Statuses(ctx)
	return st.Bases[kind] == want && statuses[nodeBaseVM(version)] == "Stopped", err
}

// buildNodeBase installs Kubernetes once, for all the nodes of an open lab.
func (l *Lab) buildNodeBase(ctx context.Context, version string) error {
	l.begin(stepNode.ID)
	t, err := l.Task(clusterTask)
	if err != nil {
		return err
	}
	name := nodeBaseVM(version)
	making := name + "-new"
	if err := l.deleteVMs(ctx, []string{name, making}); err != nil {
		return err
	}
	if err := l.Lima.Clone(ctx, baseName(task.LabEmpty, Nodes[1]), making); err != nil {
		return err
	}
	if err := l.Lima.Start(ctx, making); err != nil {
		return err
	}
	// The first step of the task prepares a node, and it is the same here.
	for _, body := range []string{t.Solution[0].Body, openImagesScript} {
		if _, err := l.output(ctx, making, body, nil, "K8S_MINOR="+version); err != nil {
			return err
		}
	}
	if err := l.Lima.Stop(ctx, making); err != nil {
		return err
	}
	if err := l.Lima.Rename(ctx, making, name); err != nil {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Bases[nodeKind(version)], err = l.fingerprint(nodeKind(version)); err != nil {
		return err
	}
	if err := l.Store.Save(st); err != nil {
		return err
	}
	return l.done()
}

// bootOpen clones the VMs, starts them, and gives each one its identity.
func (l *Lab) bootOpen(ctx context.Context, o *state.Open, nodes []OpenNode) error {
	clean := baseName(task.LabEmpty, Nodes[1])
	names := make([]string, len(nodes))
	var hosts strings.Builder
	for i, n := range nodes {
		names[i] = n.Name
		fmt.Fprintf(&hosts, `%s %s\n`, n.Address, n.Name)
	}
	err := each(nodes, func(n OpenNode) error {
		from, options := clean, []string{}
		if !o.Empty && n.Role != "balancer" {
			from = nodeBaseVM(o.Version)
		}
		if n.Role == "balancer" {
			options = append(options, "--memory", strconv.Itoa(lbMemory))
		} else if m := NodeMemory(o); m != nodeMemory {
			options = append(options, "--memory", strconv.Itoa(m))
		}
		// Only one VM gives its API to the computer: they would use the same port.
		if n.Name != endpoint(nodes) {
			options = append(options, "--set", ".portForwards |= map(select(.guestPort != 6443))")
		}
		return l.Lima.Clone(ctx, from, n.Name, options...)
	})
	if err != nil {
		return err
	}
	if err := l.Lima.StartAll(ctx, names); err != nil {
		return err
	}
	return each(nodes, func(n OpenNode) error {
		_, err := l.output(ctx, n.Name, openNodeScript, nil, "NODE="+n.Name, "NODE_IP="+n.Address, "HOSTS="+hosts.String())
		return err
	})
}

// endpoint is the VM that answers for the API of the cluster.
func endpoint(nodes []OpenNode) string {
	if nodes[0].Role == "balancer" {
		return nodes[0].Name
	}
	return openFirst
}

// openCluster runs kubeadm on every node.
func (l *Lab) openCluster(ctx context.Context, o *state.Open, nodes []OpenNode) error {
	var masters, workers []OpenNode
	var addresses []string
	for _, n := range nodes {
		switch n.Role {
		case "master":
			masters, addresses = append(masters, n), append(addresses, n.Address)
		case "worker":
			workers = append(workers, n)
		}
	}
	address, network, count := "", "calico", 0
	if hasCilium(o.Tools) {
		network = "none"
	}
	joined := func(name string) {
		count++
		l.Progress.Count(count, len(masters)+len(workers))
		l.Progress.Detail(name)
	}
	l.Progress.Detail(openFirst)
	if len(masters) > 1 {
		address = openBalancer + ":6443"
		if _, err := l.output(ctx, openBalancer, openBalancerScript, nil, "MASTERS="+strings.Join(addresses, " ")); err != nil {
			return err
		}
	}
	out, err := l.output(ctx, openFirst, openInitScript, nil, "NODE_IP="+masters[0].Address, "ENDPOINT="+address, "API="+nodes[0].Address, "NETWORK="+network)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		return errors.New("kubeadm did not print the command to join a node")
	}
	join, key := lines[len(lines)-2], lines[len(lines)-1]
	joined(openFirst)
	// etcd takes one new member at a time.
	for _, n := range masters[1:] {
		if _, err := l.output(ctx, n.Name, openJoinScript, nil, "NODE_IP="+n.Address, "JOIN="+join, "KEY="+key); err != nil {
			return err
		}
		joined(n.Name)
	}
	if err := each(workers, func(n OpenNode) error {
		_, err := l.output(ctx, n.Name, openJoinScript, nil, "JOIN="+join, "KEY=")
		return err
	}); err != nil {
		return err
	}
	if len(workers) > 0 {
		count = len(masters) + len(workers) - 1
		joined(workers[len(workers)-1].Name)
	}
	if err := each(masters, func(n OpenNode) error {
		_, err := l.output(ctx, n.Name, openUserScript, nil)
		return err
	}); err != nil {
		return err
	}
	if len(workers) == 0 {
		// Without workers, the Pods of the user run on the masters.
		_, err = l.output(ctx, openFirst, "kubectl taint nodes --all node-role.kubernetes.io/control-plane:NoSchedule- >&2", nil)
	}
	return err
}

// Reachable lists the VMs that the user can open a shell in.
func (l *Lab) Reachable() ([]string, error) {
	st, err := l.Store.Load()
	if err != nil {
		return nil, err
	}
	names := slices.Clone(Nodes)
	for _, n := range OpenNodes(st.Open) {
		names = append(names, n.Name)
	}
	return names, nil
}
