package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "orca" {
		if strings.Join(os.Args[1:], " ") != "bot item show 1 --json" {
			os.Exit(2)
		}
		os.Stdout.Write(read(os.Getenv("FAKE_ITEM")))
		return
	}
	dir, err := os.MkdirTemp("", "cli")
	must(err)
	exe, err := os.Executable()
	must(err)
	must(os.Symlink(exe, filepath.Join(dir, "orca")))
	bin := os.Getenv("PSTACK_ORCA_TEST_BIN")
	if bin == "" {
		bin = filepath.Join(dir, "pstack-orca")
		command("..", "go", "build", "-o", bin, ".")
	} else {
		require(filepath.IsAbs(bin), "absolute binary required")
		must(os.Symlink(bin, filepath.Join(dir, "pstack-orca")))
	}
	must(os.Setenv("PATH", dir+":"+os.Getenv("PATH")))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type trial struct {
	t          *testing.T
	root, path string
	state      object
}

func newTrial(t *testing.T) *trial {
	root, err := filepath.EvalSymlinks(t.TempDir())
	must(err)
	t.Setenv("FAKE_ITEM", filepath.Join(root, "item.json"))
	return &trial{t: t, root: root, path: filepath.Join(root, "journal"), state: object{"seq": float64(0)}}
}

func (x *trial) equal(got, want any) {
	x.t.Helper()
	if !reflect.DeepEqual(got, want) {
		x.t.Fatalf("got %v, want %v", got, want)
	}
}

func (x *trial) fake(i object, rows ...object) {
	i["number"] = 1
	write(os.Getenv("FAKE_ITEM"), encode(object{"result": object{"item": i, "events": rows}}))
}

func (x *trial) reply(q, a, context, label, actor string) {
	x.fake(object{}, object{"id": q, "actor": object{"kind": "bot"}, "data": object{"ask": object{"context": context}}}, object{"id": a, "actor": object{"kind": actor}, "data": object{"answers": q, "text": label}})
}

func (x *trial) run(op string, data object, reject bool) object {
	x.t.Helper()
	seq := x.state["seq"].(float64)
	e := object{"op": op, "id": fmt.Sprint(seq + 1), "at": seq}
	for k, v := range data {
		e[k] = v
	}
	prior, _ := os.ReadFile(x.path)
	c := exec.Command("pstack-orca", "event", x.path)
	c.Stdin = bytes.NewReader(encode(e))
	b, err := c.CombinedOutput()
	if reject {
		if err == nil || c.ProcessState.ExitCode() != 2 {
			x.t.Fatalf("expected rejection %v: %s", e, b)
		}
		after, _ := os.ReadFile(x.path)
		x.equal(bytes.Equal(after, prior), true)
		return nil
	}
	if err != nil {
		x.t.Fatalf("%v: %v %s", e, err, b)
	}
	x.state = decode(b)
	return x.state
}

func (x *trial) ok(op string, e object) object { x.t.Helper(); return x.run(op, e, false) }

func (x *trial) reject(op string, e object) { x.t.Helper(); x.run(op, e, true) }

func (x *trial) start(extra object) {
	r := request(1, x.root)
	r["jobs"] = object{"research": []string{}, "edit": []string{"proto"}, "deliver": []string{"pr"}}
	r["final"] = "deliver"
	r["global_defaults"] = r["task"]
	delete(r, "task")
	for k, v := range extra {
		r[k] = v
	}
	x.ok("start", r)
}

func (x *trial) ready(j string, want bool) {
	x.t.Helper()
	x.equal(slices.Contains(x.state["ready"].([]any), any(j)), want)
}

func (x *trial) work(j, rev string) {
	x.ok("claim", object{"job": j})
	x.ok("report", object{"attempt": x.state["dispatch"], "revision": rev, "proof": report("test", "fix", rev, 0)["proof"]})
}

