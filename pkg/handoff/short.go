package handoff

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

var needRepo = errors.New("cannot identify the target repository; specify --repo /absolute/git/root")

func shortRequest(args []string, self bot) (request, error) {
	q := request{Mode: "standalone"}
	project := false
	for len(args) > 0 {
		a := args[0]
		args = args[1:]
		switch {
		case a == "--project" && !project:
			project = true
			q.Mode = "project"
		case (a == "--repo" || a == "--request") && len(args) > 0:
			if a == "--repo" && q.Repo == "" {
				q.Repo = args[0]
			} else if a == "--request" && q.ID == "" {
				q.ID = args[0]
			} else {
				return q, usage
			}
			if args[0] == "" {
				return q, usage
			}
			args = args[1:]
		case !strings.HasPrefix(a, "-") && q.Task == "" && strings.TrimSpace(a) != "":
			q.Task = a
		default:
			return q, usage
		}
	}
	if !project && q.Task == "" {
		return q, usage
	}
	var repo string
	var err error
	if q.Repo == "" {
		repo, err = assignedRoot(self)
	} else {
		repo, err = TargetRoot(q.Repo)
	}
	if err != nil || !safePath.MatchString(repo) {
		return q, needRepo
	}
	q.Repo = repo
	if q.ID == "" {
		key := q.Mode + "\x00" + repo
		if !project {
			key += "\x00" + q.Task
		}
		q.ID = fmt.Sprintf("auto-%x", sha256.Sum256([]byte(key)))[:37]
	}
	suffix := fmt.Sprintf("%x", sha256.Sum256([]byte(q.ID)))[:12]
	base := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || strings.ContainsRune("._-", r) {
			return r
		}
		return '-'
	}, filepath.Base(repo))
	base = strings.TrimLeft(base, "-._")
	if base == "" {
		base = "Repo"
	}
	if len([]rune(base)) > 34 {
		base = string([]rune(base)[:34])
	}
	q.Name = base + "-" + suffix
	if project {
		q.Name = base
	}
	return q, validate(q)
}

func inBotHome(dir string) bool {
	home, e := os.UserHomeDir()
	if e != nil {
		return true
	}
	root := filepath.Join(home, ".orca", "bots")
	if actual, e := filepath.EvalSymlinks(root); e == nil {
		root = actual
	}
	return dir == root || strings.HasPrefix(dir, root+string(filepath.Separator))
}

// TargetRoot verifies an explicit target without falling back to Bot Home.
func TargetRoot(path string) (string, error) {
	if !filepath.IsAbs(path) || os.Getenv("GIT_DIR") != "" || os.Getenv("GIT_WORK_TREE") != "" {
		return "", needRepo
	}
	repo, err := filepath.EvalSymlinks(path)
	if err != nil || inBotHome(repo) || !gitRoot(repo) {
		return "", needRepo
	}
	return repo, nil
}
