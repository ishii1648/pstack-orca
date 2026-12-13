package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

var gates = []string{"proto", "pr"}

func (s *state) plan() error {
	raw, _ := s.Request["jobs"].(json.RawMessage)
	d := json.NewDecoder(bytes.NewReader(raw))
	if t, _ := d.Token(); t != json.Delim('{') {
		return errors.New("jobs")
	}
	s.jobs = map[string][]string{}
	for d.More() {
		k, _ := d.Token()
		name, _ := k.(string)
		var deps []string
		if strings.TrimSpace(name) == "" || slices.Contains(gates, name) || name == "permission" || s.jobs[name] != nil || d.Decode(&deps) != nil || deps == nil {
			return errors.New("invalid job")
		}
		s.order = append(s.order, name)
		s.jobs[name] = deps
	}
	if len(s.jobs) == 0 {
		return errors.New("no jobs")
	}
	for name, deps := range s.jobs {
		for _, dep := range deps {
			if dep == name || (!slices.Contains(gates, dep) && dep != "permission" && s.jobs[dep] == nil) {
				return errors.New("invalid dependency")
			}
		}
	}
	return nil
}

func (s *state) validateDependencies() error {
	visiting, checked := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(j string) error {
		if visiting[j] {
			return fmt.Errorf("cyclic dependency at job %q", j)
		}
		if checked[j] || s.jobs[j] == nil {
			return nil
		}
		visiting[j] = true
		for _, dep := range s.jobs[j] {
			if err := visit(dep); err != nil {
				return err
			}
		}
		delete(visiting, j)
		checked[j] = true
		return nil
	}
	for _, j := range s.order {
		if err := visit(j); err != nil {
			return err
		}
	}
	return nil
}

func start(e event) (*state, error) {
	n, ok := e["item"].(json.Number)
	id, err := n.Int64()
	if !ok || err != nil || id <= 0 || e["owner"] != "owner" || !e.fields("goal scope product") {
		return nil, errors.New("invalid request")
	}
	for _, key := range []string{"allow", "forbid", "checks"} {
		if a, ok := e.list(key); !ok || key == "checks" && len(a) == 0 {
			return nil, errors.New(key)
		}
	}
	if _, ok := e["independent"].(bool); !ok {
		return nil, errors.New("independent")
	}
	s := &state{Request: e, Status: "running", Gates: map[string]gate{}, Done: map[string]event{}, Blocked: map[string]any{}, Approved: map[string]event{}, Cards: map[string]event{}, Checks: map[string]event{}, Attempts: map[string]int{}}
	if err := s.plan(); err != nil {
		return nil, err
	}
	if err := s.validateDependencies(); err != nil {
		return nil, err
	}
	if v, exists := e["prototype_only"]; exists {
		if _, ok := v.(bool); !ok {
			return nil, errors.New("prototype_only must be boolean")
		}
	}
	s.Final = e.str("final")
	if _, ok := e["final"]; !ok {
		s.Final = s.order[len(s.order)-1]
	}
	if s.jobs[s.Final] == nil {
		return nil, errors.New("final job")
	}
	for _, key := range gates {
		s.Gates[key] = gate{Source: "unknown"}
	}
	for _, source := range []string{"global_defaults", "project", "task"} {
		layer := e.obj(source)
		if _, ok := e[source]; ok && layer == nil {
			return nil, errors.New("settings")
		}
		for key, v := range layer {
			on, ok := v.(bool)
			if !ok || !slices.Contains(gates, key) {
				return nil, errors.New("settings")
			}
			s.Gates[key] = gate{&on, source}
		}
	}
	if e["permission"] != nil {
		p := e.obj("permission")
		if !p.fields("reason target action impact revision question label") || !slices.Contains([]string{"許可する", "複製を許可", "実施済み"}, p.str("label")) {
			return nil, errors.New("permission")
		}
	}
	if _, ok := e["alternatives"]; ok && e.obj("alternatives") == nil {
		return nil, errors.New("alternatives")
	}
	for key := range e.obj("alternatives") {
		if !slices.Contains(gates, key) || !e.obj("alternatives").obj(key).fields("agreement target when purpose") {
			return nil, errors.New("alternative")
		}
	}
	return s, nil
}

