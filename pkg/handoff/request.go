package handoff

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

type request struct {
	ID, Mode, Name, Repo, Task string
}

var usage = errors.New("usage: pstack-orca create [--project] [TEXT] [--repo /git/root] [--request ID] or pstack-orca create --request ID --mode project|standalone --name NAME --repo /git/root [--task TEXT | --task-file /path]")
var idPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)
var namePattern = regexp.MustCompile(`^[\pL\pN][\pL\pN._-]{0,48}$`)
var safePath = regexp.MustCompile(`^/[\pL\pN._/-]+$`)

func parse(args []string) (request, error) {
	explicit := false
	for i := 0; i < len(args); i += 2 {
		switch args[i] {
		case "--mode", "--name", "--task", "--task-file":
			explicit = true
		}
	}
	if !explicit {
		return shortRequest(args)
	}
	var q request
	var file string
	flags := map[string]*string{"--request": &q.ID, "--mode": &q.Mode, "--name": &q.Name, "--repo": &q.Repo, "--task": &q.Task, "--task-file": &file}
	for len(args) > 0 {
		v := flags[args[0]]
		if v == nil || len(args) < 2 || strings.TrimSpace(args[1]) == "" {
			return q, usage
		}
		*v = args[1]
		delete(flags, args[0])
		args = args[2:]
	}
	if !filepath.IsAbs(q.Repo) {
		return q, usage
	}
	if file != "" {
		if q.Task != "" || !filepath.IsAbs(file) {
			return q, usage
		}
		info, e := os.Lstat(file)
		if e != nil || !info.Mode().IsRegular() || info.Size() > 64000 {
			return q, usage
		}
		b, e := os.ReadFile(file)
		if e != nil {
			return q, e
		}
		q.Task = string(b)
	}
	if file != "" && strings.TrimSpace(q.Task) == "" {
		return q, usage
	}
	repo, err := filepath.EvalSymlinks(q.Repo)
	if err != nil || !gitRoot(repo) {
		return q, needRepo
	}
	q.Repo = repo
	return q, validate(q)
}
func validate(q request) error {
	if (q.Mode != "project" && q.Mode != "standalone") || !idPattern.MatchString(q.ID) || !namePattern.MatchString(q.Name) || !safePath.MatchString(q.Repo) || inBotHome(q.Repo) {
		return usage
	}
	if len(q.Task) > 64000 || !utf8.ValidString(q.Task) || strings.ContainsRune(q.Task, 0) || (q.Mode == "standalone" && strings.TrimSpace(q.Task) == "") {
		return usage
	}
	return nil
}
func gitRoot(repo string) bool {
	out, e := exec.Command("git", "-C", repo, "rev-parse", "--show-toplevel").Output()
	return e == nil && strings.TrimSuffix(string(out), "\n") == repo
}
