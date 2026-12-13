package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

type item struct {
	Owner struct{ BotID string }
	Chat  struct{ Kind string }

	Number, Version     int
	Description, Status string
}
type actor struct{ Kind string }
type data struct {
	Text, Answers string
	Ask           struct{ Context string }
}
type event struct {
	ID    string
	Actor actor
	Data  data
}
type card struct{ Target, Revision, Question, Reply string }
type record struct {
	Proto, PR        bool
	ProtoReason      string `json:",omitempty"`
	PRReason         string `json:",omitempty"`
	Stop, Finished   string
	Wait, Permission string
	Claims, Used     []string
	Cards            map[string]card
	Returned         map[string]card
}

const marker = "\n\npstack-orca/v1 "

var labels = map[string]string{"proto": "試作を承認", "pr": "本成果物を承認"}
var rejected = errors.New("missing, duplicate, stale or blocked operation; reconcile Item before proceeding")

func (s record) allowed(g string) bool {
	switch g {
	case "proto":
		return !s.Proto || s.Cards[g].Reply != ""
	case "pr":
		return !s.PR || s.Cards[g].Reply != ""
	}
	return false
}

func (s *record) invalidate(g string) {
	delete(s.Cards, g)
	if g == "proto" {
		delete(s.Cards, "pr")
	}
}

func transition(i item, events []event, args []string) (string, error) {
	if len(args) == 0 || i.Status == "done" || i.Status == "canceled" {
		return "", rejected
	}
	for _, a := range args {
		if strings.TrimSpace(a) == "" || strings.ContainsAny(a, "\r\n") {
			return "", rejected
		}
	}
	text, raw, exists := strings.Cut(i.Description, marker)
	op := args[0]
	var s record
	if op == "start" {
		if exists || (len(args) != 3 && len(args) != 5) {
			return "", rejected
		}
		for _, v := range args[1:3] {
			if v != "on" && v != "off" {
				return "", rejected
			}
		}
		s = record{Proto: args[1] == "on", PR: args[2] == "on", Cards: map[string]card{}, Returned: map[string]card{}}
		if len(args) == 5 {
			s.ProtoReason, s.PRReason = args[3], args[4]
		}
	} else {
		if !exists || json.Unmarshal([]byte(raw), &s) != nil || s.Cards == nil || s.Returned == nil || s.Finished != "" || len(args) < 2 {
			return "", rejected
		}
		if err := s.apply(events, op, args[1:]); err != nil {
			return "", err
		}
	}
	b, err := json.Marshal(s)
	return text + marker + string(b), err
}

func (s *record) apply(events []event, op string, a []string) error {
	lookup := func(id string, kind string) data {
		for _, e := range events {
			if e.ID == id && e.Actor.Kind == kind && !slices.Contains(s.Used, id) {
				return e.Data
			}
		}
		return data{}
	}
	key := a[0]
	if s.Stop != "" && op != "resume" && op != "stop" {
		return rejected
	}
	switch op {
	case "stop":
		if len(a) != 1 || slices.Contains(s.Used, key) {
			return rejected
		}
		s.Stop = key
		s.Used = append(s.Used, key)
	case "resume":
		if len(a) != 1 || s.Stop == "" || lookup(key, "owner").Text != "停止解除 "+s.Stop {
			return rejected
		}
		s.Stop = ""
		s.Used = append(s.Used, key)
	case "wait", "permission":
		if len(a) != 1 || slices.Contains(s.Used, key) {
			return rejected
		}
		if op == "wait" && s.Wait == "" {
			s.Wait = key
		} else if op == "permission" && s.Permission == "" && lookup(key, "bot").Ask.Context != "" {
			s.Permission = key
		} else {
			return rejected
		}
		s.Used = append(s.Used, key)
	case "wake":
		if len(a) != 2 || s.Wait != key {
			return rejected
		}
		s.Wait = ""
	case "granted":
		r := lookup(key, "owner")
		if len(a) != 2 || s.Permission == "" || r.Answers != s.Permission || r.Text != "実施済み" {
			return rejected
		}
		s.Used = append(s.Used, key)
		s.Permission = ""
	case "claim":
		if s.Wait != "" || s.Permission != "" || slices.Contains(s.Claims, key) {
			return rejected
		}
		for _, g := range a[1:] {
			if !s.allowed(g) {
				return rejected
			}
		}
		s.Claims = append(s.Claims, key)
	case "invalidate":
		if len(a) != 1 || s.Cards[key].Question == "" {
			return rejected
		}
		s.invalidate(key)
	case "present":
		if len(a) != 4 || !(key == "proto" && s.Proto || key == "pr" && s.PR && s.allowed("proto")) {
			return rejected
		}
		target, rev, q := a[1], a[2], a[3]
		context := strings.Split(lookup(q, "bot").Ask.Context, "\n")
		old := s.Returned[key]
		if !slices.Contains(context, key) || !slices.Contains(context, target) || !slices.Contains(context, rev) || old.Target == target && old.Revision == rev {
			return rejected
		}
		s.invalidate(key)
		s.Cards[key] = card{Target: target, Revision: rev, Question: q}
		s.Used = append(s.Used, q)
	case "answer":
		c := s.Cards[key]
		if len(a) != 2 || c.Question == "" || c.Reply != "" {
			return rejected
		}
		r := lookup(a[1], "owner")
		if r.Answers != c.Question {
			return rejected
		}
		switch r.Text {
		case "差し戻す":
			s.Returned[key] = c
			s.invalidate(key)
		case labels[key]:
			c.Reply = a[1]
			s.Cards[key] = c
		default:
			return rejected
		}
		s.Used = append(s.Used, a[1])
	case "finish":
		if s.Wait != "" || s.Permission != "" || len(a) != 1 || !s.allowed("proto") || !s.allowed("pr") || s.PR && s.Cards["pr"].Revision != key {
			return rejected
		}
		s.Finished = key
	default:
		return rejected
	}
	return nil
}

func Run(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: pstack-orca bridge NUMBER VERSION OP ARGS...")
	}
	n, err := strconv.Atoi(args[0])
	if err != nil || n <= 0 {
		return rejected
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	call := func(op string, flags ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "orca", append([]string{"bot", "item", op, args[0], "--json"}, flags...)...)
		cmd.Stderr = os.Stderr
		return cmd.Output()
	}
	raw, err := call("show")
	if err != nil {
		return err
	}
	var view struct {
		OK     bool
		Result struct {
			Item   item
			Events []event
		}
	}
	if json.Unmarshal(raw, &view) != nil || !view.OK || view.Result.Item.Number != n || strconv.Itoa(view.Result.Item.Version) != args[1] {
		return rejected
	}
	ops := args[2:]
	if ops[0] == "start" {
		return rejected
	}
	if ops[0] == "note" || ops[0] == "review" {
		return evidence(view.Result.Item, ops)
	}
	next, err := transition(view.Result.Item, view.Result.Events, ops)
	if err != nil {
		return err
	}
	flags := []string{"--expected-version", args[1], "--description", next}
	if args[2] == "finish" {
		flags = append(flags, "--status", "done")
	}
	raw, err = call("set", flags...)
	if err != nil {
		return err
	}
	var result struct{ OK bool }
	if json.Unmarshal(raw, &result) != nil || !result.OK {
		return rejected
	}
	_, encoded, _ := strings.Cut(next, marker)
	var state record
	if json.Unmarshal([]byte(encoded), &state) != nil {
		return uncertain
	}
	state.ProtoReason, state.PRReason = "", ""
	return json.NewEncoder(os.Stdout).Encode(state)
}
