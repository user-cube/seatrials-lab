package lab

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/user-cube/seatrials-lab/internal/state"
)

//go:embed tools/*.sh
var toolScripts embed.FS

// Tool is something that an open lab can have on top of the cluster.
type Tool struct {
	ID, Name string
	// Nodes, Masters and Cluster name the scripts of the folder tools: those
	// of every node, those of every master, and those that run once.
	Nodes, Masters, Cluster []string
	// Needs is another tool that this one does not work without.
	Needs string
	// Big is how much a tool counts for NodeMemory: 1 is some hundreds of MB.
	Big int
}

// Tools lists them in the order that they are installed: the network first.
var Tools = []Tool{
	{ID: "cilium", Name: "Cilium", Masters: []string{"cilium-cli"}, Cluster: []string{"cilium"}},
	{ID: "helm", Name: "Helm", Masters: []string{"helm"}},
	{ID: "metrics-server", Name: "metrics-server", Cluster: []string{"metrics-server"}},
	{ID: "storage", Name: "StorageClass", Cluster: []string{"storage"}},
	{ID: "gateway-api", Name: "Gateway API", Cluster: []string{"gateway-api"}},
	{ID: "traefik", Name: "Traefik", Cluster: []string{"traefik"}, Needs: "gateway-api"},
	{ID: "istio", Name: "Istio", Masters: []string{"istioctl"}, Cluster: []string{"istio"}, Big: 1},
	{ID: "falco", Name: "Falco", Nodes: []string{"falco"}},
	{ID: "gvisor", Name: "gVisor", Nodes: []string{"gvisor"}, Cluster: []string{"runtime-class"}},
	{ID: "kube-bench", Name: "kube-bench", Nodes: []string{"kube-bench"}},
	{ID: "trivy", Name: "Trivy", Masters: []string{"trivy"}},
	{ID: "bom", Name: "bom", Masters: []string{"bom"}},
	{ID: "argocd", Name: "Argo CD", Masters: []string{"argocd-cli"}, Cluster: []string{"argocd"}, Big: 1},
	{ID: "argo-rollouts", Name: "Argo Rollouts", Masters: []string{"argo-rollouts-cli"}, Cluster: []string{"argo-rollouts"}},
	{ID: "argo-workflows", Name: "Argo Workflows", Masters: []string{"argo-cli"}, Cluster: []string{"argo-workflows"}, Big: 2},
	{ID: "argo-events", Name: "Argo Events", Cluster: []string{"argo-events"}},
	{ID: "flux", Name: "Flux", Masters: []string{"flux-cli"}, Cluster: []string{"flux"}},
	{ID: "tekton", Name: "Tekton", Masters: []string{"tekton-cli"}, Cluster: []string{"tekton"}, Big: 1},
	{ID: "crossplane", Name: "Crossplane", Cluster: []string{"crossplane"}, Needs: "helm", Big: 1},
	{ID: "kyverno", Name: "Kyverno", Masters: []string{"kyverno-cli"}, Cluster: []string{"kyverno"}, Big: 1},
	{ID: "prometheus", Name: "Prometheus", Cluster: []string{"prometheus"}, Needs: "helm", Big: 1},
	{ID: "opentelemetry", Name: "OpenTelemetry", Cluster: []string{"opentelemetry"}},
	{ID: "backstage", Name: "Backstage", Cluster: []string{"backstage"}, Big: 1},
}

// Toolset names the tools of an exam.
type Toolset struct {
	Exams []string
	Tools string
}

