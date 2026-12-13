package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type localTrial struct {
	*trial
	config, source, output string
	r                      object
}

func local(t *testing.T) *localTrial {
	x := newTrial(t)
	r := request(1, x.root)
	r["jobs"] = object{"trial": []string{}, "answer": []string{"trial", "proto", "pr"}}
	r["final"] = "answer"
	r["allow"] = []string{"create:demo.go", "create:answer.txt"}
	r["task"] = object{"proto": false}
	r["project"] = object{"proto": true}
	r["global_defaults"] = object{"pr": false}
	r["local"] = map[string]any{
		"trial":  map[string]any{"source": "source.go", "target": "demo.go", "sha256": digest([]byte(demo))},
		"answer": map[string]any{"source": "result.txt", "target": "answer.txt", "sha256": digest([]byte("42\n")), "deadline": time.Now().Unix() + 30},
	}
	write(filepath.Join(x.root, "source.go"), []byte(demo))
	return &localTrial{x, filepath.Join(x.root, "config"), filepath.Join(x.root, "result.txt"), filepath.Join(x.root, "answer.txt"), r}
}

func (l *localTrial) child(args ...string) *exec.Cmd {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	c := exec.CommandContext(ctx, "pstack-orca", append([]string{"local", l.path}, args...)...)
	l.t.Cleanup(func() {
		cancel()
		if c.Process != nil && c.ProcessState == nil {
			c.Wait()
		}
	})
	return c
}

func (l *localTrial) start(bad bool) {
	write(l.config, encode(l.r))
	c := l.child("--start", l.config)
	b, err := c.CombinedOutput()
	if bad {
		l.equal(c.ProcessState.ExitCode(), 2)
		l.absent(l.path)
		return
	}
	if err != nil {
		l.t.Fatal(err, string(b))
	}
}

func (l *localTrial) resume() object {
	b, err := l.child().Output()
	must(err)
	return decode(b)
}

func (l *localTrial) absent(p string) { _, err := os.Lstat(p); l.equal(os.IsNotExist(err), true) }

func (l *localTrial) until(done func(object) bool) object {
	limit := time.Now().Add(8 * time.Second)
	for time.Now().Before(limit) {
		s := decode(read(l.path))
		if done(s) {
			return s
		}
		time.Sleep(15 * time.Millisecond)
	}
	l.t.Fatal("timed out waiting for effect")
	return nil
}

func (l *localTrial) interrupt() os.FileInfo {
	l.start(false)
	r, w, err := os.Pipe()
	must(err)
	defer r.Close()
	defer w.Close()
	fd := int(w.Fd())
	must(syscall.SetNonblock(fd, true))
	for _, size := range []int{4096, 1} {
		data := make([]byte, size)
		for {
			_, err = syscall.Write(fd, data)
			if err == syscall.EAGAIN {
				break
			}
			must(err)
		}
	}
	must(syscall.SetNonblock(fd, false))
	c := l.child()
	c.Stderr = w
	must(c.Start())
	p := filepath.Join(l.root, "demo.go")
	l.until(func(object) bool { _, err := os.Stat(p); return err == nil })
	must(c.Process.Kill())
	l.equal(c.Wait() != nil, true)
	l.equal(c.ProcessState.ExitCode(), -1)
	s := decode(read(l.path))
	l.equal(s.child("active")["job"], "trial")
	l.equal(s.child("done")["trial"], nil)
	l.equal(string(read(p)), demo)
	info, err := os.Stat(p)
	must(err)
	return info
}

func (l *localTrial) wait() (*exec.Cmd, *bytes.Buffer, object) {
	c := l.child()
	out := new(bytes.Buffer)
	c.Stdout = out
	must(c.Start())
	s := l.until(func(s object) bool { return s["status"] == "waiting" })
	return c, out, s
}

func (l *localTrial) external(a, b string) {
	data := command(l.root, "go", "run", "demo.go", a, b)
	temp := filepath.Join(l.root, "partial")
	write(temp, []byte(data))
	must(os.Rename(temp, l.source))
}

