package setup

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode"
)

type botID string
type botIdentity struct {
	ID   botID  `json:"id"`
	Name string `json:"name"`
}
type project struct {
	Agent string      `json:"agent,omitempty"`
	Bot   botIdentity `json:"bot"`
	Repo  string      `json:"repo"`
	Skill string      `json:"skill"`
	State string      `json:"state"`
	Gates struct {
		Proto bool `json:"proto"`
		PR    bool `json:"pr"`
	} `json:"project"`
}

func (p project) block() string { return p.namedBlock("Task Bot", false) }

// Legacy wording is accepted only when the entire managed block matches.
func (p project) namedBlock(label string, legacy bool) string {
	gate, reply, instruction := "Human Gate", "オーナーの回答", "個別の指定"
	if legacy {
		gate, reply, instruction = "Gate", "本人回答", "本人の指定"
	}
	data, _ := json.Marshal(p)
	if p.Agent != "" {
		return begin + "\n" + string(data) + `
既存の方針と権限を優先する。対象は repo に限定する。poteto-mode の依頼とその続報では、指定製品の有効な pstack-orca プラグインの poteto-mode を ` + label + ` 自身が実行する。` + gate + ` の初期値は project を使い、個別指定を優先する。進行は Orca Item に記録する。旧記録は変更しない。
` + end + "\n"
	}
	return begin + "\n" + string(data) + `
既存方針と読み取り専用の制約を常に優先する。この設定は権限を追加しない。競合・対象不明なら停止する。
許可範囲内で ` + label + ` として依頼・続報・担当報告・` + reply + `・再開のたびに skill の絶対パスを読み適用する。
repo だけを対象とし state/item-番号.json に記録する。start に project を転記し、依頼指定優先、未設定 ` + gate + ` は保留する。
` + instruction + `がなくても Codex Worker に worker.md で poteto-mode を適用する。変更・push・PR・公開・マージの権限を推定しない。
` + end + "\n"
}

const begin = "<!-- pstack-orca:begin -->"
const end = "<!-- pstack-orca:end -->"

var outsidePolicy = regexp.MustCompile(`(?i)(project|task)-bot/SKILL\.md|"(proto|pr)"\s*:|\b(proto|pr)\s*=\s*(true|false)|pstack-orca:`)

func (p project) render(old string) (string, error) {
	prefix, rest, managed := strings.Cut(old, begin+"\n")
	suffix := ""
	if managed {
		line, _, _ := strings.Cut(rest, "\n")
		var prev project
		if (prefix != "" && !strings.HasSuffix(prefix, "\n")) || json.Unmarshal([]byte(line), &prev) != nil {
			return "", errors.New("invalid SOUL.md management block")
		}
		var valid bool
		suffix, valid = strings.CutPrefix(old, prefix+prev.block())
		if !valid {
			suffix, valid = strings.CutPrefix(old, prefix+prev.namedBlock("Task Bot", true))
		}
		if !valid {
			suffix, valid = strings.CutPrefix(old, prefix+prev.namedBlock("Project Bot", true))
		}
		if !valid {
			return "", errors.New("conflicting SOUL.md managed content")
		}
		if prev == p && !outsidePolicy.MatchString(prefix) && !outsidePolicy.MatchString(suffix) {
			return old, nil
		}
		if prev.Bot != p.Bot || prev.Repo != p.Repo || prev.State != p.State {
			return "", errors.New("existing Task Bot identity, repo or state mismatch")
		}
	} else {
		prefix += "\n\n"
	}
	if outsidePolicy.MatchString(prefix) || outsidePolicy.MatchString(suffix) {
		return "", errors.New("conflicting policy or marker outside managed section")
	}
	return prefix + p.block() + suffix, nil
}

func regular(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return "", fmt.Errorf("expected nonempty regular file: %s", path)
	}
	b, err := os.ReadFile(path)
	return string(b), err
}

func directory(path string, private, create bool) error {
	if create {
		if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	actual, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if actual != path || !info.IsDir() || private && (info.Mode().Perm() != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid())) {
		return fmt.Errorf("unsafe directory: %s", path)
	}
	return nil
}

