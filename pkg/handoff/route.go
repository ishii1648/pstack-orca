package handoff

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

var needHome = errors.New("select one active local origin with PSTACK_ORCA_BOT=<bot ID>")

func shellOrigin(bots []bot) (bot, error) {
	var origin bot
	selected := os.Getenv("PSTACK_ORCA_BOT")
	for _, b := range bots {
		if b.Server != nil || b.Paused || (b.Agent != "claude" && b.Agent != "codex") || (selected != "" && selected != b.ID) {
			continue
		}
		if origin.ID != "" {
			return bot{}, needHome
		}
		origin = b
	}
	if origin.ID == "" || origin.Name == "" {
		return bot{}, needHome
	}
	for _, b := range bots {
		if b.ID != origin.ID && b.Name == origin.Name {
			return bot{}, needHome
		}
	}
	return origin, nil
}

// Only the selected Home can present a card. Persist before sending so that a
// lost response or a concurrent invocation cannot enqueue another message.
func (d delivery) route(path string, lock *os.File, origin bot) error {
	var result struct {
		Bot   string
		Chats []struct {
			ID, HomeOf   string
			Home, Closed bool
		}
	}
	if call(&result, "bot", "chats", "--bot", origin.ID) != nil || result.Bot != origin.Name {
		return needHome
	}
	session := ""
	for _, c := range result.Chats {
		if c.Home && !c.Closed && c.HomeOf == "owner" {
			if session != "" || !idPattern.MatchString(c.ID) {
				return needHome
			}
			session = c.ID
		}
	}
	if session == "" {
		return needHome
	}
	d.Phase = "routing"
	if err := save(path, d); err != nil {
		return err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); err != nil {
		return err
	}
	prompt := fmt.Sprintf("Bot 作成カードの提示だけを依頼します。次のコマンドをこの Home で一度だけ実行し、結果を報告してください。代理承認、タスク実行、Item 作成、委譲、再送は禁止です。\n%s offer --request %s", d.CLI, d.Request.ID)
	var receipt struct {
		Accepted *bool
		Status   string
	}
	if call(&receipt, "agent", "send", "orca_session_id:"+session, prompt) != nil {
		return uncertain
	}
	if receipt.Accepted != nil && !*receipt.Accepted {
		return uncertain
	}
	if receipt.Accepted == nil && receipt.Status != "accepted" && receipt.Status != "queued" {
		return uncertain
	}
	return d.report("sent_to_home")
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
