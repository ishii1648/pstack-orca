package bridge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Notes are deliberately separate from the Item description. A note key
// identifies one immutable observation, including after a lost response.
type note struct {
	Repo, Bot, Request, Key, Revision   string
	Item, Version                       int
	Decision, Basis, Assumption, Result string
	ProtoReason, PRReason               string `json:",omitempty"`
	Correction                          string `json:",omitempty"`
}

var sensitive = regexp.MustCompile(`(?i)(-----BEGIN .*PRIVATE KEY|bearer\s+\S+|(?:token|password|api[_-]?key|secret)\s*[:=]|(?:sk-|gh[pousr]_|github_pat_)[a-zA-Z0-9_-]{12,}|://[^/\s]+:[^/\s]+@)`)

func concise(fields ...string) bool {
	for _, v := range fields {
		if strings.TrimSpace(v) == "" || !utf8.ValidString(v) || len([]rune(v)) > 500 || strings.ContainsAny(v, "\r\n") || sensitive.MatchString(v) {
			return false
		}
	}
	return true
}

func digest(v string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(v))) }

func privateDir(parts ...string) (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(dir) {
		return "", uncertain
	}
	for _, part := range parts {
		dir = filepath.Join(dir, part)
		if err = os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
		if privateDirectory(dir) != nil {
			return "", uncertain
		}
	}
	return dir, nil
}

// Publish only complete files and never replace another writer's record.
func publish(dir, name string, n note, replay bool) error {
	out, err := json.Marshal(n)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".writing-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(out); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if err = os.Link(f.Name(), path); err != nil {
		if replay && os.IsExist(err) {
			old, e := readRegular(path)
			if e == nil && bytes.Equal([]byte(old), out) {
				return nil
			}
		}
		return uncertain
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func (n note) store() error {
	dir, err := privateDir(".pstack-orca-decisions", digest(n.Repo))
	if err != nil {
		return err
	}
	return publish(dir, digest(fmt.Sprintf("%s/%d/%s", n.Bot, n.Item, n.Key))+".json", n, true)
}

// Record the original choices before adding the Item. A retry can then attach
// them by request key without reading today's TOML or calling item add again.
func stageGates(botID string, q request, ops []string) error {
	if sensitive.MatchString(q.Task) || sensitive.MatchString(q.Key) || !concise(ops[3:]...) {
		return rejected
	}
	revision := "unborn"
	if out, e := exec.Command("git", "-C", q.Repo, "rev-parse", "--verify", "HEAD").Output(); e == nil {
		revision = strings.TrimSpace(string(out))
	}
	n := note{Repo: q.Repo, Bot: botID, Request: q.Key, Revision: revision, Key: "gates",
		Decision: "prototype=" + ops[1] + " pr_open=" + ops[2], ProtoReason: ops[3], PRReason: ops[4], Assumption: "新規依頼の開始時", Result: "Gate 確定"}
	dir, err := privateDir(".pstack-orca-requests")
	if err != nil {
		return err
	}
	pending := filepath.Join(dir, digest(botID+"\x00"+q.Key))
	if os.Mkdir(pending, 0700) != nil {
		return uncertain
	}
	return publish(pending, "gates.json", n, false)
}

func attachGates(botID string, q request, num int, state record) error {
	dir, err := privateDir(".pstack-orca-requests")
	if err != nil {
		return err
	}
	pending := filepath.Join(dir, digest(botID+"\x00"+q.Key))
	if privateDirectory(pending) != nil {
		return uncertain
	}
	data, err := readRegular(filepath.Join(pending, "gates.json"))
	var n note
	if err != nil || json.Unmarshal([]byte(data), &n) != nil || n.Bot != botID || n.Request != q.Key || n.Repo != q.Repo || n.Key != "gates" || n.Decision != "prototype="+boolText(state.Proto)+" pr_open="+boolText(state.PR) {
		return uncertain
	}
	n.Item = num
	n.Version = 1
	return n.store()
}

func History(args []string) error {
	b, err := homeBot()
	if err != nil {
		return err
	}
	var root string
	switch {
	case len(args) == 0:
		root, err = assignedRoot(b)
	case len(args) == 2 && args[0] == "--repo":
		root, err = TargetRoot(args[1])
	default:
		return needRepo
	}
	if err != nil {
		return err
	}
	dir, err := privateDir(".pstack-orca-decisions", digest(root))
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	notes := []note{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, e := readRegular(filepath.Join(dir, entry.Name()))
		var n note
		if e != nil || json.Unmarshal([]byte(data), &n) != nil || n.Repo != root {
			return uncertain
		}
		notes = append(notes, n)
	}
	slices.SortFunc(notes, func(a, b note) int {
		if a.Item != b.Item {
			return a.Item - b.Item
		}
		return a.Version - b.Version
	})
	return json.NewEncoder(os.Stdout).Encode(notes)
}

func evidence(i item, ops []string) error {
	body, raw, exists := strings.Cut(i.Description, marker)
	var q request
	var state record
	if !exists || json.Unmarshal([]byte(body), &q) != nil || json.Unmarshal([]byte(raw), &state) != nil || state.Stop != "" || state.Finished != "" || i.Status == "done" || i.Status == "canceled" || !concise(ops[1:]...) {
		return rejected
	}
	root, err := TargetRoot(q.Repo)
	if err != nil || root != q.Repo {
		return needRepo
	}
	b, err := homeBot()
	if err != nil {
		return err
	}
	if i.Owner.BotID != b.ID || i.Chat.Kind != "home" {
		return rejected
	}
	if ops[0] == "review" {
		if len(ops) != 6 || state.Wait != "" || state.Permission != "" {
			return rejected
		}
		g, target, rev := ops[1], ops[2], ops[3]
		if !(g == "proto" && state.Proto || g == "pr" && state.PR && state.allowed("proto")) || state.Cards[g].Question != "" || state.Returned[g].Revision == rev {
			return rejected
		}
		for _, v := range ops[1:] {
			if strings.ContainsAny(v, "?？") {
				return errors.New("review the artifact as a whole without a list of questions")
			}
		}
		fmt.Printf("%s\n%s\n%s\n検証結果 %s\n制約 %s\n", g, target, rev, ops[4], ops[5])
		return nil
	}
	if (len(ops) != 7 && len(ops) != 8) || !idPattern.MatchString(ops[1]) || ops[1] == "gates" {
		return rejected
	}
	n := note{Repo: root, Bot: b.ID, Request: q.Key, Key: ops[1], Revision: ops[2], Item: i.Number, Version: i.Version,
		Decision: ops[3], Basis: ops[4], Assumption: ops[5], Result: ops[6]}
	if len(ops) == 8 {
		n.Correction = ops[7]
	}
	if err = n.store(); err != nil {
		return err
	}
	fmt.Println("true")
	return nil
}

func boolText(v bool) string {
	if v {
		return "on"
	}
	return "off"
}