func (x *trial) release() {
	x.fake(object{}, object{"id": "release", "actor": object{"kind": "owner"}, "data": object{"text": "停止解除 " + x.state.str("stop_id")}})
	r := object{"actor": "owner", "source": "missing", "reconciliation": "confirmed"}
	x.reject("resume", r)
	r["source"] = "release"
	x.ok("resume", r)
}

func TestDelivery(t *testing.T) {
	x := newTrial(t)
	x.start(nil)
	claim := object{"id": "once", "job": "research"}
	x.equal(x.ok("claim", claim)["dispatch"], "once")
	x.equal(x.ok("claim", claim)["dispatch"], nil)
	x.equal(x.state["seq"], float64(2))
	x.reject("claim", object{"job": "research"})
	x.reject("claim", object{"id": "once", "job": "edit"})
	x.reject("report", object{"attempt": "once", "proof": object{}, "revision": "a"})
	x.ok("report", report("done", "once", "a", 2))
	x.ready("edit", true)
	x.reject("finish", nil)
	x.work("edit", "b")
	x.work("deliver", "b")
	f, c := finish("b"), check("a")
	for _, e := range []object{f, c} {
		delete(e, "at")
		delete(e, "id")
	}
	x.reject("finish", f)
	x.reject("check", c)
	c["revision"] = "b"
	c["verifier"] = "worker"
	x.reject("check", c)
	c["verifier"] = "other"
	x.ok("check", c)
	c["passed"] = false
	x.ok("check", c)
	x.reject("finish", f)
	c["passed"] = true
	x.ok("check", c)
	f["safe"] = false
	x.reject("finish", f)
	f["safe"] = true
	x.ok("finish", f)
	x.equal(x.state["status"], "success")
	x.equal(x.state.child("checks").child("sum")["verifier"], "other")
}

func TestMatrix(t *testing.T) {
	root := fixture()
	defer os.RemoveAll(root)
	rev := localRequest(root)
	for _, proto := range []bool{false, true} {
		for _, pr := range []bool{false, true} {
			x := newTrial(t)
			x.start(object{"task": object{"proto": proto}, "project": object{"proto": true, "pr": pr}, "global_defaults": object{"proto": true, "pr": true}})
			x.ready("edit", !proto)
			x.ready("deliver", !pr)
			x.ready("research", true)
			x.ok("stop", nil)
			x.release()
			x.reject("start", request(1, x.root))
			x.equal(x.state.child("gates").child("proto"), object{"enabled": proto, "source": "task"})
			x.equal(x.state.child("gates").child("pr"), object{"enabled": pr, "source": "project"})
			if proto {
				p := card("proto", filepath.Join(root, "calc.go"), rev)
				p["how"] = "go test calc.go calc_test.go"
				x.ok("present", p)
			} else if pr {
				x.ok("present", prCard(root, rev))
			} else {
				x.equal(len(x.state.child("cards")), 0)
			}
		}
	}
}

func TestMismatchAndAlternative(t *testing.T) {
	for _, known := range []bool{false, true} {
		x := newTrial(t)
		settings := object{"pr": true}
		if known {
			settings["proto"] = false
		}
		x.start(object{"global_defaults": settings, "alternatives": object{"pr": object{"target": "report", "agreement": "agreed", "when": "ready", "purpose": "review"}}})
		p := card("pr", "report", "rev")
		if !known {
			x.equal(x.state.child("needs")["proto"], "setting unknown")
			x.equal(x.state["ready"], []any{"research"})
			x.reject("present", p)
			x.work("research", "a")
			x.equal(x.state["status"], "held")
		} else {
			p["alternative"] = true
			p["when"] = "late"
			x.reject("present", p)
			p["when"] = "ready"
			x.ok("present", p)
			x.ready("edit", true)
			x.ready("deliver", false)
		}
	}
}

