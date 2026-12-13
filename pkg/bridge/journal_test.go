package bridge

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestPrivateNotes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	n := note{Repo: "/shop", Bot: "bot", Request: "request", Key: "verify", Revision: "v1", Item: 9, Version: 3, Decision: "unit", Basis: "sensor", Assumption: "local", Result: "verified"}
	var writers sync.WaitGroup
	for j := 0; j < 8; j++ {
		writers.Add(1)
		go func() {
			defer writers.Done()
			if err := n.store(); err != nil {
				t.Error(err)
			}
		}()
	}
	writers.Wait()
	dir := filepath.Join(home, ".pstack-orca-decisions", digest(n.Repo))
	list, err := os.ReadDir(dir)
	if err != nil || len(list) != 1 {
		t.Fatalf("notes %v %v", list, err)
	}
	info, err := list[0].Info()
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("not private")
	}
	n.Result = "conflict"
	if n.store() == nil {
		t.Fatal("overwrote prior decision")
	}
	n.Repo = "/second"
	if err := os.Symlink(dir, filepath.Join(filepath.Dir(dir), digest(n.Repo))); err != nil {
		t.Fatal(err)
	}
	if n.store() == nil {
		t.Fatal("cross-project symlink")
	}
}

func TestPendingGateRecovery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	q := request{Repo: home, Key: "test", Journal: true}
	ops := []string{"start", "on", "off", "prototype", "local"}
	if err := stageGates("bot", q, ops); err != nil {
		t.Fatal(err)
	}
	if stageGates("bot", q, ops) == nil {
		t.Fatal("second reservation")
	}
	if attachGates("bot", q, 9, record{PR: true}) == nil {
		t.Fatal("gate drift")
	}
	for j := 0; j < 2; j++ {
		if err := attachGates("bot", q, 9, record{Proto: true}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcise(t *testing.T) {
	for _, unsafe := range []string{"", "multi\nline", "token=sample", "Bearer example", "https://user:pass@example.org"} {
		if concise(unsafe) {
			t.Fatal("accepted unsafe field")
		}
	}
}
