package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyJournal(t *testing.T) {
	x := newTrial(t)
	legacy := read("testdata/legacy.json")
	write(x.path, legacy)
	x.ok("show", nil)
	x.equal(x.state["ready"], []any{"z", "a"})
	x.equal(x.state["final"], "a")
	x.equal(bytes.Equal(read(x.path), legacy), true)
	x.ok("claim", object{"job": "z", "id": "once"})
	x.equal(bytes.Contains(read(x.path), []byte("9007199254740993")), true)
	x.equal(x.state.child("active")["id"], "once")
	x = newTrial(t)
	c := exec.Command("pstack-orca", "event", x.path)
	var raw map[string]json.RawMessage
	must(json.Unmarshal(legacy, &raw))
	c.Stdin = bytes.NewReader(raw["request"])
	b, err := c.Output()
	must(err)
	x.equal(decode(b)["final"], "a")
	x.equal(decode(b)["ready"], []any{"z", "a"})
}

func TestFailure(t *testing.T) {
	root := fixture()
	defer os.RemoveAll(root)
	x := newTrial(t)
	x.start(object{"scope": root})
	x.ok("claim", object{"job": "research", "id": "inspect"})
	_, err := os.Stat(filepath.Join(root, ".agents/skills/poteto-mode/SKILL.md"))
	x.equal(os.IsNotExist(err), true)
	x.ok("missing", object{"attempt": "inspect", "feature": "required local skill", "impact": "not inspected"})
	for i := 0; i < 2; i++ {
		x.ok("claim", object{"job": "edit"})
		c := exec.Command("go", "test", "calc.go", "calc_test.go")
		c.Dir = root
		b, err := c.CombinedOutput()
		x.equal(err != nil, true)
		x.equal(c.ProcessState.ExitCode(), 1)
		x.equal(strings.Contains(string(b), "wrong sum"), true)
		if i == 0 {
			write(filepath.Join(root, "calc.go"), []byte(strings.Replace(fixed, "a + b", "a + b + 1", 1)))
		}
		x.ok("retry", object{"attempt": x.state["dispatch"], "changed": i == 0, "cause": []string{"subtract", "offset"}[i], "correction": []string{"plus with offset", "unchanged"}[i]})
	}
	x.ready("edit", false)
	x.equal(x.state.child("blocked")["edit"], "retry stopped: offset")
	x.ok("failed", object{"reason": "checks failed", "unperformed": "delivery"})
	x.equal(x.state["status"], "failed")
}

func TestLiveHelpers(t *testing.T) {
	x := newTrial(t)
	root := fixture()
	defer os.RemoveAll(root)
	i := object{"description": filepath.Base(root)}
	x.fake(i)
	t.Setenv("ROOT", root)
	t.Setenv("ITEM", "1")
	t.Setenv("STATE", x.path)
	delivery([]string{"start"})
	delivery([]string{"start"})
	delivery([]string{"continue", "research-id"})
	write(filepath.Join(root, "calc.go"), []byte(fixed))
	delivery([]string{"finish", "fix-id"})
	original := read(x.path)
	delivery([]string{"finish", "fix-id"})
	x.equal(bytes.Equal(original, read(x.path)), true)
	s := decode(original)
	x.equal(s["status"], "success")
	x.equal(s["seq"], float64(7))
	i["status"] = "done"
	rev := s.child("result").str("revision")
	i["links"] = []object{{"kind": "dispatch", "state": "completed", "ref": "research-id", "latest": "fix-id", "report": object{"body": rev}}}
	x.fake(i)
	replay(x.path)
	i["links"] = []object{{"kind": "dispatch", "state": "completed", "ref": "research-id", "settledAt": 1}, {"kind": "dispatch", "state": "completed", "ref": "fix-id", "startedAt": 2, "report": object{"body": "research-id " + s.child("done").child("research").str("revision") + " " + rev}}}
	x.fake(i)
	replay(x.path)
	fresh := fixture()
	defer os.RemoveAll(fresh)
	x.fake(object{"description": filepath.Base(fresh)})
	recovery(1, fresh, filepath.Join(x.root, "recovery"))
	target := filepath.Join(x.root, "demo.go")
	write(target, []byte(demo))
	x.reply("q", "a", target+" "+digest([]byte(demo)), "試作を承認", "owner")
	owner("proto", 1, "q", "a", target)
	write(filepath.Join(x.root, "approved-copy.go"), []byte(demo))
	x.reply("p", "b", target+" "+digest([]byte(demo)), "複製を許可", "owner")
	owner("permission", 1, "p", "b", target)
}
