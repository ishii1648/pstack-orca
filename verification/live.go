package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func recovery(n int, root, path string) {
	require(strings.Contains(item(n).str("description"), filepath.Base(root)), "wrong Item")
	_, err := os.Lstat(path)
	require(os.IsNotExist(err) && filepath.IsAbs(path), "fresh journal required")
	old := verifyFixture(root, false)
	start := request(n, root)
	start["task"] = object{"proto": false}
	start["project"] = object{"proto": true}
	start["global_defaults"] = object{"pr": false}
	start["independent"] = false
	start["jobs"] = object{"research": []string{}, "fix": []string{"proto"}}
	send(path, start)
	post := func(e object, mode string) object {
		prior := read(path)
		e["at"] = decode(prior)["seq"]
		cmd := exec.Command("pstack-orca", "event", path)
		cmd.Stdin = bytes.NewReader(encode(e))
		if mode == "lost" {
			must(cmd.Run())
			return nil
		}
		b, err := cmd.Output()
		if mode == "reject" {
			require(err != nil && cmd.ProcessState.ExitCode() == 2 && bytes.Equal(prior, read(path)), "expected unchanged rejection")
			return nil
		}
		must(err)
		return decode(b)
	}
	post(object{"op": "hold", "id": "hold", "job": "fix", "reason": "baseline", "until": "reproduced"}, "")
	require(post(object{"op": "claim", "job": "research", "id": "first"}, "")["dispatch"] == "first", "research claim")
	verifyFixture(root, false)
	post(report("baseline", "first", old, 0), "")
	post(object{"op": "unblock", "id": "diagnosed", "job": "fix", "evidence": "wrong sum"}, "")
	attempt := object{"op": "claim", "job": "fix", "id": "attempt1"}
	post(attempt, "lost")
	require(post(attempt, "")["dispatch"] == nil, "duplicate dispatch")
	post(object{"op": "unknown", "id": "unsure"}, "")
	post(object{"op": "claim", "job": "fix", "id": "double"}, "reject")
	verifyFixture(root, false)
	write(filepath.Join(root, "calc.go"), []byte(fixed))
	post(object{"op": "retry", "id": "corrected", "attempt": "attempt1", "changed": true, "cause": "subtraction", "correction": "verified and replaced subtraction"}, "")
	require(post(object{"op": "claim", "job": "fix", "id": "attempt2"}, "")["dispatch"] == "attempt2", "repair claim")
	rev := verifyFixture(root, true)
	post(report("late", "attempt1", old, 0), "reject")
	post(report("fixed", "attempt2", rev, 0), "")
	post(finish(rev), "reject")
	c := check(old)
	c["author"] = "parent"
	c["verifier"] = "parent"
	post(c, "reject")
	c["revision"] = rev
	post(c, "")
	require(post(finish(rev), "")["status"] == "success", "recovery")
	fmt.Println("verified", n, old, rev)
}

func replay(path string) {
	src := decode(read(path))
	r := src.child("request")
	n := int(r["item"].(float64))
	i := item(n)
	require(i["status"] == "done", "open Item")
	links := map[string]object{}
	for _, v := range i["links"].([]any) {
		l := object(v.(map[string]any))
		if l["kind"] != "dispatch" {
			continue
		}
		id := l.str("ref")
		require(l["state"] == "completed" && links[id] == nil, "dispatch state")
		links[id] = l
	}
	first := src.child("done").child("research")
	second := src.child("done").child("fix").str("id")
	a := links[first.str("id")]
	link := a
	if len(links) == 1 {
		require(a["latest"] == second, "latest dispatch")
	} else {
		link = links[second]
		require(len(links) == 2 && first.str("id") != second, "dispatch count")
		switch end := a["settledAt"].(type) {
		case float64:
			require(end <= link["startedAt"].(float64), "overlap")
		case string:
			require(end <= link.str("startedAt"), "overlap")
		default:
			panic("missing settlement")
		}
		body := link.child("report").str("body")
		require(strings.Contains(body, first.str("id")) && strings.Contains(body, first.str("revision")), "handoff evidence")
	}
	rev := verifyFixture(r.str("scope"), true)
	require(rev == src.child("result")["revision"] && strings.Contains(link.child("report").str("body"), rev), "wrong digest")
	dir, err := os.MkdirTemp("", "replay")
	must(err)
	defer os.RemoveAll(dir)
	journal := filepath.Join(dir, "state")
	var result object
	for round := 0; round < 2; round++ {
		for _, v := range src["history"].([]any) {
			e := object(v.(map[string]any))
			require(e["op"] != "answer" && e["op"] != "permission" && e["op"] != "resume", "delivery only")
			previous, _ := os.ReadFile(journal)
			result = send(journal, e)
			if round == 1 {
				require(result["dispatch"] == nil && bytes.Equal(previous, read(journal)), "replay wrote state")
			}
		}
	}
	require(result["status"] == "success" && result.child("result")["revision"] == rev, "replay")
	fmt.Println("verified", n, rev)
}

func card(g, target, rev string) object {
	c := object{"gate": g, "target": target, "revision": rev, "how": "run", "delta": "none", "rationale": "sum", "impact": "local", "unknowns": "input errors", "validation": "test"}
	if g == "proto" {
		c["entry"] = target
		c["mock"] = "none"
		c["limits"] = "ints"
	} else {
		c["url"] = "file:///local/request"
		c["changes"] = "addition"
		c["tests"] = "go test"
	}
	return c
}

func owner(kind string, n int, q, reply, target string) {
	require(filepath.IsAbs(target), "absolute path required")
	dir, err := os.MkdirTemp("", "owner")
	must(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "state")
	data := file(filepath.Dir(target), filepath.Base(target))
	rev := digest(data)
	start := request(n, target)
	start["allow"] = []string{}
	start["goal"] = "read-only verification"
	start["product"] = filepath.Base(target)
	start["jobs"] = object{"observe": []string{}}
	start["final"] = "observe"
	switch kind {
	case "proto":
		start["task"] = object{"proto": true, "pr": false}
		send(path, start)
		c := card("proto", target, rev)
		c["op"] = "present"
		c["at"] = 1
		c["id"] = q
		send(path, c)
		s := send(path, object{"op": "answer", "at": 2, "id": "verified", "source": reply, "actor": "owner", "card": q, "target": target, "gate": "proto", "revision": rev, "decision": "approve"})
		require(s.child("approved").child("proto")["source"] == reply, "wrong answer")
	case "permission":
		p := object{"question": q, "label": "複製を許可", "target": target, "revision": rev, "reason": "owner permission", "action": "exclusive copy", "impact": "local"}
		start["permission"] = p
		require(bytes.Equal(file(filepath.Dir(target), "approved-copy"+filepath.Ext(target)), data), "different copy")
		send(path, start)
		s := send(path, object{"op": "permission", "id": "verified", "at": 1, "source": reply, "actor": "owner", "operation": p, "evidence": "existing copy compared"})
		require(s.child("receipt")["source"] == reply, "wrong receipt")
	default:
		panic("expected proto or permission")
	}
	fmt.Println("verified (read only)", n, kind, rev)
}
