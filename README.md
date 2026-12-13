# pstack-orca

## 前提条件

- Apple Silicon 搭載 Mac、Git、curl、shasum、install
- ローカルの Orca と Orca CLI、ログイン済みの Claude Code または Codex CLI、同じ製品の既存 Bot
- シェルと Orca の PATH に `$HOME/.local/bin` を含めます。

## インストール

### CLI（macOS arm64）

Orca と同じユーザーで [v0.7.1](https://github.com/ishii1648/pstack-orca/releases/tag/v0.7.1) をダウンロードし、SHA-256 を照合してから配置します。

```sh
(
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cd "$tmp"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.7.1
  bin=pstack-orca-darwin-arm64
  curl -fLsS -O "$url/$bin" -O "$url/$bin.sha256"
  shasum -a 256 -c "$bin.sha256"
  chmod +x "$bin"
  test "$("./$bin" version)" = 0.7.1
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$bin" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.7.1 か確認します。

#### Claude Code

```sh
claude plugin marketplace add 'ishii1648/pstack-orca#v0.7.1'
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref v0.7.1
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 使い方

**既存のローカル Orca Bot の Home チャット**で実行します。通常シェルや Bot 外の Project からは作成できません。`/src/shop` は対象リポジトリの Git ルートの絶対パスに置き換えてください。Bot Home 自体は指定できません。

| 用途 | Claude Code | Codex |
| --- | --- | --- |
| 継続利用する Project | `/pstack-orca:create-bot --project --repo /src/shop` | `$create-bot --project --repo /src/shop` |
| 初回依頼付きの Project | `/pstack-orca:create-bot --project --repo /src/shop "注文数を集計して"` | `$create-bot --project --repo /src/shop "注文数を集計して"` |
| 1依頼専用の Standalone | `/pstack-orca:create-bot --repo /src/shop "検索結果が重複する原因を調べて"` | `$create-bot --repo /src/shop "検索結果が重複する原因を調べて"` |

カードを確認して **Create bot** を選ぶと、初回依頼があれば作成先で始まります。既存 Bot に直接依頼するには、その Home で `/pstack-orca:poteto-mode` または `$poteto-mode` を使います。
