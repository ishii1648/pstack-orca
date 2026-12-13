package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func run(args []string) (response, error) {
	usage := errors.New("usage: pstack-orca event STATE | local STATE [--start REQUEST] | wait-status ITEM REGISTRATION")
	if len(args) < 2 {
		return response{}, usage
	}
	path, err := filepath.Abs(args[1])
	if err != nil {
		return response{}, err
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	} else if os.IsNotExist(err) {
		dir, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			return response{}, err
		}
		path = filepath.Join(dir, filepath.Base(path))
	} else {
		return response{}, err
	}
	switch args[0] {
	case "event":
		if len(args) == 2 {
			return update(path, os.Stdin, false)
		}
	case "local":
		if len(args) == 2 {
			return deliver(path)
		}
		if len(args) == 4 && args[2] == "--start" {
			f, err := os.Open(args[3])
			if err != nil {
				return response{}, err
			}
			defer f.Close()
			return update(path, f, true)
		}
	}
	return response{}, usage
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "init" || os.Args[1] == "doctor") {
		if err := setup(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "wait-status" {
		status := "unknown"
		if len(os.Args) == 4 {
			status = waitStatus(os.Args[2], os.Args[3])
		}
		fmt.Println(status)
		os.Exit(map[string]int{"ended": 0, "active": 1, "unknown": 2}[status])
	}
	r, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Rejected:", err)
		os.Exit(2)
	}
	if err = json.NewEncoder(os.Stdout).Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
