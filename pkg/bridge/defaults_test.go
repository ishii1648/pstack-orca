package bridge

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDefaults(t *testing.T) {
	for _, tc := range []struct{ proto, pr, soul, wantProto, wantPR string }{
		{"auto", "auto", "ordinary text", "on", "off"},
		{"auto", "auto", "pstack-orca.pr=on", "on", "on"},
		{"auto", "auto", "pstack-orca.proto=off", "off", "off"},
		{"auto", "auto", "text\r\npstack-orca.proto=off\r\npstack-orca.pr=on\r\n", "off", "on"},
		{"off", "auto", "pstack-orca.proto=on\npstack-orca.pr=on", "off", "on"},
		{"auto", "off", "pstack-orca.proto=off\npstack-orca.pr=on", "off", "off"},
		{"on", "auto", "pstack-orca.proto=off", "on", "off"},
	} {
		got, err := resolve(tc.proto, tc.pr, tc.soul)
		if err != nil || !slices.Equal(got, []string{"start", tc.wantProto, tc.wantPR}) {
			t.Errorf("%+v: %v %v", tc, got, err)
		}
	}
	for _, bad := range []string{"pstack-orca.proto=off\npstack-orca.proto=on", "pstack-orca.pr=off\npstack-orca.pr=off", "pstack-orca.pr=maybe", "pstack-orca.ppr=off", "PSTACK-ORCA.PR=off", "<!-- pstack-orca:begin -->", "<!-- pstack-orca:end -->"} {
		if _, err := resolve("auto", "auto", bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, args := range [][]string{{"start", "off"}, {"start", "off", "no"}, {"start", "auto", "auto", "off"}} {
		if _, err := startArgs(context.Background(), args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestBotIdentity(t *testing.T) {
	root := t.TempDir()
	add := func(dir string) {
		t.Helper()
		if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
		for file, data := range map[string]string{"bot.json": `{"id":"one","name":"Test"}`, "SOUL.md": "pstack-orca.pr=on"} {
			if err := os.WriteFile(filepath.Join(root, dir, file), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("first")
	self := `{"id":"one","name":"Test","self":true}`
	check := func(rows string, ok bool) {
		t.Helper()
		s, err := readSoul(root, []byte(`{"ok":true,"result":{"bots":[`+rows+`]}}`))
		if (err == nil) != ok || ok && s != "pstack-orca.pr=on" {
			t.Fatalf("%s: %v", rows, err)
		}
	}
	check(self, true)
	check("", false)
	check(self+","+self, false)
	check(`{"id":"other","name":"Test","self":true}`, false)
	add("duplicate")
	check(self, false)
}
