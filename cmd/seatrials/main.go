// Command seatrials runs hands-on practice tasks for the Kubernetes exams on local virtual machines.
package main

import (
	"os"

	"github.com/user-cube/seatrials-lab/internal/cli"
)

func main() {
	os.Exit(cli.Main())
}
