package handoff

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"unicode/utf8"
)

var unclear = errors.New("cannot verify the destination Bot")

type identity struct{ ID, Name string }

// Only verify the creation card against the destination Bot's purpose.
func botSoul(root string, target bot) (string, error) {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return "", unclear
	}
	path := ""
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		dir := filepath.Join(root, d.Name())
		data, err := readRegular(filepath.Join(dir, "bot.json"))
		var local identity
		if err != nil || json.Unmarshal([]byte(data), &local) != nil || local.ID == "" || local.Name == "" {
			return "", unclear
		}
		if local.ID != target.ID {
			continue
		}
		if local.Name != target.Name || path != "" {
			return "", unclear
		}
		path = filepath.Join(dir, "SOUL.md")
	}
	return readRegular(path)
}

func readRegular(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", unclear
	}
	b, err := os.ReadFile(path)
	if err != nil || !utf8.Valid(b) {
		return "", unclear
	}
	return string(b), nil
}
