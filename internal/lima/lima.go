// Package lima runs limactl. Every VM lives in its own LIMA_HOME, so the tool
// can never see or change the other VMs on the computer.
package lima

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Client talks to limactl.
type Client struct{ Home string }

func (c Client) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "limactl", args...)
	cmd.Env = append(os.Environ(), "LIMA_HOME="+c.Home)
	// Let limactl stop cleanly before it is killed.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 10 * time.Second
	return cmd
}

func (c Client) run(ctx context.Context, args ...string) error {
	if err := os.MkdirAll(c.Home, 0o700); err != nil {
		return err
	}
	// limactl leaves a background process with the same output open, so the
	// log goes to a file. A pipe would never close.
	log, err := os.CreateTemp("", "seatrials-limactl-*.log")
	if err != nil {
		return err
	}
	defer os.Remove(log.Name())
	defer log.Close()
	cmd := c.command(ctx, args...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		out, _ := os.ReadFile(log.Name())
		return fmt.Errorf("limactl %s: %w\n%s", args[0], err, Tail(string(out), 15))
	}
	return nil
}

// Installed fails with instructions when limactl is missing or too old.
func (c Client) Installed(ctx context.Context) error {
	out, err := c.command(ctx, "--version").Output()
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("Lima is not installed: see https://lima-vm.io/docs/installation/")
	}
	if err != nil {
		return err
	}
	fields := strings.Fields(string(out))
	version := fields[len(fields)-1]
	if strings.HasPrefix(version, "0.") || strings.HasPrefix(version, "1.") {
		return fmt.Errorf("Lima 2.0 or later is needed, this is %s", version)
	}
	return nil
}

// VM is a virtual machine as limactl lists it. Status is Running or Stopped,
// among others, and Memory is the most that it can use, in bytes.
type VM struct {
	Name, Status string
	Memory       int64
}

// Statuses maps the name of each VM to its status, such as Running or Stopped.
func (c Client) Statuses(ctx context.Context) (map[string]string, error) {
	all, err := c.List(ctx)
	if err != nil {
		return nil, err
	}
	statuses := map[string]string{}
	for _, vm := range all {
		statuses[vm.Name] = vm.Status
	}
	return statuses, nil
}

// List returns every VM of the tool.
func (c Client) List(ctx context.Context) ([]VM, error) {
	if _, err := os.Stat(c.Home); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	var stderr bytes.Buffer
	cmd := c.command(ctx, "list", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("limactl list: %w\n%s", err, stderr.String())
	}
	var all []VM
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var vm VM
		if err := dec.Decode(&vm); errors.Is(err, io.EOF) {
			return all, nil
		} else if err != nil {
			return nil, err
		}
		all = append(all, vm)
	}
}

// Create makes a VM from a template file, without starting it.
func (c Client) Create(ctx context.Context, name, template string, params map[string]string) error {
	args := []string{"create", "--tty=false", "--name", name}
	for k, v := range params {
		args = append(args, "--param", k+"="+v)
	}
	return c.run(ctx, append(args, template)...)
}

// Start boots a VM and waits until it is ready.
func (c Client) Start(ctx context.Context, name string) error {
	return c.run(ctx, "start", "--tty=false", name)
}

// StartAll boots the VMs together. The first one also starts the process of the
// shared network. The others wait for it: if they start at the same moment,
// Lima loses track of that process and leaves it running for ever.
func (c Client) StartAll(ctx context.Context, names []string) error {
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		if i == 1 {
			c.waitNetwork(ctx)
		}
		wg.Go(func() { errs[i] = c.Start(ctx, name) })
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (c Client) waitNetwork(ctx context.Context) {
	pid := filepath.Join(c.Home, "_networks", "user-v2", "usernet_user-v2.pid")
	for range 50 {
		if _, err := os.Stat(pid); err == nil || ctx.Err() != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Stop shuts a VM down.
func (c Client) Stop(ctx context.Context, name string) error {
	// Lima cuts the power of a VM that takes more than 30 seconds to stop. The
	// writes that are not on the disk at that moment are lost, so write them now.
	flush, cancel := context.WithTimeout(ctx, 10*time.Second)
	_ = c.run(flush, "shell", "--workdir", "/", name, "sync")
	cancel()
	err := c.run(ctx, "stop", name)
	if err == nil || ctx.Err() != nil {
		return err
	}
	// See Delete.
	if statuses, listErr := c.Statuses(ctx); listErr == nil && statuses[name] == "Stopped" {
		return nil
	}
	return err
}

// Clone copies a stopped VM. The options change the settings of the copy.
func (c Client) Clone(ctx context.Context, from, to string, options ...string) error {
	return c.run(ctx, append([]string{"clone", "--tty=false", from, to}, options...)...)
}

// Rename gives another name to a stopped VM.
func (c Client) Rename(ctx context.Context, from, to string) error {
	return c.run(ctx, "rename", "--tty=false", from, to)
}

// Delete removes a VM, running or not.
//
// After the last VM, limactl also stops the shared network. When two VMs go at
// the same moment, both commands try it, and the second one can fail because
// the network is already gone. Only the VM matters here.
func (c Client) Delete(ctx context.Context, name string) error {
	err := c.run(ctx, "delete", "--force", name)
	if err == nil || ctx.Err() != nil {
		return err
	}
	if _, statErr := os.Stat(filepath.Join(c.Home, name)); errors.Is(statErr, os.ErrNotExist) {
		return nil
	}
	return err
}

// Script runs a bash script as root in a VM. The script goes in through
// standard input, so it leaves no file behind. Standard output is returned,
// and standard error goes to stderr.
func (c Client) Script(ctx context.Context, name, script string, env []string, stderr io.Writer) (string, error) {
	args := []string{"shell", "--workdir", "/", name, "sudo", "env"}
	args = append(args, env...)
	args = append(args, "bash", "-s")
	cmd := c.command(ctx, args...)
	// The braces make bash read the whole script before it runs. Without
	// them, a command that reads standard input would eat the rest of it.
	cmd.Stdin = strings.NewReader("{\n" + script + "\nexit\n} </dev/null\n")
	var stdout bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return stdout.String(), err
}

// ShellCommand is the command that Shell runs, for a caller that controls the
// terminal.
func (c Client) ShellCommand(name string, command ...string) *exec.Cmd {
	cmd := exec.Command("limactl", append([]string{"shell", name}, command...)...)
	cmd.Env = append(os.Environ(), "LIMA_HOME="+c.Home)
	return cmd
}

// Shell opens an interactive shell in a VM, or runs a command there.
func (c Client) Shell(name string, command []string) error {
	cmd := c.ShellCommand(name, command...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// Tail returns the last n lines that are not empty.
func Tail(s string, n int) string {
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if line := strings.TrimRight(sc.Text(), " \r"); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines[max(0, len(lines)-n):], "\n")
}
