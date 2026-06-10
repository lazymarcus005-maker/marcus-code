package main

import (
	"os"

	"github.com/lazymarcus005/marcus-code/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
