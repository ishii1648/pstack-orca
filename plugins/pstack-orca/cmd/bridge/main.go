package main

import (
	"fmt"
	"os"

	"github.com/ishii1648/pstack-orca/plugins/pstack-orca/pkg/bridge"
)

func main() {
	if err := bridge.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
