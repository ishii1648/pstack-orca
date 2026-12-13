package handoff

import (
	"encoding/json"
	"path/filepath"
)

type item struct {
	Number                     int
	Title, Description, Status string
	Owner                      struct{ BotID string }
	Chat                       struct{ Kind string }
}

func (d delivery) lookup(title, description string) (int, error) {
	cursor := ""
	seen := map[string]bool{}
	number := 0
	for {
		args := []string{"bot", "item", "list", "--all"}
		if cursor != "" {
			args = append(args, "--cursor", cursor)
		}
		var page struct {
			BotID, NextCursor string
			Items             []item
		}
		if call(&page, args...) != nil || page.BotID != d.Target || page.Items == nil || seen[cursor] {
			return 0, uncertain
		}
		seen[cursor] = true
		for _, i := range page.Items {
			if i.Title != title {
				continue
			}
			if number != 0 || i.Number <= 0 || i.Owner.BotID != d.Target || i.Chat.Kind != "home" || i.Description != description || i.Status != "in_progress" {
				return 0, conflict
			}
			number = i.Number
		}
		cursor = page.NextCursor
		if cursor == "" {
			return number, nil
		}
	}
}

func (d delivery) receive(path string) error {
	if d.Phase == "accepted" {
		return d.report("already_received")
	}
	if d.Phase != "confirmed" && d.Phase != "receiving" {
		return conflict
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(d.Skill)))
	skill, err := skillPath(root, d.Agent)
	if err != nil || skill != d.Skill {
		return conflict
	}
	title := "poteto-mode " + d.Request.ID + " " + d.Token
	body, _ := json.Marshal(map[string]string{"repo": d.Request.Repo, "task": d.Request.Task})
	desc := string(body)
	if d.Phase == "confirmed" {
		d.Phase = "receiving"
		if err = save(path, d); err != nil {
			return err
		}
		var reply json.RawMessage
		_ = call(&reply, "bot", "item", "add", "--status", "in-progress", "--title", title, "--description", desc, "--done-means", "依頼の成果と検証根拠を示し、必要な承認を確認する。")
	}
	n, err := d.lookup(title, desc)
	if err != nil {
		return err
	}
	if n == 0 {
		return uncertain
	}
	d.Item = n
	d.Phase = "accepted"
	if err = save(path, d); err != nil {
		return err
	}
	return d.report("received")
}
