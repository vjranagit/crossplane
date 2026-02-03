package main

import (
	"fmt"
	"os"

	"github.com/vjranagit/crossplane/internal/cli"
)

var (
	version = "1.1.0"
	commit  = "dev"
)

func main() {
	fmt.Printf("Crossplane Provider v%s (commit: %s)\n", version, commit)
	fmt.Println("Enhanced fork with backup, drift detection, and validation\n")

	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
