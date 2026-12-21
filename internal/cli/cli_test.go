package cli

import (
	"slices"
	"testing"
)

func TestSSHPassesFlagsToTheNode(t *testing.T) {
	cmd := sshCmd()
	want := []string{"cka-w1", "systemctl", "enable", "--now", "-q", "kubelet"}
	if err := cmd.ParseFlags(want); err != nil {
		t.Fatal(err)
	}
	if got := cmd.Flags().Args(); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}
