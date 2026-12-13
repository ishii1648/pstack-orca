# pstack-orca

## 前提条件

- Apple Silicon 搭載 Mac、Git、curl、shasum、install
- ローカルの Orca と Orca CLI、ログイン済みの Claude Code または Codex CLI、同じ製品の既存 Bot
- シェルと Orca の PATH に `$HOME/.local/bin` を含めます。

## インストール

### CLI

Orca と同じユーザーで [v0.7.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.7.0) をダウンロードし、SHA-256 を照合してから配置します。

```sh
(
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cd "$tmp"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.7.0
  bin=pstack-orca-darwin-arm64
  curl -fLsS -O "$url/$bin" -O "$url/$bin.sha256"
  shasum -a 256 -c "$bin.sha256"
  chmod +x "$bin"
  test "$("./$bin" version)" = 0.7.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$bin" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.7.0 か確認します。

#### Claude Code

```sh
claude plugin marketplace add 'ishii1648/pstack-orca#v0.7.0'
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref v0.7.0
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 使い方

対象リポジトリ内のシェルで、次のいずれかを実行します。作成元に使えるローカル Bot が複数ある場合は、`orca bot list --json` で ID を確認し、先に `export PSTACK_ORCA_BOT=作成元のID` を設定します。

| 用途 | コマンド |
| --- | --- |
| 継続利用する Project を作成 | `pstack-orca create --project` |
| Project を作成して初回依頼を開始 | `pstack-orca create --project "注文数を集計して"` |
| 1依頼専用の Standalone を作成 | `pstack-orca create "検索結果が重複する原因を調べて"` |

作成元の Home でカードを確認して **Create bot** を選びます。初回依頼があれば作成先で自動的に始まります。以後の依頼は作成先の Home で行います。

| Home での操作 | Claude Code | Codex |
| --- | --- | --- |
| 作成（`pstack-orca create` と同じ引数） | `/pstack-orca:create-bot` | `$create-bot` |
| 直接依頼 | `/pstack-orca:poteto-mode` | `$poteto-mode` |

対象を特定できない場合は `--repo /src/shop` のように Git ルートの絶対パスを指定します。Standalone で同じ依頼を別件として作るときだけ、新しい `--request search-02` を付けます。結果が不明な場合は元のカードと作成先を確認してください。
