package setup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const Version = "0.3.1"

var createUsage = errors.New("usage: pstack-orca create --name NAME --repo ABSOLUTE_PATH --agent claude|codex")
var namePattern = regexp.MustCompile(`^[\pL\pN][\pL\pN._-]*$`)
var pathPattern = regexp.MustCompile(`^~?/[\pL\pN._/-]+$`)

func parseCreate(args []string, home string) (project, error) {
	var p project
	flags := map[string]*string{"--name": &p.Bot.Name, "--repo": &p.Repo, "--agent": &p.Agent}
	if len(args) != 2*len(flags) {
		return p, createUsage
	}
	for i := 0; i < len(args); i += 2 {
		dest := flags[args[i]]
		if dest == nil {
			return p, createUsage
		}
		*dest = args[i+1]
		delete(flags, args[i])
	}
	if !namePattern.MatchString(p.Bot.Name) || !pathPattern.MatchString(p.Repo) || (p.Agent != "claude" && p.Agent != "codex") {
		return p, createUsage
	}
	if strings.HasPrefix(p.Repo, "~/") {
		p.Repo = filepath.Join(home, p.Repo[2:])
	}
	root, err := filepath.EvalSymlinks(p.Repo)
	if err != nil {
		return p, err
	}
	if !filepath.IsAbs(root) || strings.ContainsAny(root, "\r\n") {
		return p, createUsage
	}
	p.Repo = root
	p.Gates.Proto = true
	return p, nil
}

func installedSkill(agent string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := []string{"plugin", "list", "--json"}
	if agent == "codex" {
		args = append(args, "--marketplace", "pstack-orca")
	}
	out, err := exec.CommandContext(ctx, agent, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s plugin list: %w", agent, err)
	}
	type plugin struct {
		ID, PluginID, Version, InstallPath string
		Enabled                            bool
		ProjectEnabled                     *bool
		Source                             struct{ Path string }
	}
	var entries []plugin
	if agent == "codex" {
		var result struct{ Installed []plugin }
		err = json.Unmarshal(out, &result)
		entries = result.Installed
	} else {
		err = json.Unmarshal(out, &entries)
	}
	if err != nil {
		return "", err
	}
	root := ""
	for _, e := range entries {
		if e.ID != "pstack-orca@pstack-orca" && e.PluginID != "pstack-orca@pstack-orca" {
			continue
		}
		if root != "" || !e.Enabled || e.ProjectEnabled != nil && !*e.ProjectEnabled || e.Version != Version {
			return "", errors.New("ambiguous, disabled or incompatible pstack-orca plugin")
		}
		root = e.InstallPath
		if agent == "codex" && root == "" {
			root = e.Source.Path
		}
		if !filepath.IsAbs(root) {
			return "", errors.New("missing plugin directory")
		}
	}
	if root == "" {
		return "", errors.New("install and enable pstack-orca@pstack-orca " + Version)
	}
	manifest, err := regular(filepath.Join(root, "."+agent+"-plugin", "plugin.json"))
	var meta struct{ Name, Version string }
	if err != nil || json.Unmarshal([]byte(manifest), &meta) != nil || meta.Name != "pstack-orca" || meta.Version != Version {
		return "", errors.New("unexpected plugin manifest")
	}
	return filepath.Join(root, "skills/poteto-mode/SKILL.md"), nil
}

func originBot(bots map[botID]rosterBot, agent string) (botID, error) {
	var origin botID
	for _, b := range bots {
		if !b.Self {
			continue
		}
		if origin != "" || b.Server != nil || b.Paused || b.Agent != agent {
			return "", errors.New("expected one active local Home using " + agent)
		}
		origin = b.ID
	}
	if origin == "" {
		return "", errors.New("run create from an existing Orca Bot Home, not a standalone shell")
	}
	return origin, nil
}

func Create(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return errors.New("absolute HOME required")
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return err
	}
	p, err := parseCreate(args, home)
	if err != nil {
		return err
	}
	bots, err := inventory()
	if err != nil {
		return err
	}
	origin, err := originBot(bots, p.Agent)
	if err != nil {
		return err
	}
	p.Skill, err = installedSkill(p.Agent)
	if err != nil {
		return err
	}
	if err = p.dependencies(false); err != nil {
		return err
	}
	root := filepath.Join(home, ".pstack-orca")
	deadline := time.Now().Add(time.Minute)
	first := true
	for {
		match, err := p.match(bots)
		if err != nil {
			return err
		}
		if first || match.ID != "" {
			token, err := p.offer(root, bots, match, "", origin)
			if err != nil {
				return err
			}
			if match.ID != "" {
				p.Bot.ID = match.ID
				return p.install(home, root, "", token, false, true)
			}
			first = false
			fmt.Fprintln(os.Stderr, "Waiting for the owner to select Create bot in Orca.")
		}
		if time.Now().After(deadline) {
			return json.NewEncoder(os.Stdout).Encode(map[string]string{"status": "awaiting_create", "action": "Select Create bot on the existing card, then repeat the same command"})
		}
		time.Sleep(2 * time.Second)
		bots, err = inventory()
		if err != nil {
			return err
		}
		if current, e := originBot(bots, p.Agent); e != nil || current != origin {
			return errors.New("origin Home changed")
		}
	}
}
