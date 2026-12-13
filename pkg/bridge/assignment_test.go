package bridge

import (
	"strings"
	"testing"
)

func TestDeclaredRemote(t *testing.T) {
	url := "https://github.com/example/shop"
	declaration := "- この Bot が担当する開発では、ドキュメントと実装のコミット先を " + url + " とする。"
	if got, err := declaredRemote(declaration); err != nil || got != url {
		t.Fatal(got, err)
	}
	for _, text := range []string{url, "- 参考 " + url, declaration + "\n" + declaration, "例: " + declaration, strings.Replace(declaration, "とする。", "としない。", 1)} {
		if got, _ := declaredRemote(text); got != "" {
			t.Fatal(text, got)
		}
	}
}
func TestCurrentBot(t *testing.T) {
	a := bot{ID: "a", Agent: "claude"}
	b := bot{ID: "b", Agent: "codex", Self: true}
	t.Setenv("PSTACK_ORCA_BOT", "a")
	if got, err := currentBot([]bot{a, b}); err != nil || got.ID != "b" {
		t.Fatal(got, err)
	}
	for _, bots := range [][]bot{
		nil, {a}, {a, {ID: "b", Agent: "codex"}},
		{b, {ID: "c", Agent: "claude", Self: true}},
		{b, b}, {{Self: true, Agent: "claude"}},
		{{ID: "b", Self: true, Agent: "codex", Paused: true}},
		{{ID: "b", Self: true, Agent: "codex", Server: []byte("{}")}},
		{{ID: "b", Self: true, Agent: "other"}},
	} {
		if _, err := currentBot(bots); err != needHome {
			t.Fatal(bots, err)
		}
	}
}
