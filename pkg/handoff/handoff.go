package handoff

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
)

type bot struct {
	ID, Name, Agent string
	Self, Paused    bool
	Server          json.RawMessage `json:",omitempty"`
}
type delivery struct {
	Request                          request
	Origin, Agent, Token, CLI, Skill string
	Before                           []string
	Phase                            string
	Target                           string
	Item                             int
}

var conflict = errors.New("request, origin or destination mismatch; no new action")
var uncertain = errors.New("outcome unknown; reconcile the original card or destination Item, do not reissue")

func call(dest any, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "orca", append(args, "--environment", "local", "--json")...).Output()
	if err != nil {
		return err
	}
	var reply struct {
		OK     bool
		Result json.RawMessage
	}
	if json.Unmarshal(out, &reply) != nil || !reply.OK || json.Unmarshal(reply.Result, dest) != nil {
		return uncertain
	}
	return nil
}

func save(path string, d delivery) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".request-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(d)
	if e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	if e = os.Rename(f.Name(), path); e != nil {
		return e
	}
	dir, e := os.Open(filepath.Dir(path))
	if e != nil {
		return e
	}
	defer dir.Close()
	return dir.Sync()
}
func (d delivery) purpose() string {
	text := fmt.Sprintf("%s Bot。対象は %s のみ。許可されるまで読み取りと報告のみ。pstack-id=%s", d.Request.Mode, d.Request.Repo, d.Token)
	if d.Request.Task != "" {
		text += fmt.Sprintf(" 初回 Home 起動時に必ず %s receive --request %s を実行。status=received のときだけ返された Skill を読み、指定の既存 Item で task を poteto-mode に一度渡して直ちに進める。再入力不要。", d.CLI, d.Request.ID)
	}
	return text
}

var needHome = errors.New("open an existing active local Orca Bot Home (Claude Code or Codex) and run the command there")

// Only Orca identifies the calling Bot. Check before reading task files, resolving
// the repository or touching the handoff directory.
func currentBot(bots []bot) (bot, []string, error) {
	var self bot
	var ids []string
	for _, b := range bots {
		if b.ID == "" || slices.Contains(ids, b.ID) {
			return bot{}, nil, needHome
		}
		ids = append(ids, b.ID)
		if b.Self {
			if self.ID != "" || b.Server != nil || b.Paused {
				return bot{}, nil, needHome
			}
			self = b
		}
	}
	if self.ID == "" || (self.Agent != "claude" && self.Agent != "codex") {
		return bot{}, nil, needHome
	}
	return self, ids, nil
}

func privateDirectory(root string) error {
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return conflict
	}
	return nil
}

func Run(args []string) error {
	if len(args) == 0 || (args[0] != "create" && args[0] != "receive") {
		return usage
	}
	var roster struct {
		Bots        []bot
		Unreachable []json.RawMessage
	}
	if err := call(&roster, "bot", "list"); err != nil {
		return fmt.Errorf("cannot verify caller with orca bot list (%v); %w", err, needHome)
	}
	bots := roster.Bots
	self, ids, err := currentBot(bots)
	if err != nil {
		return err
	}
	if len(roster.Unreachable) > 0 {
		return conflict
	}
	var q request
	create := args[0] == "create"
	if create {
		q, err = parse(args[1:], self)
		if err != nil {
			return err
		}
	} else {
		if len(args) != 3 || args[1] != "--request" || !idPattern.MatchString(args[2]) {
			return usage
		}
		q.ID = args[2]
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return conflict
	}
	root := filepath.Join(home, ".pstack-orca-handoffs")
	if create {
		if err = os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	if err := privateDirectory(root); err != nil {
		return err
	}
	lock, err := os.Open(root)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	path := filepath.Join(root, q.ID+".json")
	data, e := os.ReadFile(path)
	var d delivery
	if os.IsNotExist(e) && create {
		for _, b := range bots {
			if strings.EqualFold(b.Name, q.Name) {
				return conflict
			}
		}
		entries, e := os.ReadDir(root)
		if e != nil {
			return e
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			raw, e := os.ReadFile(filepath.Join(root, entry.Name()))
			var prior delivery
			if e != nil || json.Unmarshal(raw, &prior) != nil || strings.EqualFold(prior.Request.Name, q.Name) || (q.Mode == "project" && prior.Request.Mode == "project" && prior.Request.Repo == q.Repo) {
				return conflict
			}
		}
		cli, e := os.Executable()
		if e != nil || !safePath.MatchString(cli) {
			return errors.New("use an absolute CLI path without spaces or shell syntax")
		}
		skill, e := installedSkill(self.Agent)
		if e != nil {
			return e
		}
		nonce := make([]byte, 16)
		if _, e = rand.Read(nonce); e != nil {
			return e
		}
		d = delivery{Request: q, Origin: self.ID, Agent: self.Agent, Token: fmt.Sprintf("%x", nonce), CLI: cli, Skill: skill, Before: ids}
		if len(utf16.Encode([]rune(d.purpose()))) > 1000 {
			return usage
		}
		return d.offer(path)
	}
	if e != nil || json.Unmarshal(data, &d) != nil || d.Request.ID != q.ID || len(d.Token) != 32 || len(d.Before) == 0 || d.Agent != self.Agent {
		return conflict
	}
	if create && (self.ID != d.Origin || q != d.Request) {
		return conflict
	}
	var target bot
	for _, b := range bots {
		if !strings.EqualFold(b.Name, d.Request.Name) {
			continue
		}
		if target.ID != "" || b.Name != d.Request.Name || b.Agent != d.Agent || b.Server != nil || b.Paused || slices.Contains(d.Before, b.ID) {
			return conflict
		}
		target = b
	}
	if target.ID == "" {
		if create && d.Phase == "offered" {
			return d.report("unconfirmed")
		}
		return uncertain
	}
	if (!create && self.ID != target.ID) || (d.Target != "" && d.Target != target.ID) || !gitRoot(d.Request.Repo) {
		return conflict
	}
	soul, e := botSoul(filepath.Join(home, ".orca", "bots"), target)
	if e != nil || !strings.Contains(soul, d.purpose()) {
		return conflict
	}
	if d.Target == "" {
		d.Target = target.ID
		d.Phase = "confirmed"
		if e = save(path, d); e != nil {
			return e
		}
	}
	if create || d.Request.Task == "" {
		return d.report(d.Phase)
	}
	return d.receive(path)
}

func (d delivery) report(status string) error {
	result := map[string]any{"status": status, "name": d.Request.Name, "request": d.Request.ID, "target": d.Target, "item": d.Item}
	if status == "received" {
		result["task"] = d.Request.Task
		result["repo"] = d.Request.Repo
		result["skill"] = d.Skill
		result["cli"] = d.CLI
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func (d delivery) offer(path string) error {
	d.Phase = "offering"
	if err := save(path, d); err != nil {
		return err
	}
	var res struct{ Offered bool }
	if call(&res, "bot", "create", "--offer", "--name", d.Request.Name, "--agent", d.Agent, "--purpose", d.purpose()) != nil || !res.Offered {
		return uncertain
	}
	d.Phase = "offered"
	if err := save(path, d); err != nil {
		return err
	}
	return d.report("offered")
}