func TestRecovery(t *testing.T) {
	x := newTrial(t)
	x.start(nil)
	x.ok("claim", object{"job": "research", "id": "first"})
	x.ok("unknown", nil)
	x.equal(x.state["status"], "unknown")
	x.reject("claim", object{"job": "research"})
	x.ok("stop", object{"at": 0})
	x.equal(x.state["ready"], []any{})
	x.reject("report", report("blocked", "first", "a", 4))
	x.reject("resume", object{"actor": "other"})
	x.release()
	x.equal(x.state["status"], "unknown")
	retry := object{"attempt": "first", "cause": "bug", "correction": "fix", "changed": true}
	x.ok("retry", retry)
	x.ok("claim", object{"job": "research", "id": "second"})
	x.reject("report", report("late", "first", "a", int(x.state["seq"].(float64))))
	retry["attempt"] = "second"
	x.ok("retry", retry)
	x.ready("research", false)
	x.ok("claim", object{"job": "edit", "id": "third"})
	x.ok("missing", object{"attempt": "third", "feature": "pstack", "impact": "cannot verify"})
	x.equal(x.state.child("blocked").child("edit")["feature"], "pstack")
	w := object{"job": "deliver", "registration": "", "until": "green", "reason": "CI", "deadline": "tomorrow"}
	x.reject("wait", w)
	w["registration"] = "w"
	x.ok("wait", w)
	x.equal(x.state["status"], "waiting")
	wake := object{"registration": "w", "evidence": "green", "satisfied": true}
	x.ok("wake", wake)
	x.reject("wake", wake)
	x.equal(x.state["ready"], []any{"deliver"})
	x.ok("failed", object{"reason": "missing", "unperformed": "review"})
	x.equal(x.state["status"], "failed")
	x.reject("claim", object{"job": "deliver"})
	x = newTrial(t)
	x.start(object{"task": object{"proto": true}})
	x.ok("cancelled", object{"reason": "withdrawn", "unperformed": "prototype"})
	x.equal(x.state["status"], "cancelled")
}

func TestConcurrency(t *testing.T) {
	for _, same := range []bool{true, false} {
		x := newTrial(t)
		x.start(nil)
		var children []*exec.Cmd
		out := make([]bytes.Buffer, 2)
		for i := range out {
			id := "once"
			if !same {
				id = strconv.Itoa(i)
			}
			cmd := exec.Command("pstack-orca", "event", x.path)
			cmd.Stdin = bytes.NewReader(encode(object{"op": "claim", "job": "research", "id": id, "at": 1}))
			cmd.Stdout = &out[i]
			must(cmd.Start())
			children = append(children, cmd)
		}
		dispatched, rejected := 0, 0
		for i, c := range children {
			if err := c.Wait(); err != nil {
				x.equal(c.ProcessState.ExitCode(), 2)
				rejected++
				continue
			}
			r := decode(out[i].Bytes())
			x.equal(r["seq"], float64(2))
			if r["dispatch"] != nil {
				dispatched++
			}
		}
		x.equal(dispatched, 1)
		x.equal(rejected == 0, same)
	}
}

func TestCycle(t *testing.T) {
	x := newTrial(t)
	r := request(1, x.root)
	r["jobs"] = object{"a": []string{"b"}, "b": []string{"a"}, "fix": []string{}}
	x.reject("start", r)
	_, err := os.Lstat(x.path)
	x.equal(os.IsNotExist(err), true)
	r["jobs"] = object{"a": []string{"fix"}, "b": []string{"a", "fix"}, "fix": []string{}}
	x.ok("start", r)
	x.equal(x.state["ready"], []any{"fix"})
}

func TestEquivalentReplay(t *testing.T) {
	x := newTrial(t)
	r := request(1, x.root)
	r["jobs"] = object{"a&b": []string{}, "fix": []string{"a&b"}}
	x.ok("start", r)
	c := exec.Command("pstack-orca", "event", x.path)
	c.Stdin = strings.NewReader(strings.ReplaceAll(string(encode(r)), `\u0026`, "&"))
	b, err := c.Output()
	must(err)
	x.equal(decode(b)["seq"], float64(1))
}
