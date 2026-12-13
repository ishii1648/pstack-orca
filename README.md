# pstack-orca

## 前提条件

- Apple Silicon 搭載 Mac、Git、curl、shasum、install
- ローカルの Orca と Orca CLI、ログイン済みの Claude Code または Codex CLI、同じ製品の既存 Bot
- シェルと Orca の PATH に `$HOME/.local/bin` を含めます。

## インストール

### CLI（macOS arm64）

Orca と同じユーザーで [v0.8.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.8.0) をダウンロードし、SHA-256 を照合してから配置します。

```sh
(
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cd "$tmp"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.8.0
  bin=pstack-orca-darwin-arm64
  curl -fLsS -O "$url/$bin" -O "$url/$bin.sha256"
  shasum -a 256 -c "$bin.sha256"
  chmod +x "$bin"
  test "$("./$bin" version)" = 0.8.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$bin" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.8.0 か確認します。

#### Claude Code

```sh
claude plugin marketplace add 'ishii1648/pstack-orca#v0.8.0'
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref v0.8.0
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 使い方

Orca UI で作成済みの Bot の Home から、使っている製品の Skill を一度呼びます。

| 製品 | 依頼例 |
| --- | --- |
| Claude Code | `/pstack-orca:poteto-mode 注文数を集計して` |
| Codex | `$poteto-mode 注文数を集計して` |

対象が一意に決まらない場合は、`$poteto-mode /src/shop で注文数を集計して` のように Git ルートの絶対パスを添えます。続報は同じ Home で伝えてください。依頼に秘密情報は含めないでください。
