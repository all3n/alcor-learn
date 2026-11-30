// Command alcor is the Alcor Learn server.
package main

import (
	"fmt"
	"os"

	"github.com/all3n/alcor-learn/server/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
