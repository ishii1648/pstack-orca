package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ishii1648/pstack-orca/pkg/bridge"
)

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			fmt.Println("0.8.0-dev.2")
			return nil
		case "begin":
			return bridge.Begin(args[1:])
		case "history":
			return bridge.History(args[1:])
		case "bridge":
			return bridge.Run(args[1:])
		}
	}
	return errors.New("usage: pstack-orca begin|bridge|history|version")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
