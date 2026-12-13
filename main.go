package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "init" && os.Args[1] != "doctor") {
		fmt.Fprintln(os.Stderr, "expected init or doctor")
		os.Exit(2)
	}
	if err := setup(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
