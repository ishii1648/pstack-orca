package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ishii1648/pstack-orca/pkg/bridge"
	"github.com/ishii1648/pstack-orca/pkg/handoff"
)

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			fmt.Println(handoff.Version)
			return nil
		case "create", "offer", "receive":
			return handoff.Run(args)
		case "bridge":
			return bridge.Run(args[1:])
		}
	}
	return errors.New("usage: pstack-orca create|receive|bridge|version")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
