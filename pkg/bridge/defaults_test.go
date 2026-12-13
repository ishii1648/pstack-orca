package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRecordedReasons(t *testing.T) {
	for _, tc := range []struct{ proto, pr string }{
		{"on", "on"}, {"on", "off"}, {"off", "on"}, {"off", "off"},
	} {
		args, err := resolve(nil, []string{"start", tc.proto, tc.pr, "prototype choice", "PR choice"})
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

func TestGateConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), configName)
	for _, tc := range []struct{ doc, proto, pr, wantProto, wantPR string }{
		{"", "auto", "auto", "on", "on"},
		{"[other]\nprototype=false", "auto", "auto", "on", "on"},
		{"[human_gate]\nprototype=false # explicit false", "auto", "auto", "off", "on"},
		{"human_gate.pr_open = false", "auto", "auto", "on", "off"},
		{"[human_gate]\nprototype=false\npr_open=false", "auto", "auto", "off", "off"},
		{"[human_gate]\nprototype=false\npr_open=true", "on", "off", "on", "off"},
		{"[human_gate]\nprototype=true\npr_open=false", "off", "auto", "off", "off"},
		{"[human_gate]\nprototype=false\npr_open=true", "auto", "off", "off", "off"},
	} {
		if err := os.WriteFile(path, []byte(tc.doc), 0600); err != nil {
			t.Fatal(err)
		}
		gates, err := readGates(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := resolve(gates, []string{"start", tc.proto, tc.pr, "user", "agent"})
		if err != nil || !slices.Equal(got[:3], []string{"start", tc.wantProto, tc.wantPR}) {
			t.Fatalf("%+v: %v %v", tc, got, err)
		}
		for i, key := range []string{"prototype", "pr_open"} {
			want := []string{"user", "agent"}[i]
			if []string{tc.proto, tc.pr}[i] == "auto" {
				if _, ok := gates[key]; ok {
					want += " (.pstack-orca.toml [human_gate]." + key + ")"
				} else {
					want += " (システム既定)"
				}
			}
			if got[i+3] != want {
				t.Fatal(got)
			}
		}
	}
	for _, bad := range []string{"[human_gate", "human_gate=false", "[[human_gate]]", "human_gate.prototype=0", "human_gate.pr_open='false'", "human_gate.pr_open=off", "human_gate.Prototype=true", "human_gate.pr_open=false\nhuman_gate.pr_open=true", "[human_gate]\nprototype=true\nprototype=true", "[human_gate]\n[human_gate]"} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readGates(path); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, args := range [][]string{{"start", "off", "on", " ", "why"}, {"start", "on", "off", "why", "bad\nline"}, {"start", "off"}, {"start", "off", "no"}, {"start", "auto", "auto", "off"}} {
		if _, err := resolve(nil, args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}
