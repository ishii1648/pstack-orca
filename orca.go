package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func item(number string) (event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "orca", "bot", "item", "show", number, "--json").Output()
	if err != nil {
		return nil, err
	}
	var out event
	if err = json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	r := out.obj("result")
	if r.obj("item")["number"] != json.Number(number) {
		return nil, errors.New("item mismatch")
	}
	return r, nil
}

func (s *state) events() (map[string]event, error) {
	n, ok := s.Request["item"].(json.Number)
	if !ok {
		return nil, errors.New("invalid item")
	}
	r, err := item(string(n))
	if err != nil {
		return nil, err
	}
	rows, _ := r["events"].([]any)
	out := map[string]event{}
	for _, v := range rows {
		m, _ := v.(map[string]any)
		if id := event(m).str("id"); id != "" {
			out[id] = m
		}
	}
	return out, nil
}

func waitStatus(number, ref string) string {
	if n, err := strconv.Atoi(number); err != nil || n <= 0 || ref == "" {
		return "unknown"
	}
	r, err := item(number)
	if err != nil {
		return "unknown"
	}
	links, _ := r.obj("item")["links"].([]any)
	count := 0
	var active, unknown bool
	for _, v := range links {
		m, ok := v.(map[string]any)
		if !ok || m["kind"] == nil {
			return "unknown"
		}
		if m["kind"] != "automation" {
			continue
		}
		if m["ref"] == ref {
			count++
		}
		active = active || m["active"] == true
		unknown = unknown || m["active"] != false
	}
	if count != 1 {
		return "unknown"
	}
	if active {
		return "active"
	}
	if unknown {
		return "unknown"
	}
	rows, _ := r["events"].([]any)
	for _, v := range rows {
		m, _ := v.(map[string]any)
		row := event(m)
		if row["kind"] == "wait_ended" && row.obj("actor")["kind"] == "orca" && row.obj("data")["id"] == ref && row.obj("data").fields("runId") {
			return "ended"
		}
	}
	return "unknown"
}

var digestRE = regexp.MustCompile("^[0-9a-f]{64}$")

func presented(context, target, rev string) bool {
	contains := func(s string) bool {
		return regexp.MustCompile(`(^|[\s\p{Z}「（、。])` + regexp.QuoteMeta(s) + `($|[\s\p{Z}」）、。])`).MatchString(context)
	}
	if !contains(rev) {
		return false
	}
	if !digestRE.MatchString(rev) || (!strings.HasPrefix(target, "/tmp/") && !strings.HasPrefix(target, "/private/tmp/")) {
		return contains(target)
	}
	if !matches(target, rev) {
		return false
	}
	if contains(target) {
		return true
	}
	base, err := filepath.EvalSymlinks("/tmp")
	if err != nil || base != "/private/tmp" {
		return false
	}
	alias := "/private" + target
	if strings.HasPrefix(target, "/private/tmp/") {
		alias = strings.TrimPrefix(target, "/private")
	}
	a, err := os.Stat(alias)
	if err != nil {
		return false
	}
	b, err := os.Stat(target)
	return err == nil && contains(alias) && os.SameFile(a, b)
}

func (s *state) owner(e event, question, label string, card event) error {
	events, err := s.events()
	if err != nil {
		return err
	}
	prompt, reply := events[question], events[e.str("source")]
	if prompt.obj("actor")["kind"] != "bot" || !presented(prompt.obj("data").obj("ask").str("context"), card.str("target"), card.str("revision")) {
		return errors.New("presentation")
	}
	if reply.obj("actor")["kind"] != "owner" || reply.obj("data")["answers"] != question || reply.obj("data")["text"] != label {
		return errors.New("owner reply")
	}
	for _, old := range s.History {
		if old["source"] == e["source"] {
			return errors.New("used reply")
		}
	}
	return nil
}

func (s *state) present(g string, e event) error {
	on := s.Gates[g].Enabled
	if s.Active != nil || on == nil || !*on || g == "pr" && s.Needs["proto"] != nil {
		return errors.New("gate unavailable")
	}
	if !e.fields("target revision how delta rationale impact unknowns validation") {
		return errors.New("presentation details")
	}
	if e["alternative"] == true {
		a := s.Request.obj("alternatives").obj(g)
		if a == nil || a["target"] != e["target"] || a["when"] != e["when"] {
			return errors.New("alternative")
		}
	} else if g == "proto" && !e.fields("entry mock limits") || g == "pr" && !e.fields("url changes tests") {
		return errors.New("gate details")
	}
	if old := s.Returned[g]; old["target"] == e["target"] && old["revision"] == e["revision"] {
		return errors.New("retest a new version")
	}
	if s.Cards[g] != nil {
		s.invalidate(g, "")
	}
	s.Cards[g] = e
	return nil
}

func (s *state) answer(g string, e event) error {
	c := s.Cards[g]
	if c == nil || !e.fields("source") || s.Approved[g] != nil || e["actor"] != "owner" || c["id"] != e["card"] || c["target"] != e["target"] || c["revision"] != e["revision"] {
		return errors.New("wrong answer")
	}
	label := "試作を承認"
	if g == "pr" {
		label = "本成果物を承認"
	}
	switch e["decision"] {
	case "return":
		if !e.fields("feedback") {
			return errors.New("feedback")
		}
		label = "差し戻す"
	case "approve":
	default:
		return errors.New("ambiguous")
	}
	if err := s.owner(e, c.str("id"), label, c); err != nil {
		return err
	}
	if e["decision"] == "return" {
		if s.Returned == nil {
			s.Returned = map[string]event{}
		}
		s.Returned[g] = c
		s.invalidate(g, "")
	} else {
		s.Approved[g] = e
	}
	return nil
}
