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

var usage = errors.New("usage: pstack-orca create --request ID --mode project|standalone --name NAME --repo /git/root [--task TEXT | --task-file /path]")
var idPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)
var namePattern = regexp.MustCompile(`^[\pL\pN][\pL\pN._-]{0,48}$`)
var safePath = regexp.MustCompile(`^/[\pL\pN._/-]+$`)

func parse(args []string) (request, error) {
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
	if !idPattern.MatchString(q.ID) || !namePattern.MatchString(q.Name) || !filepath.IsAbs(q.Repo) || (q.Mode != "project" && q.Mode != "standalone") {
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
	if len(q.Task) > 64000 || !utf8.ValidString(q.Task) || strings.ContainsRune(q.Task, 0) || ((file != "" || q.Mode == "standalone") && strings.TrimSpace(q.Task) == "") {
		return q, usage
	}
	repo, err := filepath.EvalSymlinks(q.Repo)
	q.Repo = repo
	if err != nil || !safePath.MatchString(repo) || !gitRoot(repo) {
		return q, usage
	}
	return q, nil
}
func gitRoot(repo string) bool {
	out, e := exec.Command("git", "-C", repo, "rev-parse", "--show-toplevel").Output()
	return e == nil && strings.TrimSuffix(string(out), "\n") == repo
}
