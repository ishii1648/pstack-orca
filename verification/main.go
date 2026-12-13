package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type object map[string]any

func (o object) child(key string) object { return o[key].(map[string]any) }

func (o object) str(key string) string { return o[key].(string) }

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func require(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}

func read(p string) []byte { b, err := os.ReadFile(p); must(err); return b }

func write(p string, data []byte) { must(os.WriteFile(p, data, 0600)) }

func encode(o any) []byte { b, err := json.Marshal(o); must(err); return b }

func decode(b []byte) object { var o object; must(json.Unmarshal(b, &o)); return o }

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func command(root string, argv ...string) string {
	c := exec.Command(argv[0], argv[1:]...)
	c.Dir = root
	b, err := c.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		panic(fmt.Sprintf("%s: %v %s", argv[0], err, exit.Stderr))
	}
	must(err)
	return string(b)
}

const before = "package calc\n\nfunc Add(a, b int) int { return a - b }\n"
const fixed = "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
const testSource = `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(7, 2) != 9 || Add(-1, 1) != 0 {
		t.Fatal("wrong sum")
	}
}
`

func fixture() string {
	dir, err := os.MkdirTemp("", "project-bot.")
	must(err)
	root, err := filepath.EvalSymlinks(dir)
	must(err)
	command(root, "git", "init", "-q", "-b", "main")
	write(filepath.Join(root, "calc.go"), []byte(before))
	write(filepath.Join(root, "calc_test.go"), []byte(testSource))
	command(root, "git", "add", "calc.go", "calc_test.go")
	commit(root, "baseline")
	return root
}

func commit(root, msg string) {
	command(root, "git", "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgSign=false", "commit", "-qm", msg)
}

func localRequest(root string) string {
	base := strings.TrimSpace(command(root, "git", "rev-parse", "HEAD"))
	command(root, "git", "checkout", "-qb", "fix")
	write(filepath.Join(root, "calc.go"), []byte(fixed))
	command(root, "go", "test", "calc.go", "calc_test.go")
	command(root, "git", "add", "calc.go")
	commit(root, "fix addition")
	command(root, "git", "clone", "-q", "--bare", ".", "local.git")
	write(filepath.Join(root, "request.txt"), []byte(command(root, "git", "request-pull", base, filepath.Join(root, "local.git"), "fix")))
	write(filepath.Join(root, "changes.diff"), []byte(command(root, "git", "diff", base, "HEAD")))
	return strings.TrimSpace(command(root, "git", "rev-parse", "HEAD"))
}

func item(n int) object {
	require(n > 0, "item number")
	r := decode([]byte(command("", "orca", "bot", "item", "show", strconv.Itoa(n), "--json"))).child("result").child("item")
	require(r["number"] == float64(n), "wrong item")
	return r
}

func file(root, name string) []byte {
	path := filepath.Join(root, name)
	st, err := os.Lstat(path)
	must(err)
	require(st.Mode().IsRegular(), "expected regular file")
	return read(path)
}

func verifyFixture(root string, changed bool) string {
	real, err := filepath.EvalSymlinks(root)
	must(err)
	require(real == root && filepath.IsAbs(root) && strings.HasPrefix(filepath.Base(root), "project-bot."), "isolated fixture required")
	src, status := before, ""
	if changed {
		src, status = fixed, " M calc.go\n"
	}
	require(string(file(root, "calc.go")) == src && string(file(root, "calc_test.go")) == testSource && command(root, "git", "status", "--short") == status, "unexpected fixture changes")
	if changed {
		command(root, "go", "test", "calc.go", "calc_test.go")
	} else {
		c := exec.Command("go", "test", "calc.go", "calc_test.go")
		c.Dir = root
		out, err := c.CombinedOutput()
		require(err != nil && bytes.Contains(out, []byte("wrong sum")), "expected failing test")
	}
	return digest([]byte(src))
}

