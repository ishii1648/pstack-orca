package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func prCard(root, rev string) object {
	p := card("pr", "calc.go", rev)
	p["url"] = "file://" + filepath.Join(root, "request.txt")
	p["changes"] = string(file(root, "changes.diff"))
	return p
}

const demo = `package main
import("fmt";"os";"strconv")
func main(){
a,_:=strconv.Atoi(os.Args[1]); b,_:=strconv.Atoi(os.Args[2])
fmt.Println(a+b)
}
`

func TestDecisions(t *testing.T) {
	root := fixture()
	defer os.RemoveAll(root)
	rev := localRequest(root)
	x := newTrial(t)
	pr := prCard(root, rev)
	x.equal(strings.Contains(string(file(root, "request.txt")), rev), true)
	x.equal(strings.Contains(pr.str("changes"), "return a + b"), true)
	proto := filepath.Join(x.root, "demo.go")
	write(proto, []byte(demo))
	x.equal(command(x.root, "go", "run", "demo.go", "7", "2"), "9\n")
	x.start(object{"task": object{"proto": true, "pr": true}, "jobs": object{"research": []string{}, "edit": []string{"proto"}, "deliver": []string{"pr", "edit"}}})
	p := card("proto", proto, "a")
	p["id"] = "p1"
	p["entry"] = ""
	x.reject("present", pr)
	x.reject("present", p)
	p["entry"] = proto
	x.ok("present", p)
	x.work("research", "a")
	x.equal(x.state["status"], "held")
	a := object{"card": "p1", "actor": "owner", "source": "r1", "gate": "proto", "revision": "a", "decision": "approve", "target": proto}
	x.reply("p1", "r1", proto+" a", "試作を承認", "bot")
	x.reject("answer", a)
	x.reply("p1", "r1", proto+" a", "多分", "owner")
	x.reject("answer", a)
	x.reply("p1", "r2", proto+" a", "差し戻す", "owner")
	a["source"] = "r2"
	a["decision"] = "return"
	a["feedback"] = "show expression"
	x.ok("answer", a)
	p["id"] = "p2"
	x.reject("present", p)
	write(proto, []byte(strings.Replace(demo, "fmt.Println(a+b)", `fmt.Printf("%d+%d=%d\n",a,b,a+b)`, 1)))
	x.equal(command(x.root, "go", "run", "demo.go", "7", "2"), "7+2=9\n")
	p["revision"] = "b"
	x.ok("present", p)
	a["decision"] = "approve"
	x.reject("answer", a)
	a["card"] = "p2"
	a["revision"] = "b"
	x.reply("p2", "r2", proto+" b", "試作を承認", "owner")
	x.reject("answer", a)
	x.reply("p2", "r3", proto+" b", "試作を承認", "owner")
	a["source"] = "r3"
	x.ok("answer", a)
	x.equal(x.state["ready"], []any{"edit"})
	x.work("edit", rev)
	pr["id"] = "pr1"
	x.ok("present", pr)
	x.ready("deliver", false)
	x.reply("pr1", "r4", "calc.go "+rev, "本成果物を承認", "owner")
	x.ok("answer", object{"gate": "pr", "card": "pr1", "revision": rev, "decision": "approve", "actor": "owner", "source": "r4", "target": "calc.go"})
	x.equal(x.state["ready"], []any{"deliver"})
	x.equal(x.state.child("request")["allow"], []any{"calc.go 編集"})
	p["id"] = "p3"
	p["revision"] = "c"
	x.ok("present", p)
	x.equal(len(x.state.child("approved")), 0)
	x.equal(x.state.child("done")["edit"], nil)
	x.equal(len(x.state.child("done")), 1)
	x.ready("deliver", false)
}

