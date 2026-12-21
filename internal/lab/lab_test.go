package lab

import (
	"strings"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

func TestHostKubeconfig(t *testing.T) {
	out, err := hostKubeconfig([]byte(`
apiVersion: v1
kind: Config
clusters: [{name: kubernetes, cluster: {server: "https://10.110.0.11:6443"}}]
contexts: [{name: kubernetes-admin@kubernetes, context: {cluster: kubernetes, user: admin}}]
current-context: kubernetes-admin@kubernetes
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{apiServer, "tls-server-name: kubernetes", "current-context: seatrials", "name: seatrials"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}
	if _, err := hostKubeconfig([]byte("clusters: []")); err == nil {
		t.Error("a kubeconfig without a cluster was accepted")
	}
}

// The text of the install task names the version, so it must follow K8sMinor.
func TestInstallTaskMatchesTheLab(t *testing.T) {
	all, err := task.Load(tasks.FS, Nodes)
	if err != nil {
		t.Fatal(err)
	}
	install, err := (&Lab{Tasks: all}).Task(clusterTask)
	if err != nil {
		t.Fatal(err)
	}
	if install.Lab != task.LabEmpty {
		t.Error("the cluster base is built on the empty lab")
	}
	if !strings.Contains(install.Statement, "**"+K8sMinor+"**") {
		t.Errorf("the statement does not name version %s", K8sMinor)
	}
	if !strings.Contains(install.Explanation, "calico/"+CalicoVersion+"/") {
		t.Errorf("the solution does not name Calico %s", CalicoVersion)
	}
	for _, address := range addresses {
		if !strings.Contains(string(nodeTemplate), address) || !strings.Contains(install.Statement, address) {
			t.Errorf("%s is missing in the VM template or in the statement", address)
		}
	}
}