func (s *state) closed() bool {
	return s.Status == "success" || s.Status == "failed" || s.Status == "cancelled"
}

func (s *state) refresh() {
	s.Needs = map[string]any{}
	for _, g := range gates {
		v := s.Gates[g]
		if v.Enabled == nil {
			s.Needs[g] = "setting unknown"
		} else if *v.Enabled && s.Approved[g] == nil {
			s.Needs[g] = "presentation/approval"
		}
	}
	if p := s.Request.obj("permission"); p != nil {
		if s.Receipt == nil {
			s.Needs["permission"] = p
		}
	} else {
		for _, deps := range s.jobs {
			if slices.Contains(deps, "permission") {
				s.Needs["permission"] = "operation unknown"
			}
		}
	}
	s.Ready = []string{}
	s.Remaining = map[string][]string{}
	for _, j := range s.order {
		if s.Done[j] != nil {
			continue
		}
		left := []string{}
		for _, dep := range s.jobs[j] {
			if s.Needs[dep] != nil || s.jobs[dep] != nil && s.Done[dep] == nil {
				left = append(left, dep)
			}
		}
		s.Remaining[j] = left
		if len(left) == 0 && s.Blocked[j] == nil && s.Active == nil && !s.closed() && s.Status != "stopped" && s.Status != "unknown" {
			s.Ready = append(s.Ready, j)
		}
	}
	switch {
	case s.closed() || s.Status == "stopped" || s.Status == "unknown":
		return
	case s.Active != nil || len(s.Ready) > 0:
		s.Status = "running"
	case s.Wait != nil:
		s.Status = "waiting"
	case len(s.Blocked)+len(s.Needs)+len(s.Remaining) > 0:
		s.Status = "held"
	default:
		s.Status = "verify"
	}
}

func (s *state) invalidate(g, job string) {
	affected := map[string]bool{"pr": true}
	if g == "proto" {
		affected["proto"] = true
	}
	if job != "" {
		affected[job] = true
	}
	for {
		before := len(affected)
		for j, deps := range s.jobs {
			for _, dep := range deps {
				if affected[dep] {
					affected[j] = true
				}
			}
		}
		if before == len(affected) {
			break
		}
	}
	for name := range affected {
		delete(s.Done, name)
		delete(s.Cards, name)
		delete(s.Approved, name)
	}
	clear(s.Checks)
}

