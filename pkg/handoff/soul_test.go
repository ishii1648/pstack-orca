package handoff

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBotIdentity(t *testing.T) {
	root := t.TempDir()
	add := func(dir string) {
		t.Helper()
		if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
		for file, data := range map[string]string{"bot.json": `{"id":"one","name":"Test"}`, "SOUL.md": "purpose"} {
			if err := os.WriteFile(filepath.Join(root, dir, file), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("first")
	check := func(target bot, ok bool) {
		t.Helper()
		s, err := botSoul(root, target)
		if (err == nil) != ok || ok && s != "purpose" {
			t.Fatalf("%v: %v", target, err)
		}
	}
	target := bot{ID: "one", Name: "Test"}
	check(target, true)
	check(bot{ID: "other", Name: "Test"}, false)
	check(bot{ID: "one", Name: "Other"}, false)
	add("duplicate")
	check(target, false)
}
