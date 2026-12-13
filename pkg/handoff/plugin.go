package handoff

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const Version = "0.6.0"

func installedSkill(agent string) (string, error) {
	if root := os.Getenv("PSTACK_ORCA_PLUGIN_ROOT"); root != "" {
		return skillPath(root, agent)
	}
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
	return skillPath(root, agent)
}
func skillPath(root, agent string) (string, error) {
	manifest, err := os.ReadFile(filepath.Join(root, "."+agent+"-plugin", "plugin.json"))
	var meta struct{ Name, Version string }
	if err != nil || json.Unmarshal([]byte(manifest), &meta) != nil || meta.Name != "pstack-orca" || meta.Version != Version {
		return "", errors.New("unexpected plugin manifest")
	}
	skill := filepath.Join(root, "skills/poteto-mode/SKILL.md")
	if !filepath.IsAbs(root) {
		return "", errors.New("absolute plugin path required")
	}
	_, err = os.Stat(skill)
	return skill, err
}