func TestKillAndResume(t *testing.T) {
	l := local(t)
	identity := l.interrupt()
	l.r["task"] = object{"proto": true, "pr": true}
	write(l.config, encode(l.r))
	c, out, s := l.wait()
	l.equal(s.child("gates").child("proto"), object{"enabled": false, "source": "task"})
	l.equal(s.child("gates").child("pr"), object{"enabled": false, "source": "global_defaults"})
	l.equal(s.child("done").child("trial")["effect"], "recovered")
	l.absent(l.output)
	l.external("17", "25")
	must(c.Wait())
	l.state = decode(out.Bytes())
	l.equal(l.state["status"], "verify")
	l.equal(string(read(l.output)), "42\n")
	l.equal(l.state.child("done").child("answer")["effect"], "created")
	original := read(l.path)
	r := l.state.child("done").child("trial")
	l.ok("report", r)
	l.reject("report", object{"attempt": r["attempt"], "revision": r["revision"], "proof": r["proof"]})
	l.resume()
	l.equal(bytes.Equal(original, read(l.path)), true)
	claims := 0
	for _, v := range l.state["history"].([]any) {
		if v.(map[string]any)["op"] == "claim" {
			claims++
		}
	}
	l.equal(claims, 2)
	for job, name := range map[string]string{"trial": "demo.go", "answer": "answer.txt"} {
		info, err := os.Stat(filepath.Join(l.root, name))
		must(err)
		if job == "trial" {
			l.equal(os.SameFile(identity, info), true)
		}
		stage, err := os.Stat(filepath.Join(l.root, l.state.child("done").child(job).str("stage")))
		must(err)
		l.equal(os.SameFile(stage, info), true)
		l.equal(int(info.Sys().(*syscall.Stat_t).Nlink), 2)
	}
}

func TestRestartWait(t *testing.T) {
	l := local(t)
	l.start(false)
	c, _, s := l.wait()
	reg := s.child("wait")["registration"]
	must(c.Process.Signal(syscall.SIGTERM))
	l.equal(c.Wait() != nil, true)
	l.r["global_defaults"] = object{"pr": true}
	write(l.config, encode(l.r))
	l.external("30", "12")
	state := l.resume()
	l.equal(state["status"], "verify")
	l.equal(string(read(l.output)), "42\n")
	l.equal(state.child("gates").child("pr")["enabled"], false)
	var ids []any
	for _, v := range state["history"].([]any) {
		e := v.(map[string]any)
		if e["op"] == "wait" || e["op"] == "wake" {
			ids = append(ids, e["registration"])
		}
	}
	l.equal(ids, []any{reg, reg})
}

func TestStopWhileWaiting(t *testing.T) {
	l := local(t)
	l.start(false)
	c, out, _ := l.wait()
	l.ok("stop", object{"id": "test-stop"})
	write(l.source, []byte("42\n"))
	must(c.Wait())
	l.equal(decode(out.Bytes())["status"], "stopped")
	l.absent(l.output)
}

func TestWrongResult(t *testing.T) {
	l := local(t)
	l.r.child("local").child("answer")["deadline"] = time.Now().Unix() - 1
	write(l.source, []byte("0"))
	l.start(false)
	s := l.resume()
	l.equal(s["status"], "held")
	l.equal(s.child("blocked")["answer"], "condition unconfirmed")
	l.absent(l.output)
}

func TestGrant(t *testing.T) {
	l := local(t)
	l.r["forbid"] = []string{"create:demo.go"}
	l.start(true)
	l.absent(filepath.Join(l.root, "demo.go"))
}

func TestReplacedOutput(t *testing.T) {
	for _, mode := range []string{"missing", "replaced", "changed", "symlink"} {
		l := local(t)
		l.interrupt()
		p := filepath.Join(l.root, "demo.go")
		moved := filepath.Join(l.root, "moved")
		must(os.Rename(p, moved))
		switch mode {
		case "replaced":
			write(p, []byte(demo))
		case "changed":
			must(os.Link(moved, p))
			write(p, []byte("changed"))
		case "symlink":
			must(os.Symlink(moved, p))
		}
		c := l.child()
		l.equal(c.Run() != nil, true)
		l.equal(c.ProcessState.ExitCode(), 2)
		l.absent(l.output)
		l.equal(decode(read(l.path)).child("done")["trial"], nil)
	}
}

func TestMissingSkill(t *testing.T) {
	l := local(t)
	l.r.child("local").child("trial")["requires"] = "skills/poteto-mode/SKILL.md"
	l.start(false)
	s := l.resume()
	l.equal(s["status"], "held")
	b := s.child("blocked").child("trial")
	l.equal(strings.Contains(b.str("feature"), "SKILL.md"), true)
	l.equal(b["impact"], "trial not performed: FileNotFoundError")
	l.absent(filepath.Join(l.root, "demo.go"))
	l.equal(s.child("done")["trial"], nil)
}

func TestNoMatchingPR(t *testing.T) {
	l := local(t)
	l.r["global_defaults"] = object{"pr": true}
	l.start(false)
	s := l.resume()
	l.equal(s.child("remaining")["answer"], []any{"pr"})
	l.equal(s["status"], "held")
	l.equal(command(l.root, "go", "run", "demo.go", "20", "22"), "42\n")
	l.absent(l.output)
	l.equal(len(s.child("approved")), 0)
}