func TestPermission(t *testing.T) {
	for _, known := range []bool{false, true} {
		x := newTrial(t)
		p := object{"reason": "owner", "target": "private", "action": "read", "impact": "local", "revision": "v1", "label": "許可する", "question": "q"}
		r := object{"jobs": object{"deliver": []string{"permission"}, "research": []string{}}}
		if known {
			r["permission"] = p
		}
		x.start(r)
		x.reject("claim", object{"job": "deliver"})
		x.equal(x.state["ready"], []any{"research"})
		a := object{"operation": object{}, "actor": "owner", "source": "a", "evidence": "local"}
		x.reject("permission", a)
		if known {
			a["operation"] = p
			x.reply("q", "a", "private v1", "試作を承認", "owner")
			x.reject("permission", a)
			x.reply("q", "a", "private v1", "許可する", "owner")
			x.ok("permission", a)
			x.ready("deliver", true)
			x.reject("permission", a)
		}
	}
}

func TestPathBinding(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "binding")
	must(err)
	defer os.RemoveAll(dir)
	shown := filepath.Join(dir, "demo file.go")
	write(shown, []byte("trial"))
	target, err := filepath.EvalSymlinks(shown)
	must(err)
	rev := digest(read(target))
	x := newTrial(t)
	x.start(object{"task": object{"proto": true}})
	c := card("proto", target, rev)
	c["id"] = "q"
	x.ok("present", c)
	a := object{"gate": "proto", "card": "q", "target": target, "revision": rev, "actor": "owner", "source": "a", "decision": "approve"}
	for _, context := range []string{target + ".bak " + rev, "/prefix" + target + " " + rev, target + " " + rev + "0", target + " old-version"} {
		x.reply("q", "a", context, "試作を承認", "owner")
		x.reject("answer", a)
	}
	x.reply("q", "a", "対象 "+shown+" 版 "+rev+"。", "試作を承認", "owner")
	write(shown, []byte("changed"))
	x.reject("answer", a)
	write(shown, []byte("trial"))
	x.ok("answer", a)
	x.equal(x.state.child("approved").child("proto")["source"], "a")
}

func TestWaitStatus(t *testing.T) {
	x := newTrial(t)
	link := object{"kind": "automation", "ref": "w", "active": true}
	other := object{"kind": "automation", "ref": "other", "active": true}
	end := object{"kind": "wait_ended", "actor": object{"kind": "orca"}, "data": object{"id": "w", "runId": "run"}}
	expect := func(status string, code int, links []object, rows ...object) {
		t.Helper()
		x.fake(object{"links": links}, rows...)
		c := exec.Command("pstack-orca", "wait-status", "1", "w")
		b, _ := c.Output()
		x.equal(string(b), status+"\n")
		x.equal(c.ProcessState.ExitCode(), code)
	}
	expect("active", 1, []object{link})
	link["active"] = false
	expect("unknown", 2, []object{link})
	expect("ended", 0, []object{link}, end)
	expect("active", 1, []object{other, link}, end)
	expect("unknown", 2, []object{other}, end)
	expect("unknown", 2, []object{link, link}, end)
	delete(link, "active")
	expect("unknown", 2, []object{link}, end)
}

func TestRevisionAndFinish(t *testing.T) {
	for _, g := range []string{"pr", "proto"} {
		x := newTrial(t)
		x.start(object{"task": object{g: true}, "prototype_only": g == "proto", "jobs": object{"deliver": []string{g}}, "checks": []string{"sum", "diff"}})
		p := card(g, "target", "old")
		p["id"] = "q"
		x.ok("present", p)
		label := "試作を承認"
		if g == "pr" {
			label = "本成果物を承認"
		}
		x.reply("q", "a", "target old", label, "owner")
		x.ok("answer", object{"actor": "owner", "gate": g, "target": "target", "revision": "old", "card": "q", "decision": "approve", "source": "a"})
		x.work("deliver", "new")
		c := check("new")
		f := finish("new")
		delete(c, "id")
		delete(c, "at")
		delete(f, "at")
		x.ok("check", c)
		x.reject("finish", f)
		c["condition"] = "diff"
		x.ok("check", c)
		x.reject("finish", f)
		x.ok("revise", object{"job": "deliver", "from_gate": g, "reason": "new revision"})
		for _, key := range []string{"checks", "done", "approved", "cards"} {
			x.equal(len(x.state.child(key)), 0)
		}
		x.ready("deliver", false)
	}
}