// Toolsets lists them in the order of the screen.
var Toolsets = []Toolset{
	{[]string{"cka", "ckad"}, "helm,metrics-server,storage,gateway-api,traefik"},
	{[]string{"cks"}, "falco,gvisor,kube-bench,trivy,bom"},
	{[]string{"ckne"}, "cilium,gateway-api,istio"},
	{[]string{"ica"}, "helm,gateway-api,istio"},
	{[]string{"pca"}, "helm,prometheus"},
	{[]string{"cca"}, "cilium,gateway-api"},
	{[]string{"cgoa"}, "argocd,flux"},
	{[]string{"capa"}, "argocd,argo-rollouts,argo-workflows,argo-events"},
	{[]string{"kca"}, "helm,kyverno"},
	{[]string{"otca"}, "opentelemetry"},
	{[]string{"cba"}, "backstage"},
	{[]string{"cnpa", "cnpe"}, "helm,argocd,argo-rollouts,tekton,crossplane,kyverno,prometheus"},
}

// ParseTools reads a list of tools and exams, such as "cks,helm". The result
// has only tools, each one once and in the order of Tools.
func ParseTools(list string) (string, error) {
	var ids []string
	for _, id := range strings.FieldsFunc(strings.ToLower(list), func(r rune) bool { return r == ',' || r == ' ' }) {
		if i := slices.IndexFunc(Toolsets, func(s Toolset) bool { return slices.Contains(s.Exams, id) }); i >= 0 {
			ids = append(ids, strings.Split(Toolsets[i].Tools, ",")...)
			continue
		}
		if id == "lfcs" {
			return "", errors.New("the LFCS has no cluster: use --empty, without --tools, for Linux machines")
		}
		i := slices.IndexFunc(Tools, func(t Tool) bool { return t.ID == id })
		if i < 0 {
			return "", fmt.Errorf("there is no tool %q: use an exam (%s) or any of %s", id, strings.Join(toolExams(), ", "), strings.Join(toolIDs(), ", "))
		}
		ids = append(ids, id)
		if Tools[i].Needs != "" {
			ids = append(ids, Tools[i].Needs)
		}
	}
	var in []string
	for _, t := range Tools {
		if slices.Contains(ids, t.ID) {
			in = append(in, t.ID)
		}
	}
	return strings.Join(in, ","), nil
}

func toolExams() []string {
	var ids []string
	for _, s := range Toolsets {
		ids = append(ids, s.Exams...)
	}
	return ids
}

func toolIDs() []string {
	ids := make([]string, len(Tools))
	for i, t := range Tools {
		ids[i] = t.ID
	}
	return ids
}

// ToolsOf finds the tools of a list that ParseTools made.
func ToolsOf(list string) []Tool {
	ids := strings.Split(list, ",")
	var tools []Tool
	for _, t := range Tools {
		if slices.Contains(ids, t.ID) {
			tools = append(tools, t)
		}
	}
	return tools
}

// ToolNames writes a list for people, such as "Falco, Trivy".
func ToolNames(list string) string {
	var names []string
	for _, t := range ToolsOf(list) {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}

func hasCilium(list string) bool { return slices.Contains(strings.Split(list, ","), "cilium") }

// addTools runs the scripts of the tools. They do not wait for the Pods that
// they create: the last step of the lab waits for all of them.
func (l *Lab) addTools(ctx context.Context, o *state.Open, nodes []OpenNode) error {
	var every, masters, once []string
	for _, t := range ToolsOf(o.Tools) {
		every, masters, once = append(every, t.Nodes...), append(masters, t.Masters...), append(once, t.Cluster...)
	}
	run := func(node string, names []string) error {
		for _, name := range names {
			body, err := toolScripts.ReadFile("tools/" + name + ".sh")
			if err != nil {
				return err
			}
			l.Progress.Detail(name)
			// The load balancer has the address of the API, if there is one.
			if _, err := l.output(ctx, node, string(body), nil, "API="+nodes[0].Address); err != nil {
				return err
			}
		}
		return nil
	}
	err := each(nodes, func(n OpenNode) error {
		switch n.Role {
		case "master":
			return run(n.Name, slices.Concat(every, masters))
		case "worker":
			return run(n.Name, every)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return run(openFirst, once)
}
