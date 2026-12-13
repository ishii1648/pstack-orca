package bridge

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDefaults(t *testing.T) {
	for _, tc := range []struct{ proto, pr, soul, wantProto, wantPR string }{
		{"auto", "auto", "ordinary text", "on", "on"},
		{"auto", "auto", "pstack-orca.pr=on", "on", "on"},
		{"auto", "auto", "pstack-orca.proto=off", "off", "on"},
		{"auto", "auto", "text\r\npstack-orca.proto=off\r\npstack-orca.pr=on\r\n", "off", "on"},
		{"off", "auto", "pstack-orca.proto=on\npstack-orca.pr=on", "off", "on"},
		{"auto", "off", "pstack-orca.proto=off\npstack-orca.pr=on", "off", "off"},
		{"on", "auto", "pstack-orca.proto=off", "on", "on"},
	} {
		got, err := resolve([]string{"start", tc.proto, tc.pr, "prototype reason", "PR reason"}, tc.soul)
		if err != nil || !slices.Equal(got[:3], []string{"start", tc.wantProto, tc.wantPR}) {
			t.Errorf("%+v: %v %v", tc, got, err)
		}
	}
	for _, bad := range []string{"pstack-orca.proto=off\npstack-orca.proto=on", "pstack-orca.pr=off\npstack-orca.pr=off", "pstack-orca.pr=maybe", "pstack-orca.ppr=off", "PSTACK-ORCA.PR=off", "<!-- pstack-orca:begin -->", "<!-- pstack-orca:end -->"} {
		if _, err := resolve([]string{"start", "auto", "auto", "x", "y"}, bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, args := range [][]string{{"start", "off", "on", " ", "why"}, {"start", "on", "off", "why", "bad\nline"}, {"start", "off"}, {"start", "off", "no"}, {"start", "auto", "auto", "off"}} {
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

func TestRecordedReasons(t *testing.T) {
	for _, tc := range []struct{ proto, pr string }{
		{"on", "on"}, {"on", "off"}, {"off", "on"}, {"off", "off"},
	} {
		args, err := startArgs(context.Background(), []string{"start", tc.proto, tc.pr, "prototype choice", "PR choice"})
		if err != nil {
			t.Fatal(err)
		}
		i := item{Description: "request"}
		i.Description, err = transition(i, nil, args)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = transition(i, nil, []string{"start", "off", "off", "new", "new"}); err == nil {
			t.Fatal("reselected")
		}
		for _, op := range [][]string{{"wait", "timer"}, {"wake", "timer", "evidence"}} {
			i.Description, err = transition(i, nil, op)
			if err != nil {
				t.Fatal(err)
			}
		}
		_, raw, _ := strings.Cut(i.Description, marker)
		var r record
		if json.Unmarshal([]byte(raw), &r) != nil || r.Proto != (tc.proto == "on") || r.PR != (tc.pr == "on") || r.ProtoReason != "prototype choice" || r.PRReason != "PR choice" || len(r.Cards) != 0 {
			t.Fatal(raw)
		}
	}
}
