package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type delivery struct {
	source, target, digest, requires string
	deadline                         json.Number
}

func (s *state) localPlan(path string) (map[string]delivery, error) {
	r := s.Request
	root := r.str("scope")
	real, err := filepath.EvalSymlinks(root)
	info, statErr := os.Stat(root)
	if err != nil || statErr != nil || !info.IsDir() || !filepath.IsAbs(root) || real != root || r.obj("local") == nil {
		return nil, errors.New("use a private absolute directory and local plan")
	}
	allow, _ := r.list("allow")
	forbid, _ := r.list("forbid")
	plan := map[string]delivery{}
	targets := map[string]bool{}
	for job := range r.obj("local") {
		spec := r.obj("local").obj(job)
		d := delivery{source: spec.str("source"), target: spec.str("target"), digest: spec.str("sha256")}
		if s.jobs[job] == nil || !spec.fields("source target sha256") || !digestRE.MatchString(d.digest) {
			return nil, errors.New("invalid local job")
		}
		for _, name := range []string{d.source, d.target} {
			p := filepath.Join(root, name)
			if filepath.Base(name) != name || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\x00") || p == path || p == path+".lock" {
				return nil, errors.New("reserved or invalid file name")
			}
		}
		grant := "create:" + d.target
		if targets[d.target] || d.source == d.target || !slices.Contains(allow, grant) || slices.Contains(forbid, grant) {
			return nil, errors.New("duplicate or unauthorized output")
		}
		targets[d.target] = true
		if v, ok := spec["deadline"]; ok {
			d.deadline, _ = v.(json.Number)
			if f, err := d.deadline.Float64(); err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
				return nil, errors.New("deadline must be epoch seconds")
			}
		}
		if _, ok := spec["requires"]; ok {
			name := spec.str("requires")
			if !spec.fields("requires") || !filepath.IsLocal(name) {
				return nil, errors.New("skill outside scope")
			}
			d.requires = filepath.Join(root, name)
			if dest, err := filepath.EvalSymlinks(d.requires); err == nil && !strings.HasPrefix(dest, root+"/") {
				return nil, errors.New("skill outside scope")
			}
		}
		d.source = filepath.Join(root, d.source)
		d.target = filepath.Join(root, d.target)
		plan[job] = d
	}
	return plan, nil
}

func matches(path, digest string) bool {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && fmt.Sprintf("%x", sha256.Sum256(data)) == digest
}

func (d delivery) verify(name string) error {
	a, err := os.Lstat(filepath.Join(filepath.Dir(d.target), name))
	b, other := os.Lstat(d.target)
	if filepath.Base(name) != name || !strings.HasPrefix(name, ".delivery-") || err != nil || other != nil || !os.SameFile(a, b) || !matches(d.target, d.digest) {
		return errors.New("output absent, changed or replaced: " + d.target)
	}
	return nil
}

func deliver(path string) (response, error) {
	for {
		f, err := lock(path)
		if err != nil {
			return response{}, err
		}
		s, err := load(path)
		var poll bool
		if err == nil {
			poll, err = s.advance(path)
		}
		f.Close()
		if err != nil {
			return response{}, err
		}
		if poll {
			time.Sleep(150 * time.Millisecond)
		} else if s != nil && s.settled {
			return response{state: s}, nil
		}
	}
}

func (s *state) write(path, op string, e event) error {
	id := fmt.Sprintf("local-%d", s.Seq+1)
	for _, old := range s.History {
		if old["id"] == id {
			return errors.New("reserved event id already used")
		}
	}
	e["op"] = op
	e["id"] = id
	e["at"] = s.Seq
	if err := s.apply(e); err != nil {
		return err
	}
	_, err := s.save(path, e)
	return err
}

func (s *state) report(path string, d delivery, effect string) error {
	a := s.Active
	if err := d.verify(a.str("stage")); err != nil {
		return err
	}
	return s.write(path, "report", event{"attempt": a["id"], "stage": a["stage"], "revision": d.digest, "proof": a["proof"], "effect": effect})
}

func (s *state) advance(path string) (bool, error) {
	if s.closed() || s.Status == "unknown" || s.Status == "stopped" {
		s.settled = true
		return false, nil
	}
	plan, err := s.localPlan(path)
	if err != nil {
		return false, err
	}
	for job, r := range s.Done {
		if d, ok := plan[job]; ok {
			if err := d.verify(r.str("stage")); err != nil {
				return false, err
			}
		}
	}
	if s.Active != nil {
		d, ok := plan[s.Active.str("job")]
		if !ok || s.Active["stage"] == nil {
			s.settled = true
			return false, nil
		}
		return false, s.report(path, d, "recovered")
	}
	waiting, localWait := plan[s.Wait.str("job")]
	if localWait {
		valid := matches(waiting.source, waiting.digest)
		deadline, err := strconv.ParseFloat(s.Wait.str("deadline"), 64)
		if err != nil {
			return false, err
		}
		if valid || float64(time.Now().UnixNano())/1e9 >= deadline {
			proof := waiting.digest
			if !valid {
				proof = "deadline without expected input"
			}
			return false, s.write(path, "wake", event{"registration": s.Wait["registration"], "satisfied": valid, "evidence": proof})
		}
	}
	for _, job := range s.Ready {
		d, ok := plan[job]
		if !ok {
			continue
		}
		if d.requires != "" {
			data, err := os.ReadFile(d.requires)
			if err != nil || !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
				kind := "ValueError"
				if os.IsNotExist(err) {
					kind = "FileNotFoundError"
				} else if err != nil {
					kind = "OSError"
				}
				if err := s.write(path, "claim", event{"job": job}); err != nil {
					return false, err
				}
				return false, s.write(path, "missing", event{"attempt": s.Active["id"], "feature": s.Request.obj("local").obj(job)["requires"], "impact": job + " not performed: " + kind})
			}
		}
		if !matches(d.source, d.digest) {
			if d.deadline == "" {
				return false, s.write(path, "hold", event{"job": job, "reason": "input missing or changed", "until": d.digest})
			}
			if s.Wait != nil {
				continue
			}
			return false, s.write(path, "wait", event{"job": job, "registration": fmt.Sprintf("local-input-%d", s.Seq), "reason": "waiting for " + filepath.Base(d.source), "until": d.digest, "deadline": string(d.deadline)})
		}
		return false, s.create(path, job, d)
	}
	s.settled = !localWait
	return localWait, nil
}

func (s *state) create(path, job string, d delivery) error {
	if _, err := os.Lstat(d.target); !os.IsNotExist(err) {
		return errors.New("output already exists or inaccessible")
	}
	data, err := os.ReadFile(d.source)
	if err != nil {
		return err
	}
	tmp, err := stage(filepath.Dir(d.target), ".delivery-", data)
	if err != nil {
		return err
	}
	if !matches(tmp, d.digest) {
		return errors.New("source changed")
	}
	proof := map[string]any{"playbook": "not applicable (file delivery only)", "why": "create once", "source": d.source, "artifact": d.target, "steps": []any{"expected SHA-256", "same staged file"}}
	if err = s.write(path, "claim", event{"job": job, "stage": filepath.Base(tmp), "proof": proof}); err != nil {
		return err
	}
	if err = os.Link(tmp, d.target); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "created", filepath.Base(d.target))
	return s.report(path, d, "created")
}