func (p project) dependencies(doctor bool) error {
	var issues []error
	if _, err := exec.LookPath(p.Agent); err != nil {
		issues = append(issues, err)
	}
	top, err := exec.Command("git", "-C", p.Repo, "rev-parse", "--show-toplevel").Output()
	if err != nil || strings.TrimSuffix(string(top), "\n") != p.Repo {
		issues = append(issues, fmt.Errorf("expected Git root: %s", p.Repo))
	}
	data, err := regular(p.Skill)
	if err != nil {
		issues = append(issues, err)
	} else if !strings.Contains(data, "\nname: poteto-mode\n") {
		issues = append(issues, errors.New("invalid poteto-mode entry"))
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(p.Skill)))
	setupFile := "skills/setup-task-bot/SKILL.md"
	if doctor {
		if _, err := os.Lstat(filepath.Join(root, setupFile)); os.IsNotExist(err) {
			setupFile = "skills/setup-project-bot/SKILL.md"
		}
	}
	for _, file := range []string{setupFile, "orca.md", "dispatch.md", "pstack/skills/poteto-mode/SKILL.md", "pstack/skills/poteto-mode/worker.md"} {
		if _, err := regular(filepath.Join(root, file)); err != nil {
			issues = append(issues, err)
		}
	}
	return errors.Join(issues...)
}

func orcaSetup(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "orca", append(args, "--environment", "local", "--json")...).Output()
	if err != nil {
		return nil, fmt.Errorf("orca bot %s: %w", args[1], err)
	}
	return data, nil
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

type rosterBot struct {
	botIdentity
	Agent  string
	Server json.RawMessage
	Paused bool
	Self   bool
}

func inventory() (map[botID]rosterBot, error) {
	data, err := orcaSetup("bot", "list")
	if err != nil {
		return nil, err
	}
	var out struct {
		OK     bool
		Result struct {
			Bots        []rosterBot
			Unreachable []json.RawMessage
		}
	}
	if json.Unmarshal(data, &out) != nil || !out.OK || out.Result.Bots == nil || len(out.Result.Unreachable) > 0 {
		return nil, errors.New("incomplete orca bot list")
	}
	bots := map[botID]rosterBot{}
	for _, b := range out.Result.Bots {
		if !validID.MatchString(string(b.ID)) || b.Name == "" || bots[b.ID].ID != "" {
			return nil, errors.New("invalid or duplicate bot identity")
		}
		bots[b.ID] = b
	}
	return bots, nil
}

func (b botIdentity) soul(home string) (string, error) {
	root := filepath.Join(home, ".orca/bots")
	if err := directory(root, false, false); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	found := ""
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		data, err := regular(filepath.Join(dir, "bot.json"))
		if err != nil {
			return "", err
		}
		var local botIdentity
		if json.Unmarshal([]byte(data), &local) != nil || local.ID == "" || local.Name == "" {
			return "", errors.New("invalid local bot.json")
		}
		if local.ID == b.ID || strings.EqualFold(local.Name, b.Name) {
			if local != b || found != "" {
				return "", errors.New("ambiguous local bot identity")
			}
			found = filepath.Join(dir, "SOUL.md")
		}
	}
	if found == "" {
		return "", errors.New("no matching local bot.json")
	}
	return found, nil
}

