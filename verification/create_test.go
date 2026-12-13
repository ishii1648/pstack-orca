package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	t.Run("one-call", func(t *testing.T) { tryCreate(t, false, "claude") })
	t.Run("resume", func(t *testing.T) { tryCreate(t, true, "claude") })
	t.Run("codex-fixture", func(t *testing.T) { tryCreate(t, true, "codex") })
}

func tryCreate(t *testing.T, interrupted bool, agent string) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	must(err)
	t.Setenv("HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	repo := home + "/shop"
	command(home, "git", "init", "-q", repo)
	root := os.Getenv("PSTACK_ORCA_TEST_ROOT")
	if root == "" {
		root = "../plugins/pstack-orca"
	}
	root, err = filepath.Abs(root)
	must(err)
	t.Setenv("PLUGIN_ROOT", root)
	must(os.WriteFile(home+"/claude", []byte(`#!/bin/sh
test "$*" = "plugin list --json" || exit 2
printf '[{"id":"pstack-orca@pstack-orca","version":"0.3.1","enabled":true,"installPath":"%s"}]' "$PLUGIN_ROOT"
`), 0700))
	must(os.WriteFile(home+"/codex", []byte(`#!/bin/sh
test "$*" = "plugin list --json --marketplace pstack-orca" || exit 2
printf '{"installed":[{"pluginId":"pstack-orca@pstack-orca","version":"0.3.1","enabled":true,"source":{"path":"%s"}}]}' "$PLUGIN_ROOT"
`), 0700))
	must(os.WriteFile(home+"/orca", []byte(`#!/bin/sh
set -eu
case "$*" in
 "bot list --environment local --json") cat "$HOME/list";;
 "bot create --offer "*)
 printf '%s\n' "$@" >> "$HOME/offers"
 if test -f "$HOME/accept"; then
  mkdir -p "$HOME/.orca/bots/shop"
  cp "$HOME/bot" "$HOME/.orca/bots/shop/bot.json"
  sed -n '/^--purpose$/{n;p;}' "$HOME/offers" > "$HOME/.orca/bots/shop/SOUL.md"
  cp "$HOME/accepted" "$HOME/list"
 fi
 echo '{"ok":true,"result":{"offered":true}}';;
 *) exit 8;;
esac
`), 0700))
	homeBot := object{"name": "Origin", "id": "origin", "agent": agent, "self": true}
	target := object{"name": "Shop", "id": "shop", "agent": agent}
	list := func(rows ...object) []byte { return encode(object{"ok": true, "result": object{"bots": rows}}) }
	write(home+"/list", list(homeBot))
	write(home+"/accepted", list(homeBot, target))
	write(home+"/bot", encode(target))
	args := []string{"--name", "Shop", "--repo", "~/shop", "--agent", agent}
	run := func(ok bool, a ...string) {
		t.Helper()
		cmd := exec.Command("pstack-orca", append([]string{"create"}, a...)...)
		out, e := cmd.CombinedOutput()
		if (e == nil) != ok || ok && !strings.Contains(string(out), `"status":"configured"`) {
			t.Fatalf("%v %s %v", a, out, e)
		}
	}
	for _, bad := range [][]string{
		nil, args[:4], append(args, "--new"), append(args, "--agent", agent),
		append(args, "--apply", "abc"), {"作成して"},
		{"--name", "Shop", "--unknown", "~/shop", "--agent", agent},
		{"--name", "Shop", "--name", "Shop", "--agent", agent},
		{"--name", "Shop;echo", "--repo", "~/shop", "--agent", agent},
		{"--name", "--repo", "--repo", "~/shop", "--agent", agent},
		{"--name", "Shop", "--repo", "~/shop", "--agent", "other"},
	} {
		run(false, bad...)
	}
	write(home+"/list", list())
	run(false, args...)
	if _, err := os.Stat(home + "/.pstack-orca"); !os.IsNotExist(err) {
		t.Fatal("wrote before validation")
	}
	write(home+"/list", list(homeBot, target))
	run(false, args...)
	write(home+"/list", list(homeBot))
	if interrupted {
		c := exec.Command("pstack-orca", append([]string{"create"}, args...)...)
		stderr, err := c.StderrPipe()
		must(err)
		must(c.Start())
		msg, err := bufio.NewReader(stderr).ReadString('\n')
		if err != nil || !strings.Contains(msg, "Create bot") {
			t.Fatal(msg, err)
		}
		must(c.Process.Kill())
		_ = c.Wait()
		dir := home + "/.orca/bots/shop"
		must(os.MkdirAll(dir, 0700))
		write(dir+"/bot.json", encode(target))
		write(home+"/list", list(homeBot, target))
		write(dir+"/SOUL.md", []byte("not from this offer"))
		run(false, args...)
		if string(read(dir+"/SOUL.md")) != "not from this offer" {
			t.Fatal("unrelated bot changed")
		}
		purpose := strings.Split(strings.Split(string(read(home+"/offers")), "--purpose\n")[1], "\n")[0]
		write(dir+"/SOUL.md", []byte(purpose+"\n"))
		write(home+"/list", list(object{"id": "other", "name": "Other", "self": true, "agent": agent}, target))
		run(false, args...)
		write(home+"/list", list(homeBot, target))
	} else {
		write(home+"/accept", []byte("fixture"))
	}
	run(true, args...)
	path := home + "/.orca/bots/shop/SOUL.md"
	first := string(read(path))
	if !strings.Contains(first, `"project":{"proto":true,"pr":false}`) || !strings.Contains(first, repo) || !strings.Contains(first, "読み取りと報告のみ") {
		t.Fatal(first)
	}
	run(true, args...)
	run(false, "--name", "Another", "--repo", "~/shop", "--agent", agent)
	run(false, "--name", "Shop", "--repo", home, "--agent", agent)
	run(false, "--name", "Shop", "--repo", "~/shop", "--repo", "~/shop")
	if string(read(path)) != first || strings.Count(string(read(home+"/offers")), "--offer\n") != 1 {
		t.Fatal("replayed")
	}
}
