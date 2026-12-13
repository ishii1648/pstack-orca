package setup

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode/utf16"
)

type proposal struct {
	Caller  botID
	Project project
	Before  []botID
	Token   string
	Offered bool
}

func (p project) offer(root string, bots map[botID]rosterBot, match rosterBot, apply string, origin botID) (string, error) {
	if err := directory(root, true, true); err != nil {
		return "", err
	}
	// Serialize proposal checks across Bot names, including legacy offers.
	dir, err := os.Open(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "", fmt.Errorf("cannot lock proposals: %w", err)
	}
	file := filepath.Join(root, fmt.Sprintf("offer-%x.json", sha256.Sum256([]byte(strings.ToLower(p.Bot.Name)))))
	data, err := regular(file)
	var r proposal
	if err == nil {
		if json.Unmarshal([]byte(data), &r) != nil || r.Caller != origin || r.Project != p || len(r.Token) != 32 || len(r.Before) == 0 {
			return "", errors.New("conflicting or damaged proposal")
		}
		if !r.Offered && match.ID == "" {
			return "", errors.New("offer outcome unknown; inspect the original chat, do not resend")
		}
		if match.ID == "" {
			if origin == "" {
				fmt.Println(`{"status":"awaiting_create","action":"Create bot"}`)
			}
			return "", nil
		}
		if slices.Contains(r.Before, match.ID) {
			return "", errors.New("Bot predates offer")
		}
		return "setup=" + r.Token, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	if match.ID != "" || apply != "" {
		return "", errors.New("existing Bot or missing proposal")
	}
	if origin != "" {
		entries, err := dir.ReadDir(-1)
		if err != nil {
			return "", err
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "offer-") || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			raw, err := regular(filepath.Join(root, entry.Name()))
			var prior proposal
			if err != nil || json.Unmarshal([]byte(raw), &prior) != nil {
				return "", errors.New("cannot verify prior proposal")
			}
			if prior.Project.Repo == p.Repo && prior.Project.Agent == p.Agent {
				return "", errors.New("reuse the existing Task Bot or card for this repository and agent")
			}
		}
	}
	var caller bool
	for id, b := range bots {
		r.Before = append(r.Before, id)
		caller = caller || b.Self && b.Server == nil
	}
	if !caller {
		return "", errors.New("run --new from an existing local Bot chat")
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return "", err
	}
	r.Token = fmt.Sprintf("%x", nonce)
	r.Project = p
	r.Caller = origin
	purpose := fmt.Sprintf("Task Bot として %s の依頼を扱う。オーナーが許可するまで読み取りと報告のみ。setup=%s", p.Repo, r.Token)
	does := "初期設定後は既存制約と許可の範囲で Task Bot 自身が poteto-mode を実行する。Human Gate は管理区間の設定に従う。"
	if len(utf16.Encode([]rune(purpose))) > 1000 || len(utf16.Encode([]rune(does))) > 500 {
		return "", errors.New("proposal exceeds Orca field limit")
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err = json.NewEncoder(f).Encode(r); err != nil {
		return "", err
	}
	if err = f.Sync(); err != nil {
		return "", err
	}
	out, err := orcaSetup("bot", "create", "--offer", "--name", p.Bot.Name, "--agent", p.Agent, "--purpose", purpose, "--does", does, "--reports", "設定状況、検証結果、未確認事項をオーナーに報告する。")
	var result struct {
		OK     bool
		Result struct{ Offered bool }
	}
	if err != nil || json.Unmarshal(out, &result) != nil || !result.OK || !result.Result.Offered {
		return "", fmt.Errorf("offer unconfirmed; inspect original chat and %s before retry", file)
	}
	r.Offered = true
	tmp, err := os.CreateTemp(root, ".offer-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(r)
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	if err = os.Rename(tmp.Name(), file); err != nil {
		return "", err
	}
	if origin == "" {
		fmt.Println(`{"status":"offered","action":"Create bot"}`)
	}
	return "", nil
}
