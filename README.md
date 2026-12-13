# pstack-orca

## 前提条件

- Apple Silicon 搭載 Mac、Git、curl、shasum、install
- ローカルの Orca と Orca CLI、ログイン済みの Claude Code または Codex CLI、同じ製品の既存 Bot
- シェルと Orca の PATH に `$HOME/.local/bin` を含めます。

## インストール

ここでは公開版 **v0.7.1** を導入します。Home での `--repo` 自動判定は **main 開発版のみ** です。開発版を使う場合は Go 1.22 以上を用意し、main のリポジトリ直下で `GOBIN="$HOME/.local/bin" go install ./cmd/pstack-orca` を実行し、下のバイナリ導入を省略してプラグインの参照先も `#main` または `--ref main` に替えてください。両版の表示は 0.7.1 です。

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

**既存のローカル Orca Bot の Home チャット**で実行します。通常シェルや Bot 外の Project からは作成できません。

main では担当リポジトリを一意に確認できるとき、次のように呼び出せます。

| 用途 | Claude Code | Codex |
| --- | --- | --- |
| 継続利用する Project | `/pstack-orca:create-bot --project` | `$create-bot --project` |
| 初回依頼付きの Project | `/pstack-orca:create-bot --project "注文数を集計して"` | `$create-bot --project "注文数を集計して"` |
| 1依頼専用の Standalone | `/pstack-orca:create-bot "検索結果の重複を調べて"` | `$create-bot "検索結果の重複を調べて"` |

**公開版 v0.7.1 を Home で使う場合**や、担当先が未設定・複数・不明の場合は、`$create-bot --project --repo /src/shop` のように Git ルートの絶対パスを指定します。Claude Code でも同じ引数を使えます。明示した対象を優先し、不正な指定や Home 自体は拒否します。

カードで **Create bot** を選ぶと、初回依頼があれば作成先で始まります。既存 Bot への直接依頼はその Home で `/pstack-orca:poteto-mode` または `$poteto-mode` を使います。
