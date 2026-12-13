package handoff

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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

// Only a destination's own creation record is evidence. A Project without a
// first task may still be "offered" because it never calls receive.
func createdRoot(home string, self bot, soul string) (string, error) {
	dir := filepath.Join(home, ".pstack-orca-handoffs")
	_, err := os.Lstat(dir)
	if os.IsNotExist(err) && !strings.Contains(soul, "pstack-id=") {
		return "", nil
	}
	if privateDirectory(dir) != nil {
		return "", needRepo
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", needRepo
	}
	var found string
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := readRegular(filepath.Join(dir, entry.Name()))
		var d delivery
		if err != nil || json.Unmarshal([]byte(data), &d) != nil {
			return "", needRepo
		}
		marker := "pstack-id=" + d.Token
		if d.Target != self.ID && (d.Token == "" || !strings.Contains(soul, marker)) {
			continue
		}
		token, err := hex.DecodeString(d.Token)
		if err != nil || len(token) != 16 || found != "" || d.Request.ID+".json" != entry.Name() ||
			validate(d.Request) != nil || d.Agent != self.Agent || d.Request.Name != self.Name ||
			!slices.Contains(d.Before, d.Origin) || slices.Contains(d.Before, self.ID) ||
			!strings.Contains(soul, d.purpose()) {
			return "", needRepo
		}
		switch d.Phase {
		case "offered", "offering":
			if d.Target != "" {
				return "", needRepo
			}
		case "confirmed", "receiving", "accepted":
			if d.Target != self.ID {
				return "", needRepo
			}
		default:
			return "", needRepo
		}
		found = d.Request.Repo
	}
	if strings.Count(soul, "pstack-id=") > 1 || (found == "" && strings.Contains(soul, "pstack-id=")) {
		return "", needRepo
	}
	return found, nil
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
	created, err := createdRoot(home, self, soul)
	if err != nil {
		return "", needRepo
	}
	remote, err := declaredRemote(soul)
	if err != nil {
		return "", needRepo
	}
	if project == "" && remote == "" {
		return TargetRoot(created)
	}
	root, err := projectRoot(project, remote)
	if err != nil || (created != "" && created != root) {
		return "", needRepo
	}
	return root, nil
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