func send(path string, o object) object {
	c := exec.Command("pstack-orca", "event", path)
	c.Stdin = bytes.NewReader(encode(o))
	c.Stderr = os.Stderr
	b, err := c.Output()
	must(err)
	return decode(b)
}

func request(n int, root string) object {
	return object{"op": "start", "id": "intake", "at": 0, "item": n, "scope": root, "owner": "owner", "goal": "加算修正", "product": "calc.go", "allow": []string{"calc.go 編集"}, "forbid": []string{"外部操作"}, "checks": []string{"sum"}, "independent": true, "task": object{"proto": false, "pr": false}, "final": "fix", "jobs": object{"research": []string{}, "fix": []string{"research", "proto"}}}
}

func report(id, attempt, rev string, at int) object {
	proof := object{"playbook": "Bug fix", "why": "誤演算", "source": id, "artifact": "calc.go", "steps": []string{"再現", "a + b", "go test exit 0"}}
	if attempt == "first" {
		proof["playbook"] = "Investigation"
		proof["why"] = "原因調査"
		proof["steps"] = []string{"go test failed", "a - b"}
	}
	return object{"op": "report", "at": at, "id": id, "attempt": attempt, "revision": rev, "proof": proof}
}

func check(rev string) object {
	return object{"op": "check", "id": "test", "at": 5, "condition": "sum", "revision": rev, "author": "worker", "verifier": "parent", "evidence": "go test exit 0 and diff", "passed": true}
}

func finish(rev string) object {
	return object{"op": "finish", "id": "delivery", "at": 6, "revision": rev, "result": "calc.go", "unperformed": "外部操作なし", "safety": "diff only calc.go", "authorized": true, "safe": true}
}

func delivery(args []string) {
	root, path := os.Getenv("ROOT"), os.Getenv("STATE")
	n, err := strconv.Atoi(os.Getenv("ITEM"))
	must(err)
	require(len(args) > 0 && filepath.IsAbs(path) && strings.Contains(item(n).str("description"), filepath.Base(root)), "check Item, STATE and ROOT")
	start := request(n, root)
	if args[0] != "start" {
		r := send(path, object{"op": "show"}).child("request")
		require(bytes.Equal(encode(r), encode(start)), "wrong journal")
	}
	post := func(e object) {
		r := send(path, e)
		fmt.Printf("seq=%.0f status=%s dispatch=%s\n", r["seq"], r["status"], encode(r["dispatch"]))
	}
	switch args[0] {
	case "start":
		verifyFixture(root, false)
		post(start)
		post(object{"op": "claim", "at": 1, "id": "first", "job": "research"})
	case "continue":
		verifyFixture(root, false)
		post(report(args[1], "first", strings.TrimSpace(command(root, "git", "rev-parse", "HEAD")), 2))
		post(object{"op": "claim", "at": 3, "id": "second", "job": "fix"})
	case "finish":
		rev := verifyFixture(root, true)
		fmt.Print(command(root, "git", "diff"))
		post(report(args[1], "second", rev, 4))
		post(check(rev))
		post(finish(rev))
	default:
		panic("expected start, continue or finish")
	}
}

func main() {
	defer func() {
		if err := recover(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}()
	args := os.Args[1:]
	require(len(args) > 0, "expected fixture, local-request, delivery, recovery, replay or owner")
	switch args[0] {
	case "fixture":
		fmt.Println(fixture())
	case "local-request":
		root := fixture()
		fmt.Println(localRequest(root))
		fmt.Println(root)
	case "delivery":
		delivery(args[1:])
	case "recovery":
		n, err := strconv.Atoi(args[1])
		must(err)
		recovery(n, args[2], args[3])
	case "replay":
		replay(args[1])
	case "owner":
		n, err := strconv.Atoi(args[2])
		must(err)
		owner(args[1], n, args[3], args[4], args[5])
	default:
		panic("unknown verification command")
	}
}
