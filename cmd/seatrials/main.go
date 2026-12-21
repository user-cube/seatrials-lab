// Command seatrials runs hands-on CKA practice tasks on local virtual machines.
package main

import (
	"os"

	"github.com/user-cube/seatrials-lab/internal/cli"
)

func main() {
	os.Exit(cli.Main())
}