func (s *state) apply(e event) error {
	op := e.str("op")
	if s.closed() {
		return errors.New("closed")
	}
	if op == "stop" {
		s.Status = "stopped"
		s.StopID = e.str("id")
		return nil
	}
	if op == "resume" {
		if s.Status != "stopped" || e["actor"] != "owner" || !e.fields("source reconciliation") {
			return errors.New("release")
		}
		events, err := s.events()
		if err != nil {
			return err
		}
		r := events[e.str("source")]
		if r.obj("actor")["kind"] != "owner" || r.obj("data")["text"] != "停止解除 "+s.StopID {
			return errors.New("owner release")
		}
		s.Status = "running"
		if s.Active != nil {
			s.Status = "unknown"
		}
		return nil
	}
	if s.Status == "stopped" {
		return errors.New("stopped")
	}
	j, g := e.str("job"), e.str("gate")
	switch op {
	case "failed", "cancelled":
		if !e.fields("reason unperformed") {
			return errors.New("reason and unperformed required")
		}
		s.Status = op
	case "unknown":
		if s.Active == nil {
			return errors.New("no attempt")
		}
		s.Status = "unknown"
	case "claim", "hold", "wait":
		if !slices.Contains(s.Ready, j) {
			return errors.New("not ready")
		}
		if op == "claim" {
			s.Active = e
			break
		}
		if !e.fields("reason until") {
			return errors.New("hold details")
		}
		if op == "wait" {
			if s.Wait != nil || !e.fields("registration deadline") {
				return errors.New("invalid wait")
			}
			s.Wait = e
		}
		s.Blocked[j] = e
	case "wake":
		if s.Wait == nil || e["registration"] != s.Wait["registration"] || !e.fields("evidence") {
			return errors.New("wrong wait")
		}
		j = s.Wait.str("job")
		s.Wait = nil
		if e["satisfied"] == true {
			delete(s.Blocked, j)
		} else {
			s.Blocked[j] = "condition unconfirmed"
		}
	case "unblock":
		if !e.fields("evidence") || s.Blocked[j] == nil || j == s.Wait.str("job") {
			return errors.New("not held")
		}
		delete(s.Blocked, j)
	case "report", "retry", "missing":
		if s.Active == nil || e["attempt"] != s.Active["id"] {
			return errors.New("stale attempt")
		}
		j = s.Active.str("job")
		switch op {
		case "report":
			proof := e.obj("proof")
			if steps, ok := proof.list("steps"); !ok || len(steps) == 0 || !proof.fields("playbook why source artifact") || !e.fields("revision") {
				return errors.New("evidence")
			}
			s.Done[j] = e
			clear(s.Checks)
		case "retry":
			if !e.fields("cause correction") {
				return errors.New("retry details")
			}
			if s.Attempts[j] >= 1 || e["changed"] != true {
				s.Blocked[j] = "retry stopped: " + e.str("cause")
			}
			s.Attempts[j]++
		case "missing":
			if !e.fields("feature impact") {
				return errors.New("missing details")
			}
			s.Blocked[j] = e
		}
		s.Active = nil
		s.Status = "running"
	case "revise":
		from := e.str("from_gate")
		if s.Active != nil || s.Done[j] == nil || !e.fields("reason") || !slices.Contains(gates, from) {
			return errors.New("not settled")
		}
		s.invalidate(from, j)
	case "present":
		return s.present(g, e)
	case "answer":
		return s.answer(g, e)
	case "permission":
		p := s.Request.obj("permission")
		if p == nil || e["actor"] != "owner" || !e.fields("source evidence") || !reflect.DeepEqual(p, e.obj("operation")) {
			return errors.New("wrong permission")
		}
		if err := s.owner(e, p.str("question"), p.str("label"), p); err != nil {
			return err
		}
		s.Receipt = e
	case "check":
		conditions, _ := s.Request.list("checks")
		passed, ok := e["passed"].(bool)
		if s.Status != "verify" || !ok || !slices.Contains(conditions, e.str("condition")) || !e.fields("revision evidence author verifier") || e["revision"] != s.Done[s.Final]["revision"] {
			return errors.New("not verifiable")
		}
		if passed && s.Request["independent"] == true && e["author"] == e["verifier"] {
			return errors.New("self review")
		}
		s.Checks[e.str("condition")] = e
	case "finish":
		if s.Status != "verify" || !e.fields("revision result unperformed safety") || e["authorized"] != true || e["safe"] != true {
			return errors.New("incomplete or unauthorized")
		}
		conditions, _ := s.Request.list("checks")
		for _, c := range conditions {
			if s.Checks[c]["passed"] != true || s.Checks[c]["revision"] != e["revision"] {
				return fmt.Errorf("incomplete: %s", c)
			}
		}
		for _, k := range gates {
			if card := s.Cards[k]; card != nil && (k == "pr" || s.Request["prototype_only"] == true) && card["revision"] != e["revision"] {
				return errors.New("version changed")
			}
		}
		s.Status = "success"
		s.Result = e
	default:
		return errors.New("unknown operation")
	}
	return nil
}