func Run(args []string) error {
	if len(args) == 0 || (args[0] != "init" && args[0] != "doctor") {
		return errors.New("expected init or doctor")
	}
	doctor := args[0] == "doctor"
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	var p project
	var id, apply string
	f.StringVar(&p.Agent, "agent", "codex", "codex or claude")
	f.StringVar(&p.Bot.Name, "name", "", "exact local Bot name")
	f.StringVar(&id, "id", "", "existing Bot ID")
	fresh := f.Bool("new", false, "offer once from Bot chat or reconcile creation")
	f.StringVar(&p.Repo, "repo", "", "absolute Git root")
	f.StringVar(&p.Skill, "skill", "", "absolute poteto-mode/SKILL.md")
	f.BoolVar(&p.Gates.Proto, "proto", true, "Human Gate at prototype completion")
	f.BoolVar(&p.Gates.PR, "pr", false, "Human Gate at PR open")
	f.StringVar(&apply, "apply", "", "reviewed SOUL.md plan digest")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if p.Agent != "codex" && p.Agent != "claude" {
		return errors.New("invalid agent")
	}
	p.Bot.ID = botID(id)
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if p.Bot.Name == "" || strings.HasPrefix(p.Bot.Name, "-") || strings.TrimSpace(p.Bot.Name) != p.Bot.Name {
		return errors.New("expected exact Bot --name")
	}
	if !filepath.IsAbs(home) || !filepath.IsAbs(p.Repo) || !filepath.IsAbs(p.Skill) || filepath.Clean(p.Skill) != p.Skill || !strings.HasSuffix(p.Skill, "/skills/poteto-mode/SKILL.md") {
		return errors.New("expected absolute HOME, --repo and --skill ending in /skills/poteto-mode/SKILL.md")
	}
	if f.NArg() != 0 || doctor && (*fresh || apply != "") || *fresh != (id == "") || id != "" && !validID.MatchString(id) {
		return errors.New("require --name NAME (--id ID | init only: --new) --repo ABS --skill ABS/skills/poteto-mode/SKILL.md")
	}
	for _, v := range []string{home, p.Repo, p.Skill, p.Bot.Name} {
		if strings.IndexFunc(v, unicode.IsControl) >= 0 || strings.Contains(v, "pstack-orca:") {
			return errors.New("invalid path or name")
		}
	}
	bots, err := inventory()
	if issues := errors.Join(err, p.dependencies(doctor)); issues != nil {
		return issues
	}
	match, err := p.match(bots)
	if err != nil {
		return err
	}
	root := filepath.Join(home, ".pstack-orca")
	if *fresh {
		token, err := p.offer(root, bots, match, apply, "")
		if err != nil || match.ID == "" {
			return err
		}
		p.Bot.ID = match.ID
		return p.install(home, root, apply, token, false, false)
	}
	if match.ID != p.Bot.ID {
		return errors.New("Bot name and ID mismatch")
	}
	return p.install(home, root, apply, "", doctor, false)
}

func (p project) install(home, root, apply, token string, doctor, create bool) error {
	p.State = filepath.Join(root, string(p.Bot.ID))
	path, err := p.Bot.soul(home)
	if err != nil {
		return err
	}
	lock, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer lock.Close()
	if !doctor {
		if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			return err
		}
	}
	old, err := regular(path)
	if err != nil {
		return err
	}
	if create && (token == "" || doctor || apply != "") {
		return errors.New("invalid creation context")
	}
	if token != "" && !strings.Contains(old, token) {
		return errors.New("created Bot does not match proposal")
	}
	next, err := p.render(old)
	if err != nil {
		return err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(path+"\x00"+old+"\x00"+next)))
	initial := !strings.Contains(old, begin)
	if !initial {
		for _, dir := range []string{root, p.State} {
			if err := directory(dir, true, false); err != nil {
				return fmt.Errorf("check existing records before continuing: %w", err)
			}
		}
		if token != "" && old != next {
			return errors.New("proposal already initialized with different settings")
		}
	}
	if !doctor && !create && apply == "" && old != next {
		status := "review"
		if token != "" {
			status = "created"
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"status": status, "soul": path, "apply": digest, "block": p.block()})
	}
	if doctor && old != next {
		return errors.New("SOUL.md missing or different setup")
	}
	if apply != "" && apply != digest && old != next {
		return errors.New("stale plan")
	}
	if initial && !doctor {
		for _, dir := range []string{root, p.State} {
			if err := directory(dir, true, true); err != nil {
				return err
			}
		}
		entries, err := os.ReadDir(p.State)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return errors.New("existing records without managed configuration")
		}
	}
	if !doctor && old != next {
		if err := p.replace(home, path, old, next); err != nil {
			return err
		}
	}
	if create {
		actual, err := regular(path)
		if err != nil || actual != next {
			return errors.New("could not verify created Bot configuration")
		}
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"status": "configured", "config": p})
}

func (p project) replace(home, path, old, next string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0200 == 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return errors.New("unsafe SOUL.md")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".setup-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(next)
	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	current, e := p.Bot.soul(home)
	final, statErr := os.Lstat(path)
	data, err := regular(path)
	if e != nil || current != path || err != nil || data != old || statErr != nil || !os.SameFile(info, final) || info.Mode() != final.Mode() {
		return errors.New("Bot or SOUL.md changed during setup")
	}
	return os.Rename(tmp.Name(), path)
}

func (p project) match(bots map[botID]rosterBot) (rosterBot, error) {
	var match rosterBot
	for _, b := range bots {
		if !strings.EqualFold(b.Name, p.Bot.Name) {
			continue
		}
		if match.ID != "" || b.Name != p.Bot.Name || b.Server != nil || b.Paused || b.Agent != p.Agent {
			return rosterBot{}, errors.New("ambiguous, remote, paused or different-agent Bot")
		}
		match = b
	}
	return match, nil
}
