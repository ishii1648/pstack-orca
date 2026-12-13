package handoff

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestShort(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GIT_DIR", "")
	t.Setenv("GIT_WORK_TREE", "")
	os.Unsetenv("GIT_DIR")
	os.Unsetenv("GIT_WORK_TREE")
	repo := filepath.Join(home, "shop")
	bot := filepath.Join(home, ".orca", "bots", "source")
	for _, path := range []string{repo, bot} {
		if err := exec.Command("git", "init", "-q", path).Run(); err != nil {
			t.Fatal(err)
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	change := func(dir string) {
		t.Helper()
		if e := os.Chdir(dir); e != nil {
			t.Fatal(e)
		}
	}
	sub := filepath.Join(repo, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	change(sub)
	text := "  --project 'hello' $(date)\n次の行\n"
	q, err := parse([]string{text})
	if err != nil || q.Mode != "standalone" || q.Task != text || q.Repo != repo {
		t.Fatal(q, err)
	}
	same, err := parse([]string{"--repo", repo, text})
	if err != nil || same != q {
		t.Fatal(same, err)
	}
	p, err := parse([]string{"--project"})
	if err != nil || p.Mode != "project" || p.Task != "" || p.Name != "shop" {
		t.Fatal(p, err)
	}
	with, err := parse([]string{"--project", text})
	if err != nil || p.ID != with.ID || with.Task != text {
		t.Fatal(with, err)
	}
	for _, args := range [][]string{nil, {"--project", " "}, {"--project", "--project"}, {"--unknown"}, {"a", "b"}, {"--repo", repo, "--repo", repo, text}, {"--repo", bot, text}} {
		if _, e := parse(args); e == nil {
			t.Fatal(args)
		}
	}
	for _, dir := range []string{home, bot} {
		change(dir)
		if _, e := parse([]string{text}); e != needRepo {
			t.Fatal(e)
		}
		if got, e := parse([]string{text, "--repo", repo}); e != nil || got != q {
			t.Fatal(got, e)
		}
	}
}

func TestCurrentBot(t *testing.T) {
	a := bot{ID: "a", Agent: "claude"}
	b := bot{ID: "b", Agent: "codex", Self: true}
	t.Setenv("PSTACK_ORCA_BOT", "a")
	if got, ids, err := currentBot([]bot{a, b}); err != nil || got.ID != "b" || len(ids) != 2 {
		t.Fatal(got, ids, err)
	}
	for _, bots := range [][]bot{
		nil, {a}, {a, {ID: "b", Agent: "codex"}},
		{b, {ID: "c", Agent: "claude", Self: true}},
		{b, b}, {{Self: true, Agent: "claude"}},
		{{ID: "b", Self: true, Agent: "codex", Paused: true}},
		{{ID: "b", Self: true, Agent: "codex", Server: []byte("{}")}},
		{{ID: "b", Self: true, Agent: "other"}},
	} {
		if _, _, err := currentBot(bots); err != needHome {
			t.Fatal(bots, err)
		}
	}
}
