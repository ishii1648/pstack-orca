package handoff

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreatedRootRequiresMatchingDestination(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".pstack-orca-handoffs")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	self := bot{ID: "current", Name: "Demo", Agent: "claude"}
	d := delivery{Request: request{ID: "r", Mode: "project", Name: self.Name, Repo: filepath.Join(home, "shop")}, Origin: "source", Agent: self.Agent, Token: strings.Repeat("a", 32), Before: []string{"source"}, Phase: "offered"}
	if err := exec.Command("git", "init", "-q", d.Request.Repo).Run(); err != nil {
		t.Fatal(err)
	}
	soul := d.purpose()
	check := func(record delivery, text string, ok bool) {
		t.Helper()
		if err := save(filepath.Join(dir, "r.json"), record); err != nil {
			t.Fatal(err)
		}
		got, err := createdRoot(home, self, text)
		if (err == nil) != ok || ok && got != d.Request.Repo {
			t.Fatalf("root %q, err %v", got, err)
		}
	}
	check(d, soul, true)
	check(d, soul+"\n"+soul, false)
	check(d, strings.ReplaceAll(soul, "shop", "other"), false)
	d.Phase = "confirmed"
	d.Target = "another"
	check(d, soul, false)
	d.Target = self.ID
	check(d, soul, true)
	check(d, "", false)
	d.Before = append(d.Before, self.ID)
	check(d, soul, false)
}

func TestDeclaredRemote(t *testing.T) {
	url := "https://github.com/example/shop"
	declaration := "- この Bot が担当する開発では、ドキュメントと実装のコミット先を " + url + " とする。"
	if got, err := declaredRemote(declaration); err != nil || got != url {
		t.Fatal(got, err)
	}
	for _, text := range []string{url, "- 参考 " + url, declaration + "\n" + declaration, "例: " + declaration, strings.Replace(declaration, "とする。", "としない。", 1)} {
		if got, _ := declaredRemote(text); got != "" {
			t.Fatal(text, got)
		}
	}
}
