package bridge

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBridge(t *testing.T) {
	for _, proto := range []bool{false, true} {
		for _, pr := range []bool{false, true} {
			i := item{Number: 1, Version: 3, Description: "request", Status: "in-progress"}
			var events []event
			step := func(ok bool, op string, args ...string) {
				t.Helper()
				before := i.Description
				desc, err := transition(i, events, append([]string{op}, args...))
				if (err == nil) != ok {
					t.Fatalf("%s %v: %v", op, args, err)
				}
				if ok {
					if !strings.HasPrefix(desc, "request\n") {
						t.Fatal(desc)
					}
					i.Description = desc
					i.Version++
				} else if i.Description != before {
					t.Fatal("rejected write")
				}
			}
			step(true, "start", boolText(proto), boolText(pr))
			step(false, "start", "off", "off")
			step(true, "claim", "inspect")
			step(false, "claim", "inspect")
			step(true, "stop", "hold1")
			step(false, "claim", "resume-work")
			step(false, "resume", "other")
			events = append(events, event{ID: "release", Actor: actor{"owner"}, Data: data{Text: "停止解除 hold1"}})
			step(true, "resume", "release")
			step(false, "claim", "inspect")
			if proto || pr {
				step(false, "finish", "v1")
			}
			approve := func(g, rev string) {
				q := g + rev
				prompt := event{ID: q, Actor: actor{"bot"}}
				prompt.Data.Ask.Context = g + "\nartifact\n" + rev
				reply := event{ID: "r" + q, Actor: actor{"owner"}, Data: data{Answers: q, Text: labels[g]}}
				events = append(events, prompt, reply)
				step(true, "present", g, "artifact", rev, q)
				step(false, "answer", g, "other")
				events[len(events)-1].Actor.Kind = "bot"
				step(false, "answer", g, reply.ID)
				events[len(events)-1].Actor.Kind = "owner"
				step(true, "answer", g, reply.ID)
				step(false, "answer", g, reply.ID)
			}
			if proto {
				step(false, "claim", "build", "proto")
				step(false, "present", "pr", "artifact", "v1", "q")
				approve("proto", "demo")
			}
			step(true, "claim", "build", "proto")
			if pr {
				approve("pr", "v1")
				step(false, "finish", "v2")
			}
			if proto {
				step(true, "invalidate", "proto")
				step(false, "finish", "v1")
				approve("proto", "demo2")
				if pr {
					step(false, "finish", "v1")
					approve("pr", "v2")
				}
			}
			v := "v1"
			if proto && pr {
				v = "v2"
			}
			step(true, "finish", v)
			step(false, "claim", "late")
			var s record
			if json.Unmarshal([]byte(strings.Split(i.Description, marker)[1]), &s) != nil || s.Proto != proto || s.PR != pr {
				t.Fatal("settings")
			}
		}
	}
}

func TestReturn(t *testing.T) {
	i := item{Number: 1, Status: "needs-you"}
	i.Description, _ = transition(i, nil, []string{"start", "on", "off"})
	var events []event
	for _, id := range []string{"q", "next"} {
		q := event{ID: id, Actor: actor{"bot"}}
		q.Data.Ask.Context = "proto\ntest\nv1"
		events = append(events, q)
	}
	events = append(events, event{ID: "r", Actor: actor{"owner"}, Data: data{Answers: "q", Text: "差し戻す"}})
	for _, args := range [][]string{{"present", "proto", "test", "v1", "q"}, {"answer", "proto", "r"}} {
		d, e := transition(i, events, args)
		if e != nil {
			t.Fatal(e)
		}
		i.Description = d
	}
	for _, args := range [][]string{{"claim", "build", "proto"}, {"present", "proto", "test", "v1", "next"}, {"finish", "v1"}} {
		if _, e := transition(i, events, args); e == nil {
			t.Fatal(args)
		}
	}
}

func boolText(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func TestWakeAndPermission(t *testing.T) {
	i := item{Number: 1, Status: "in-progress"}
	q := event{ID: "auth", Actor: actor{"bot"}}
	q.Data.Ask.Context = "access"
	events := []event{q, {ID: "granted", Actor: actor{"owner"}, Data: data{Answers: "auth", Text: "実施済み"}}}
	for _, c := range []struct {
		ok  bool
		cmd string
	}{
		{true, "start off off"}, {true, "permission auth"}, {false, "claim edit"}, {false, "finish v1"}, {false, "granted fake proof"}, {true, "granted granted proof"},
		{true, "wait job"}, {true, "stop hold"}, {false, "wake job evidence"}, {false, "claim edit"},
	} {
		d, err := transition(i, events, strings.Fields(c.cmd))
		if (err == nil) != c.ok {
			t.Fatal(c.cmd, err)
		}
		if err == nil {
			i.Description = d
		}
	}
	j := item{Status: "in-progress"}
	for _, c := range []string{"start off off", "wait job", "wake job evidence", "claim edit"} {
		d, e := transition(j, nil, strings.Fields(c))
		if e != nil {
			t.Fatal(c, e)
		}
		j.Description = d
	}
	for _, c := range []string{"wake job evidence", "claim edit", "wait job"} {
		if _, e := transition(j, nil, strings.Fields(c)); e == nil {
			t.Fatal(c)
		}
	}
}
