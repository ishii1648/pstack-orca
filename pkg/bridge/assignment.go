package bridge

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// In Orca 1.4.309 neither bot list nor bot.json includes the Project binding.
// Read only identity and projectId from the active profile, never skillProjects
// (a skill search path), workspace history or the currently focused repo.
func boundProject(self bot) (string, error) {
	data := os.Getenv("ORCA_USER_DATA_PATH")
	if !filepath.IsAbs(data) {
		return "", needRepo
	}
	raw, err := readRegular(filepath.Join(data, "orca-profile-index.json"))
	var index struct{ ActiveProfileID string }
	if err != nil || json.Unmarshal([]byte(raw), &index) != nil || !idPattern.MatchString(index.ActiveProfileID) {
		return "", needRepo
	}
	db := filepath.Join(data, "profiles", index.ActiveProfileID, "profile-state.db")
	const query = `SELECT json_object(
 'id', json_extract(b.value,'$.id'), 'name', json_extract(b.value,'$.name'),
 'agent', json_extract(b.value,'$.agent'), 'hostId', json_extract(b.value,'$.hostId'),
 'projectId', json_extract(b.value,'$.projectId'))
 FROM profile_state_documents d, json_each(d.payload) b
 WHERE d.domain = 'bots' AND d.domain_version = 1 AND hex(json_extract(b.value,'$.id')) = '`
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// A hex literal keeps the CLI-supplied ID out of SQL syntax. Multiple matches
	// produce multiple JSON values and are rejected by Unmarshal.
	id := strings.ToUpper(hex.EncodeToString([]byte(self.ID)))
	out, err := exec.CommandContext(ctx, "/usr/bin/sqlite3", "-readonly", "-batch",
		"-init", "/dev/null", db, query+id+"'").Output()
	var row struct{ ID, Name, Agent, HostID, ProjectID string }
	if err != nil || json.Unmarshal(out, &row) != nil || row.ID != self.ID || row.Name != self.Name || row.Agent != self.Agent || row.HostID != "local" {
		return "", needRepo
	}
	return row.ProjectID, nil
}

// A manually configured Home may explicitly designate its commit destination.
// Never extract arbitrary links, quoted paths, examples or dependency names.
var commitDestination = regexp.MustCompile(`(?m)^- (?:この Bot が担当する[^。\n]+では、)?(?:ドキュメントと実装の)?コミット先を (https://github\.com/[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+) とする。\r?$`)

func assignedRoot(self bot) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", needRepo
	}
	soul, err := botSoul(filepath.Join(home, ".orca", "bots"), self)
	if err != nil {
		return "", needRepo
	}
	project, err := boundProject(self)
	if err != nil {
		return "", needRepo
	}
	remote, err := declaredRemote(soul)
	if err != nil {
		return "", needRepo
	}
	if project == "" && remote == "" {
		return "", needRepo
	}
	return projectRoot(project, remote)
}

func declaredRemote(soul string) (string, error) {
	if strings.Contains(soul, "コミット先") {
		match := commitDestination.FindStringSubmatch(soul)
		if match == nil || strings.Count(soul, "コミット先") != 1 || strings.Contains(soul, "```") {
			return "", needRepo
		}
		return strings.TrimSuffix(match[1], ".git"), nil
	}
	return "", nil
}

// Resolve the exact Project, then require one ready local Git setup. A missing
// or additional member is ambiguous even if only one checkout currently exists.
func projectRoot(id, remote string) (string, error) {
	var catalog struct {
		Projects []struct {
			ID, Kind          string
			SourceRepoIDs     []string
			Members           []struct{ RepoID string }
			GitRemoteIdentity struct{ CanonicalKey string }
		}
	}
	if call(&catalog, "project", "list") != nil {
		return "", needRepo
	}
	var selected, repoID string
	for _, p := range catalog.Projects {
		byID := id != "" && p.ID == id
		byRemote := remote != "" && p.GitRemoteIdentity.CanonicalKey == strings.TrimPrefix(remote, "https://")
		if !byID && !byRemote {
			continue
		}
		if selected != "" || p.Kind != "git" || p.ID == "" || (id != "" && !byID) || (remote != "" && !byRemote) {
			return "", needRepo
		}
		selected = p.ID
		ids := p.SourceRepoIDs
		for _, m := range p.Members {
			ids = append(ids, m.RepoID)
		}
		for _, candidate := range ids {
			if candidate == "" || (repoID != "" && repoID != candidate) {
				return "", needRepo
			}
			repoID = candidate
		}
	}
	if selected == "" {
		return "", needRepo
	}
	var result struct {
		Setups []struct{ ProjectID, RepoID, HostID, Kind, SetupState, Path string }
	}
	if call(&result, "project", "setups", "--host", "local") != nil {
		return "", needRepo
	}
	var root string
	for _, s := range result.Setups {
		if s.ProjectID != selected {
			continue
		}
		if root != "" || s.HostID != "local" || s.Kind != "git" || s.SetupState != "ready" || s.RepoID == "" || (repoID != "" && s.RepoID != repoID) {
			return "", needRepo
		}
		var err error
		root, err = TargetRoot(s.Path)
		if err != nil {
			return "", needRepo
		}
	}
	if root == "" {
		return "", needRepo
	}
	if remote != "" {
		out, err := exec.Command("git", "-C", root, "remote", "get-url", "--all", "origin").Output()
		if err != nil || strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), ".git") != remote {
			return "", needRepo
		}
	}
	return root, nil
}

var needRepo = errors.New("specify the absolute Git root with --repo")
var idPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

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
func gitRoot(repo string) bool {
	out, e := exec.Command("git", "-C", repo, "rev-parse", "--show-toplevel").Output()
	return e == nil && strings.TrimSuffix(string(out), "\n") == repo
}
