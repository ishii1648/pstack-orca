package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ishii1648/pstack-orca/pkg/bridge"
	"github.com/ishii1648/pstack-orca/pkg/setup"
)

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			fmt.Println("0.2.0")
			return nil
		case "bridge":
			return bridge.Run(args[1:])
		case "init", "doctor":
			return setup.Run(args)
		}
	}
	return errors.New("usage: pstack-orca init|doctor|bridge|version")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
