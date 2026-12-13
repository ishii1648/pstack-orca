package bridge

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/ishii1648/pstack-orca/pkg/handoff"
)

const configName = ".pstack-orca.toml"

func startArgs(description string, args []string) ([]string, error) {
	if len(args) < 3 || args[1] != "--repo" {
		return nil, errors.New("usage: start --repo /absolute/git/root [PROTO PR [PROTO_REASON PR_REASON]]")
	}
	root, err := handoff.TargetRoot(args[2])
	if err != nil {
		return nil, err
	}
	// The initial handoff stores the canonical repo alongside the task.
	var receipt struct{ Repo, Task *string }
	if json.Unmarshal([]byte(description), &receipt) == nil && receipt.Repo != nil && receipt.Task != nil && *receipt.Repo != root {
		return nil, errors.New("target does not match the received Item")
	}
	gates, err := readGates(filepath.Join(root, configName))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", configName, err)
	}
	return resolve(gates, append([]string{"start"}, args[3:]...))
}

func readGates(path string) (map[string]bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular file")
	}
	var doc map[string]any
	if _, err := toml.DecodeFile(path, &doc); err != nil {
		return nil, err
	}
	value, exists := doc["human_gate"]
	if !exists {
		return nil, nil
	}
	table, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("human_gate must be a table")
	}
	gates := make(map[string]bool)
	for key, value := range table {
		if key != "prototype" && key != "pr_open" {
			return nil, fmt.Errorf("unknown human_gate key %q", key)
		}
		b, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("human_gate.%s must be true or false", key)
		}
		gates[key] = b
	}
	return gates, nil
}

func resolve(gates map[string]bool, args []string) ([]string, error) {
	if len(args) == 1 {
		args = []string{"start", "auto", "auto"}
	}
	if len(args) != 3 && len(args) != 5 {
		return nil, rejected
	}
	for _, v := range args[1:3] {
		if v != "auto" && v != "on" && v != "off" {
			return nil, rejected
		}
	}
	args = append([]string(nil), args...)
	if len(args) == 3 {
		args = append(args, "CLI 指定", "CLI 指定")
		for i, v := range args[1:3] {
			if v == "auto" {
				args[i+3] = "既定を維持"
			}
		}
	}
	for _, reason := range args[3:] {
		if strings.TrimSpace(reason) == "" || strings.ContainsAny(reason, "\r\n") {
			return nil, rejected
		}
	}

	for i, key := range []string{"prototype", "pr_open"} {
		if args[i+1] != "auto" {
			continue
		}
		args[i+1] = "on"
		if enabled, ok := gates[key]; ok {
			if !enabled {
				args[i+1] = "off"
			}
			args[i+3] += " (" + configName + " [human_gate]." + key + ")"
		} else {
			args[i+3] += " (システム既定)"
		}
	}
	return args, nil
}
