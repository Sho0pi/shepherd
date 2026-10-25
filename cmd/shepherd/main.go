package main

import (
	"fmt"
	"os"

	"github.com/sho0pi/shepherd/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "shepherd:", err)
		os.Exit(1)
	}
}
