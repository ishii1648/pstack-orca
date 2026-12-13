package bridge

import (
	"context"
	"crypto/sha256"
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
	"unicode/utf8"
)

type bot struct {
	ID, Name, Agent string
	Self, Paused    bool
	Server          json.RawMessage `json:",omitempty"`
}

var uncertain = errors.New("unknown result; reconcile the existing Item before proceeding")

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

var needHome = errors.New("open an existing active local Orca Bot Home (Claude Code or Codex) and run the command there")

// Only Orca identifies the calling Bot. Check before resolving
// the repository or recording a request.
func currentBot(bots []bot) (bot, error) {
	var self bot
	var ids []string
	for _, b := range bots {
		if b.ID == "" || slices.Contains(ids, b.ID) {
			return bot{}, needHome
		}
		ids = append(ids, b.ID)
		if b.Self {
			if self.ID != "" || b.Server != nil || b.Paused {
				return bot{}, needHome
			}
			self = b
		}
	}
	if self.ID == "" || (self.Agent != "claude" && self.Agent != "codex") {
		return bot{}, needHome
	}
	return self, nil
}

func privateDirectory(root string) error {
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return uncertain
	}
	return nil
}

type request struct {
	Key  string `json:"request"`
	Repo string `json:"repo"`
	Task string `json:"task"`
}

type trackedItem struct {
	item
	Title string
	Owner struct{ BotID string }
	Chat  struct{ Kind string }
}

func homeBot() (bot, error) {
	var roster struct{ Bots []bot }
	if call(&roster, "bot", "list") != nil {
		return bot{}, needHome
	}
	self, err := currentBot(roster.Bots)
	if err != nil {
		return bot{}, err
	}
	var result struct {
		Bot   string
		Chats []struct {
			Self, Home, Closed bool
			HomeOf             string
		}
	}
	if call(&result, "bot", "chats") != nil || result.Bot != self.Name {
		return bot{}, needHome
	}
	for _, c := range result.Chats {
		if c.Self && c.Home && !c.Closed && c.HomeOf == "owner" {
			return self, nil
		}
	}
	return bot{}, needHome
}

// Include finished Items and every page. A renamed Item is still the same
// request. A reused title with inconsistent data is not safe to run.
func lookup(botID, key string) (*trackedItem, error) {
	var found *trackedItem
	seen := map[string]bool{}
	cursor := ""
	for {
		if seen[cursor] {
			return nil, uncertain
		}
		seen[cursor] = true
		args := []string{"bot", "item", "list", "--all"}
		if cursor != "" {
			args = append(args, "--cursor", cursor)
		}
		var page struct {
			BotID, NextCursor string
			Items             []trackedItem
		}
		if call(&page, args...) != nil || page.BotID != botID || page.Items == nil {
			return nil, uncertain
		}
		for i := range page.Items {
			row := &page.Items[i]
			raw, _, _ := strings.Cut(row.Description, marker)
			var q request
			if json.Unmarshal([]byte(raw), &q) != nil || q.Key != key {
				if row.Title == "poteto-mode "+key {
					return nil, uncertain
				}
				continue
			}
			if found != nil || row.Number <= 0 || row.Version <= 0 || row.Owner.BotID != botID || row.Chat.Kind != "home" {
				return nil, uncertain
			}
			found = row
		}
		cursor = page.NextCursor
		if cursor == "" {
			return found, nil
		}
	}
}

// Keep only an opaque fence for a possibly lost add response. The Item is the
// sole source of truth for task, target, decisions and execution state.
func reserve(botID, key string) error {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return uncertain
	}
	root := filepath.Join(home, ".pstack-orca-requests")
	if err = os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	if err = privateDirectory(root); err != nil {
		return err
	}
	dir, err := os.Open(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	name := fmt.Sprintf("%x", sha256.Sum256([]byte(botID+"\x00"+key)))
	if err = os.Mkdir(filepath.Join(root, name), 0700); err != nil {
		return uncertain
	}
	return dir.Sync()
}

func report(row *trackedItem, q request, created bool) error {
	body, raw, ok := strings.Cut(row.Description, marker)
	var saved request
	var state record
	if !ok || json.Unmarshal([]byte(body), &saved) != nil || saved.Key != q.Key || saved.Task != q.Task || saved.Repo == "" || (q.Repo != "" && q.Repo != saved.Repo) || json.Unmarshal([]byte(raw), &state) != nil || state.Cards == nil || state.Returned == nil || state.ProtoReason == "" || state.PRReason == "" {
		return uncertain
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"created": created, "item": row.Number, "version": row.Version, "status": row.Status,
		"repo": saved.Repo, "request": saved.Key, "state": state,
	})
}

func Begin(args []string) error {
	self, err := homeBot()
	if err != nil {
		return err
	}
	if (len(args) != 6 && (len(args) != 8 || args[6] != "--repo")) || !idPattern.MatchString(args[0]) || strings.TrimSpace(args[1]) == "" || !utf8.ValidString(args[1]) {
		return errors.New("usage: pstack-orca begin KEY TASK PROTO PR PROTO_REASON PR_REASON [--repo /absolute/git/root]")
	}
	q := request{Key: args[0], Task: args[1]}
	if len(args) == 8 {
		q.Repo, err = TargetRoot(args[7])
		if err != nil {
			return err
		}
	}
	row, err := lookup(self.ID, q.Key)
	if err != nil {
		return err
	}
	if row != nil {
		return report(row, q, false)
	}
	if q.Repo == "" {
		q.Repo, err = assignedRoot(self)
		if err != nil {
			return needRepo
		}
	}
	body, err := json.Marshal(q)
	if err != nil {
		return err
	}
	ops, err := startArgs(string(body), append([]string{"start", "--repo", q.Repo}, args[2:6]...))
	if err != nil {
		return err
	}
	description, err := transition(item{Description: string(body)}, nil, ops)
	if err != nil {
		return err
	}
	if err = reserve(self.ID, q.Key); err != nil {
		return err
	}
	var reply struct{ Item trackedItem }
	added := call(&reply, "bot", "item", "add", "--status", "in-progress", "--title", "poteto-mode "+q.Key,
		"--description", description, "--done-means", "依頼の成果と検証根拠を示し、必要な承認を確認する。")
	row, err = lookup(self.ID, q.Key)
	if err != nil || row == nil || row.Description != description || row.Status != "in_progress" {
		return uncertain
	}
	return report(row, q, added == nil && reply.Item.Number == row.Number)
}
