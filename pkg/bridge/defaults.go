package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var unclear = errors.New("cannot determine Human Gate defaults: check the active Orca Bot and its SOUL.md")

func startArgs(ctx context.Context, args []string) ([]string, error) {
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
	if args[1] != "auto" && args[2] != "auto" {
		return args, nil
	}
	raw, err := exec.CommandContext(ctx, "orca", "bot", "list", "--environment", "local", "--json").Output()
	if err != nil {
		return nil, unclear
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil, unclear
	}
	soul, err := readSoul(filepath.Join(home, ".orca", "bots"), raw)
	if err != nil {
		return nil, err
	}
	return resolve(args, soul)
}

type identity struct{ ID, Name string }

// Only the active Bot's SOUL.md can provide defaults. Never use the task repo.
func readSoul(root string, raw []byte) (string, error) {
	return BotSoul(root, raw, "")
}

func BotSoul(root string, raw []byte, target string) (string, error) {
	var roster struct {
		OK     bool
		Result struct {
			Bots []struct {
				identity
				Self, Paused bool
				Server       json.RawMessage
			}
			Unreachable []json.RawMessage
		}
	}
	if json.Unmarshal(raw, &roster) != nil || !roster.OK || len(roster.Result.Unreachable) > 0 {
		return "", unclear
	}
	var self identity
	for _, b := range roster.Result.Bots {
		if (target == "" && !b.Self) || (target != "" && b.ID != target) {
			continue
		}
		if self.ID != "" || b.ID == "" || b.Name == "" || b.Paused || b.Server != nil {
			return "", unclear
		}
		self = b.identity
	}
	if self.ID == "" {
		return "", unclear
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return "", unclear
	}
	path := ""
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		dir := filepath.Join(root, d.Name())
		data, err := readRegular(filepath.Join(dir, "bot.json"))
		var local identity
		if err != nil || json.Unmarshal([]byte(data), &local) != nil || local.ID == "" || local.Name == "" {
			return "", unclear
		}
		if local.ID != self.ID {
			continue
		}
		if local != self || path != "" {
			return "", unclear
		}
		path = filepath.Join(dir, "SOUL.md")
	}
	return readRegular(path)
}

func readRegular(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", unclear
	}
	b, err := os.ReadFile(path)
	if err != nil || !utf8.Valid(b) {
		return "", unclear
	}
	return string(b), nil
}

func resolve(args []string, soul string) ([]string, error) {
	defaults := map[string]string{}
	for _, line := range strings.Split(soul, "\n") {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.Contains(lower, "pstack-orca:begin") || strings.Contains(lower, "pstack-orca:end") {
			return nil, unclear
		}
		if !strings.HasPrefix(lower, "pstack-orca.") && !strings.Contains(lower, "pstack-orca.pr") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || (key != "pstack-orca.proto" && key != "pstack-orca.pr") || (value != "on" && value != "off") || defaults[key] != "" {
			return nil, unclear
		}
		defaults[key] = value
	}
	for i, key := range []string{"pstack-orca.proto", "pstack-orca.pr"} {
		if args[i+1] != "auto" {
			continue
		}
		if v := defaults[key]; v != "" {
			args[i+1] = v
			args[i+3] += " (SOUL.md)"
		} else {
			args[i+1] = "on"
			args[i+3] += " (システム既定)"
		}
	}
	return args, nil
}
