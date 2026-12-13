package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "cli")
	must(err)
	bin := os.Getenv("PSTACK_ORCA_TEST_BIN")
	if bin == "" {
		bin = filepath.Join(dir, "pstack-orca")
		command("..", "go", "build", "-o", bin, "./cmd/pstack-orca")
	} else {
		require(filepath.IsAbs(bin), "absolute binary required")
		must(os.Symlink(bin, filepath.Join(dir, "pstack-orca")))
	}
	must(os.Setenv("PATH", dir+":"+os.Getenv("PATH")))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestSetup(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	must(err)
	t.Setenv("HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	for _, key := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		t.Setenv(key, "")
		must(os.Unsetenv(key))
	}
	command(home, "git", "init", "-q")
	root := os.Getenv("PSTACK_ORCA_TEST_ROOT")
	if root == "" {
		root = "../plugins/pstack-orca"
	}
	skill, err := filepath.Abs(filepath.Join(root, "skills/poteto-mode/SKILL.md"))
	must(err)
	must(os.Symlink("/usr/bin/true", home+"/claude"))
	must(os.WriteFile(home+"/orca", []byte(`#!/bin/sh
set -eu
case "$*" in
 "bot list --environment local --json") cat "$HOME/list";;
 "bot create --offer "*)
 printf '%s\n' "$@" >> "$HOME/offers"
 echo '{"ok":true,"result":{"offered":true}}';;
 *) exit 8;;
esac
`), 0700))
	owner := object{"id": "base", "name": "Home", "self": true}
	target := object{"id": "added", "name": "My Bot", "agent": "claude"}
	list := func(rows ...object) { write(home+"/list", encode(object{"ok": true, "result": object{"bots": rows}})) }
	run := func(status string, flags ...string) object {
		t.Helper()
		args := append([]string{flags[0], "--agent", "claude", "--repo", home, "--skill", skill, "--name", "My Bot"}, flags[1:]...)
		c := exec.Command("pstack-orca", args...)
		out, err := c.CombinedOutput()
		if status == "reject" {
			if err == nil || c.ProcessState.ExitCode() != 2 {
				t.Fatalf("%v: expected rejection, got %s", flags, out)
			}
			t.Logf("%v rejected: %s", flags, out)
			return nil
		}
		if err != nil || decode(out)["status"] != status {
			t.Fatalf("%v want %s: %s", flags, status, out)
		}
		return decode(out)
	}
	list(owner, target)
	run("reject", "init", "--new")
	list(object{"name": "Home", "id": "base"})
	run("reject", "init", "--new")
	list(owner)
	run("offered", "init", "--new")
	run("awaiting_create", "init", "--new")
	run("reject", "init", "--new", "--pr")
	card := string(read(home + "/offers"))
	if strings.Count(card, "--offer\n") != 1 || strings.Contains(card, "--worktree") || !strings.Contains(card, "--agent\nclaude\n") || !strings.Contains(card, "poteto-mode") || !strings.Contains(card, home) {
		t.Fatal(card)
	}
	dir := home + "/.orca/bots/different-slug"
	must(os.MkdirAll(dir, 0700))
	path := dir + "/SOUL.md"
	original := "# My Bot\n\nRead and report only.\n"
	write(path, []byte(original))
	write(dir+"/bot.json", encode(target))
	list(owner, target)
	run("reject", "init", "--new")
	run("reject", "init", "--id", "base")
	list(owner, object{"name": "My Bot", "id": "added", "server": object{"name": "remote"}})
	run("reject", "init", "--id", "added")
	list(owner, target)
	write(dir+"/bot.json", encode(owner))
	run("reject", "init", "--id", "added")
	write(dir+"/bot.json", encode(target))
	list(owner, target, object{"id": "duplicate", "name": "MY BOT"})
	run("reject", "init", "--new")
	list(owner, target)
	purpose := strings.Split(strings.Split(card, "--purpose\n")[1], "\n")[0]
	does := strings.Split(strings.Split(card, "--does\n")[1], "\n")[0]
	original = "# My Bot\n\n" + purpose + "\n\n## How I work\n\n- Does: " + does + "\n\n## Never\n\n- Read and report only.\n"
	write(path, []byte(original))
	preview := run("created", "init", "--new")
	if string(read(path)) != original {
		t.Fatal("preview modified SOUL")
	}
	result := run("configured", "init", "--new", "--apply", preview.str("apply"))
	conf := result.child("config")
	if conf.str("state") != home+"/.pstack-orca/added" || conf.str("skill") != skill || conf.child("project")["proto"] != true || conf.child("project")["pr"] != false {
		t.Fatal(conf)
	}
	saved := string(read(path))
	if !strings.HasPrefix(saved, original) || !strings.Contains(saved, "poteto-mode") || !strings.Contains(saved, home) {
		t.Fatal(saved)
	}
	info, err := os.Stat(path)
	must(err)
	run("configured", "doctor", "--id", "added")
	run("configured", "init", "--new")
	after, err := os.Stat(path)
	must(err)
	if !os.SameFile(info, after) || string(read(path)) != saved || string(read(home+"/offers")) != card {
		t.Fatal("unexpected rewrite or reoffer")
	}
	if !strings.Contains(saved, "Human Gate の初期値") || !strings.Contains(card, "オーナーが許可するまで") {
		t.Fatal("new terminology missing")
	}
	for _, label := range []string{"Task Bot", "Project Bot"} {
		legacy := strings.ReplaceAll(saved, "Human Gate", "Gate")
		legacy = strings.ReplaceAll(legacy, "Task Bot", label)
		write(path, []byte(legacy))
		run("configured", "doctor", "--id", "added")
		run("configured", "init", "--new")
		if string(read(path)) != legacy || string(read(home+"/offers")) != card {
			t.Fatal("legacy configuration rewritten or duplicate proposal")
		}
		write(path, []byte(strings.Replace(legacy, "Gate の初期値", "Gate の変更", 1)))
		run("reject", "doctor", "--id", "added")
	}
	write(path, []byte(saved))
	run("reject", "doctor", "--id", "added", "--pr")
	run("reject", "doctor", "--id", "added", "--skill", filepath.Dir(filepath.Dir(skill))+"/missing/../poteto-mode/SKILL.md")
	state := conf.str("state")
	must(os.Rename(state, state+".lost"))
	run("reject", "doctor", "--id", "added")
	run("reject", "init", "--id", "added", "--apply", "invalid")
	must(os.Rename(state+".lost", state))
	write(path, []byte(saved+"project={\"proto\":false}\n"))
	run("reject", "doctor", "--id", "added")
	run("reject", "init", "--id", "added", "--pr")
	write(path, []byte(saved))
	plan := run("review", "init", "--id", "added", "--pr")
	write(path, []byte(saved+"owner note\n"))
	run("reject", "init", "--id", "added", "--pr", "--apply", plan.str("apply"))
	plan = run("review", "init", "--id", "added", "--pr")
	run("configured", "init", "--id", "added", "--pr", "--apply", plan.str("apply"))
	run("configured", "doctor", "--id", "added", "--pr")
	run("reject", "init", "--new")
	changed := string(read(path))
	if strings.Count(changed, "pstack-orca:begin") != 1 || !strings.HasSuffix(changed, "owner note\n") || !strings.HasPrefix(changed, original) {
		t.Fatal(changed)
	}
	write(path, []byte(changed+"<!-- pstack-orca:begin -->"))
	run("reject", "init", "--id", "added")
	must(os.Rename(path, path+".bak"))
	must(os.Symlink(path+".bak", path))
	run("reject", "init", "--id", "added")
	must(os.Remove(path))
	write(path, []byte(original))
	plan = run("review", "init", "--id", "added")
	run("configured", "init", "--id", "added", "--apply", plan.str("apply"))
	run("configured", "doctor", "--id", "added")
	run("reject", "doctor", "--id", "added", "--agent", "unknown")
	list(owner, object{"id": "added", "name": "My Bot", "agent": "codex"})
	run("reject", "init", "--id", "added")
	list(owner, target)
	run("reject", "init", "--id", "added", "--skill", home+"/project-bot/SKILL.md")
}
