package main

import (
	"fmt"
	"os"

	"github.com/ishii1648/pstack-orca/pkg/setup"
)

func main() {
	if err := setup.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
