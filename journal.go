package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
)

type event map[string]any

func (e event) str(key string) string { v, _ := e[key].(string); return v }
func (e event) obj(key string) event  { v, _ := e[key].(map[string]any); return v }
func (e event) fields(names string) bool {
	for _, key := range strings.Fields(names) {
		if strings.TrimSpace(e.str(key)) == "" {
			return false
		}
	}
	return true
}
func (e event) list(key string) ([]string, bool) {
	a, ok := e[key].([]any)
	out := []string{}
	for _, v := range a {
		s, ok := v.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return nil, false
		}
		out = append(out, s)
	}
	return out, ok
}

func (e *event) UnmarshalJSON(data []byte) error {
	var m map[string]any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&m); err != nil {
		return err
	}
	if m == nil {
		return errors.New("expected object")
	}
	if _, ok := m["jobs"]; ok {
		var raw struct {
			Jobs json.RawMessage `json:"jobs"`
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
		m["jobs"] = raw.Jobs
	}
	*e = m
	return nil
}

type gate struct {
	Enabled *bool  `json:"enabled"`
	Source  string `json:"source"`
}
type state struct {
	Request   event               `json:"request"`
	Final     string              `json:"final"`
	Gates     map[string]gate     `json:"gates"`
	History   []event             `json:"history"`
	Done      map[string]event    `json:"done"`
	Blocked   map[string]any      `json:"blocked"`
	Approved  map[string]event    `json:"approved"`
	Cards     map[string]event    `json:"cards"`
	Attempts  map[string]int      `json:"attempts"`
	Checks    map[string]event    `json:"checks"`
	Status    string              `json:"status"`
	Seq       int                 `json:"seq"`
	Remaining map[string][]string `json:"remaining"`
	Needs     map[string]any      `json:"needs"`
	Ready     []string            `json:"ready"`
	Active    event               `json:"active,omitempty"`
	Wait      event               `json:"wait,omitempty"`
	Returned  map[string]event    `json:"returned,omitempty"`
	Receipt   event               `json:"receipt,omitempty"`
	Result    event               `json:"result,omitempty"`
	StopID    string              `json:"stop_id,omitempty"`
	order     []string
	settled   bool
	jobs      map[string][]string
}

func lock(path string) (*os.File, error) {
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
func stage(dir, prefix string, data []byte) (string, error) {
	f, err := os.CreateTemp(dir, prefix)
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
func load(path string) (*state, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s state
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if !json.Valid(data) || d.Decode(&s) != nil || s.Seq < 1 || s.Seq != len(s.History) || s.Done == nil || s.Blocked == nil || s.Gates == nil || s.Approved == nil || s.Checks == nil || s.Cards == nil || s.Attempts == nil {
		return nil, errors.New("invalid journal")
	}
	if err := s.plan(); err != nil {
		return nil, err
	}
	return &s, nil
}

type response struct {
	*state
	Dispatch any `json:"dispatch"`
}

func (s *state) save(path string, e event) (response, error) {
	s.History = append(s.History, e)
	s.Seq++
	s.refresh()
	data, err := json.Marshal(s)
	if err != nil {
		return response{}, err
	}
	tmp, err := stage(filepath.Dir(path), ".state-", data)
	if err != nil {
		return response{}, err
	}
	if err = os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return response{}, err
	}
	r := response{state: s}
	if e.str("op") == "claim" {
		r.Dispatch = e["id"]
	}
	return r, nil
}

func sameEvent(a, b event) bool {
	for k, v := range a {
		if k == "at" {
			continue
		}
		if k == "jobs" {
			var x, y bytes.Buffer
			raw, ok := b[k].(json.RawMessage)
			if !ok || json.Compact(&x, v.(json.RawMessage)) != nil || json.Compact(&y, raw) != nil || !bytes.Equal(x.Bytes(), y.Bytes()) {
				return false
			}
		} else if w, ok := b[k]; !ok || !reflect.DeepEqual(v, w) {
			return false
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok && k != "at" {
			return false
		}
	}
	return true
}

func update(path string, in io.Reader, local bool) (response, error) {
	var e event
	data, err := io.ReadAll(in)
	if err != nil {
		return response{}, err
	}
	if err = json.Unmarshal(data, &e); err != nil {
		return response{}, err
	}
	if local && e.str("op") != "start" {
		return response{}, errors.New("expected start")
	}
	f, err := lock(path)
	if err != nil {
		return response{}, err
	}
	defer f.Close()
	s, err := load(path)
	if err != nil && !os.IsNotExist(err) {
		return response{}, err
	}
	if e.str("op") == "show" && s != nil {
		return response{state: s}, nil
	}
	if !e.fields("id op") {
		return response{}, errors.New("id and op required")
	}
	seq := 0
	if s != nil {
		seq = s.Seq
		for _, old := range s.History {
			if old["id"] == e["id"] {
				if !sameEvent(old, e) {
					return response{}, errors.New("conflicting replay")
				}
				return response{state: s}, nil
			}
		}
	}
	if e["op"] != "stop" && e["at"] != json.Number(fmt.Sprint(seq)) {
		return response{}, errors.New("reload")
	}
	if s == nil {
		if e["op"] != "start" {
			return response{}, errors.New("start first")
		}
		s, err = start(e)
		if err == nil && local {
			_, err = s.localPlan(path)
		}
	} else {
		err = s.apply(e)
	}
	if err != nil {
		return response{}, err
	}
	return s.save(path, e)
}
